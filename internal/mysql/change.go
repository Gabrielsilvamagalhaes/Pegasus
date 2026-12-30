package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// ChangeKind is what happens to a row.
//
//	change.Kind = mysql.UpdateRow
type ChangeKind string

// The kinds of change.
const (
	UpdateRow ChangeKind = "update"
	DeleteRow ChangeKind = "delete"
	InsertRow ChangeKind = "insert"
)

// Value is a cell with the name of its column.
//
//	value := mysql.Value{Column: "status", Cell: mysql.Cell{Text: "paid"}}
type Value struct {
	Column string `json:"column"`
	Cell
}

// Change is what the user did to one row of a table.
//
//	change := mysql.Change{Kind: mysql.DeleteRow, Key: []mysql.Value{{Column: "id", Cell: mysql.Cell{Text: "7"}}}}
type Change struct {
	Kind ChangeKind `json:"kind"`
	// Key finds the row by its primary key. It is empty for a new row.
	Key []Value `json:"key"`
	// Before is what the user saw in the columns that change.
	Before []Value `json:"before"`
	// After is what they typed. A new row leaves out what takes its default.
	After []Value `json:"after"`
}

// changeWriter writes changes to one table as SQL.
type changeWriter struct {
	ref         TableRef
	table       Table
	backslashes sqltext.Backslashes
}

// Preview returns the statements that Apply would run, one for each change.
//
//	statements, err := client.Preview(ctx, orders, changes)
func (c *Client) Preview(ctx context.Context, ref TableRef, changes []Change) ([]string, error) {
	writer, err := c.writerFor(ctx, c.pool, ref)
	if err != nil {
		return nil, err
	}
	statements := make([]string, len(changes))
	for index, change := range changes {
		if statements[index], err = writer.write(change); err != nil {
			return nil, err
		}
	}
	return statements, nil
}

// writerFor follows the rule about backslashes of the connection that runs the statements.
func (c *Client) writerFor(ctx context.Context, on queryer, ref TableRef) (changeWriter, error) {
	table, err := c.known(ctx, ref)
	if err != nil {
		return changeWriter{}, err
	}
	backslashes, err := backslashesOf(ctx, on)
	return changeWriter{ref: ref, table: table, backslashes: backslashes}, err
}

func (w changeWriter) write(change Change) (string, error) {
	switch change.Kind {
	case InsertRow:
		return w.insert(change)
	case UpdateRow, DeleteRow:
	default:
		return "", fmt.Errorf("invalid change %q: expected update, delete or insert", change.Kind)
	}
	where, err := w.where(change)
	if err != nil {
		return "", err
	}
	if change.Kind == DeleteRow {
		return "DELETE FROM " + w.ref.quoted() + where, nil
	}
	set, err := w.each(change.After, func(name, value string, _ Column) string { return name + " = " + value })
	if err != nil || len(set) == 0 {
		return "", errors.Join(err, noValues(len(set)))
	}
	return "UPDATE " + w.ref.quoted() + " SET " + strings.Join(set, ", ") + where, nil
}

func noValues(count int) error {
	if count > 0 {
		return nil
	}
	return errors.New("invalid change without values: expected at least one")
}

func (w changeWriter) insert(change Change) (string, error) {
	names, err := w.each(change.After, func(name, _ string, _ Column) string { return name })
	if err != nil {
		return "", err
	}
	values, err := w.each(change.After, func(_, value string, _ Column) string { return value })
	return "INSERT INTO " + w.ref.quoted() + " (" + strings.Join(names, ", ") + ") VALUES (" +
		strings.Join(values, ", ") + ")", err
}

// where finds the row by its key, and by what the user saw in it.
func (w changeWriter) where(change Change) (string, error) {
	if err := w.checkKey(change.Key); err != nil {
		return "", err
	}
	key, err := w.each(change.Key, equals)
	if err != nil {
		return "", err
	}
	seen, err := w.each(change.Before, func(name, value string, column Column) string {
		if !comparesExactly(column) {
			return ""
		}
		return equals(name, value, column)
	})
	conditions := append(key, slices.DeleteFunc(seen, func(condition string) bool { return condition == "" })...)
	return " WHERE " + strings.Join(conditions, " AND "), err
}

func equals(name, value string, _ Column) string {
	if value == "NULL" {
		return name + " IS NULL"
	}
	return name + " = " + value
}

// comparesExactly is false for the types whose text is not equal to the value in SQL.
// Apply compares those itself.
func comparesExactly(column Column) bool {
	return !slices.Contains([]string{"float", "double", "json", "bit"}, column.Family)
}

func (w changeWriter) checkKey(key []Value) error {
	if len(w.table.Key) == 0 {
		return &Failure{Kind: NoKey, Params: map[string]string{paramTable: w.ref.Name}}
	}
	for _, name := range w.table.Key {
		if !slices.ContainsFunc(key, func(value Value) bool { return value.Column == name && !value.IsNull }) {
			return fmt.Errorf("invalid key of a row of %q: expected a value of %q", w.ref.Name, name)
		}
	}
	return nil
}

func (w changeWriter) each(values []Value, write func(name, value string, column Column) string) ([]string, error) {
	written := make([]string, len(values))
	for index, value := range values {
		column, isKnown := w.table.column(value.Column)
		if !isKnown {
			return nil, unknownColumn(value.Column)
		}
		written[index] = write(sqltext.QuoteName(value.Column), literal(value.Cell, column.Kind, w.backslashes), column)
	}
	return written, nil
}

// Apply runs the changes in one transaction. It fails with RowChanged when a row is not
// as the user saw it, and then nothing was applied, as with any other failure but
// UnknownOutcome. A table without transactions keeps what was done before the failure.
//
//	err := client.Apply(ctx, orders, changes)
func (c *Client) Apply(ctx context.Context, ref TableRef, changes []Change) error {
	if c.readOnly.Load() {
		return &Failure{Kind: ReadOnly}
	}
	transaction, err := c.pool.BeginTx(ctx, nil)
	if err != nil {
		return failureOf(err)
	}
	if err := c.applyWithin(ctx, transaction, ref, changes); err != nil {
		_ = transaction.Rollback()
		return failureOf(err)
	}
	if err := transaction.Commit(); err != nil {
		return commitFailure(err)
	}
	return nil
}

// commitFailure tells a refused COMMIT from one whose answer never came.
func commitFailure(err error) error {
	explained := failureOf(err)
	if isKind(explained, Refused) {
		return explained
	}
	return &Failure{Kind: UnknownOutcome, cause: err}
}

func (c *Client) applyWithin(ctx context.Context, transaction *sql.Tx, ref TableRef, changes []Change) error {
	writer, err := c.writerFor(ctx, transaction, ref)
	if err != nil {
		return err
	}
	for _, change := range changes {
		if err := writer.apply(ctx, transaction, change); err != nil {
			return err
		}
	}
	return nil
}

func (w changeWriter) apply(ctx context.Context, transaction *sql.Tx, change Change) error {
	statement, err := w.write(change)
	if err != nil {
		return err
	}
	if change.Kind == InsertRow {
		_, err := transaction.ExecContext(ctx, statement)
		return err
	}
	if err := w.checkUnchanged(ctx, transaction, change); err != nil {
		return err
	}
	result, err := transaction.ExecContext(ctx, statement)
	if err != nil {
		return err
	}
	if reached, err := result.RowsAffected(); err != nil || reached != 1 {
		return errors.Join(err, rowChanged(w.ref, change))
	}
	return nil
}

// checkUnchanged locks the row, and compares what the user saw with what is there. The
// WHERE of the statement does too, but in the collation of the column, and not for every type.
func (w changeWriter) checkUnchanged(ctx context.Context, transaction *sql.Tx, change Change) error {
	seen := change.Before
	if len(seen) == 0 {
		seen = change.Key
	}
	query, err := w.selectLocked(change.Key, seen)
	if err != nil {
		return err
	}
	rows, err := collect(ctx, transaction, func(row *sql.Rows) ([]Cell, error) {
		return readCells(row, w.kindsOf(seen), shortened)
	}, query)
	if err != nil {
		return err
	}
	if len(rows) != 1 || !slices.EqualFunc(rows[0], seen, isAsSeen) {
		return rowChanged(w.ref, change)
	}
	return nil
}

func isAsSeen(now Cell, before Value) bool { return now == before.Cell }

// selectLocked reads columns of one row, which nobody else can change until the end of
// the transaction.
func (w changeWriter) selectLocked(key, columns []Value) (string, error) {
	names, err := w.each(columns, func(name, _ string, _ Column) string { return name })
	if err != nil {
		return "", err
	}
	where, err := w.where(Change{Key: key})
	return "SELECT " + strings.Join(names, ", ") + " FROM " + w.ref.quoted() + where + " FOR UPDATE", err
}

func (w changeWriter) kindsOf(values []Value) []Kind {
	kinds := make([]Kind, len(values))
	for index, value := range values {
		column, _ := w.table.column(value.Column)
		kinds[index] = column.Kind
	}
	return kinds
}

func rowChanged(ref TableRef, change Change) error {
	key := make([]string, len(change.Key))
	for index, value := range change.Key {
		key[index] = value.Text
	}
	return &Failure{Kind: RowChanged, Params: map[string]string{paramTable: ref.Name, "row": strings.Join(key, ", ")}}
}

// isKind tells whether err is a Failure of that kind.
func isKind(err error, kind FailureKind) bool {
	var failure *Failure
	return errors.As(err, &failure) && failure.Kind == kind
}
