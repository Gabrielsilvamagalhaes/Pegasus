package mysql

import (
	"context"
	"database/sql"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

const (
	selectColumns = `SELECT COLUMN_NAME, COLUMN_TYPE, DATA_TYPE, IS_NULLABLE = 'YES', COLUMN_DEFAULT, EXTRA, COLUMN_COMMENT
		FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION`
	// A part of an index that is an expression has no name of a column.
	selectIndexes = `SELECT INDEX_NAME, NON_UNIQUE = 0, COALESCE(COLUMN_NAME, '(expression)')
		FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?
		ORDER BY INDEX_NAME <> 'PRIMARY', INDEX_NAME, SEQ_IN_INDEX`
	selectReferences = `SELECT CONSTRAINT_NAME, COLUMN_NAME, REFERENCED_TABLE_SCHEMA, REFERENCED_TABLE_NAME, REFERENCED_COLUMN_NAME
		FROM information_schema.KEY_COLUMN_USAGE
		WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? AND REFERENCED_TABLE_NAME IS NOT NULL`
	selectTransactions = `SELECT COALESCE(e.TRANSACTIONS = 'YES', FALSE) FROM information_schema.TABLES t
		LEFT JOIN information_schema.ENGINES e ON e.ENGINE = t.ENGINE WHERE t.TABLE_SCHEMA = ? AND t.TABLE_NAME = ?`
	primaryIndex = "PRIMARY"
)

// TableRef names a table or a view.
//
//	orders := mysql.TableRef{Database: "shop", Name: "orders"}
type TableRef struct {
	Database string `json:"database"`
	Name     string `json:"name"`
}

func (t TableRef) quoted() string {
	return sqltext.QuoteName(t.Database) + "." + sqltext.QuoteName(t.Name)
}

// Column is one column of a table.
//
//	if column.IsNullable { offerNull() }
type Column struct {
	Name string `json:"name"`
	// Type is the full type, such as "decimal(10,2)".
	Type string `json:"type"`
	// Family is the type alone, such as "decimal".
	Family     string `json:"family"`
	Kind       Kind   `json:"kind"`
	IsNullable bool   `json:"isNullable"`
	HasDefault bool   `json:"hasDefault"`
	Default    string `json:"default"`
	// CountsUp is AUTO_INCREMENT.
	CountsUp bool `json:"countsUp"`
	// IsGenerated is a column that MySQL computes, which nobody can write.
	IsGenerated bool   `json:"isGenerated"`
	IsPrimary   bool   `json:"isPrimary"`
	Comment     string `json:"comment"`
	// PointsTo is nil for a column that is no foreign key of its own.
	PointsTo *Reference `json:"pointsTo"`
}

// Reference is the other end of a foreign key.
//
//	open(column.PointsTo.Table, column.PointsTo.Column)
type Reference struct {
	Table  TableRef `json:"table"`
	Column string   `json:"column"`
}

// Index is one index of a table.
//
//	for _, index := range table.Indexes { show(index.Name, index.Columns) }
type Index struct {
	Name     string   `json:"name"`
	Columns  []string `json:"columns"`
	IsUnique bool     `json:"isUnique"`
}

// Table is what a table is made of.
//
//	table, err := client.Table(ctx, orders)
type Table struct {
	Columns []Column `json:"columns"`
	Indexes []Index  `json:"indexes"`
	// Key holds the columns of the primary key, and nothing for a table without one.
	Key []string `json:"key"`
	// HasTransactions is false for a table whose changes cannot be taken back.
	HasTransactions bool `json:"hasTransactions"`
}

func (t Table) column(name string) (Column, bool) {
	index := slices.IndexFunc(t.Columns, func(column Column) bool { return column.Name == name })
	if index < 0 {
		return Column{}, false
	}
	return t.Columns[index], true
}

// Table reads the structure of a table or a view. It fails with NoTable when it is gone.
//
//	table, err := client.Table(ctx, mysql.TableRef{Database: "shop", Name: "orders"})
func (c *Client) Table(ctx context.Context, ref TableRef) (Table, error) {
	columns, err := collect(ctx, c.pool, readColumn, selectColumns, ref.Database, ref.Name)
	if err != nil {
		return Table{}, err
	}
	if len(columns) == 0 {
		return Table{}, &Failure{Kind: NoTable, Params: map[string]string{paramTable: ref.Name}}
	}
	table := Table{Columns: columns, Key: []string{}}
	if err := c.addIndexes(ctx, ref, &table); err != nil {
		return Table{}, err
	}
	if err := c.addReferences(ctx, ref, &table); err != nil {
		return Table{}, err
	}
	err = c.pool.QueryRowContext(ctx, selectTransactions, ref.Database, ref.Name).Scan(&table.HasTransactions)
	if err != nil {
		return Table{}, failureOf(err)
	}
	c.remember(ref, table)
	return table, nil
}

func (c *Client) remember(ref TableRef, table Table) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.tables[ref] = table
}

// known returns the structure as it was read last. The user edits what they see, so a
// table that changed since is refused by MySQL and not here.
func (c *Client) known(ctx context.Context, ref TableRef) (Table, error) {
	c.mutex.Lock()
	table, isKnown := c.tables[ref]
	c.mutex.Unlock()
	if isKnown {
		return table, nil
	}
	return c.Table(ctx, ref)
}

func readColumn(row *sql.Rows) (Column, error) {
	var next Column
	var preset sql.NullString
	var extra string
	err := row.Scan(&next.Name, &next.Type, &next.Family, &next.IsNullable, &preset, &extra, &next.Comment)
	next.Family = strings.ToLower(next.Family)
	next.Kind = kindOfFamily(next.Family)
	next.Default, next.HasDefault = preset.String, preset.Valid
	extra = strings.ToUpper(extra)
	next.CountsUp = strings.Contains(extra, "AUTO_INCREMENT")
	// DEFAULT_GENERATED is a default that is an expression, and such a column can be written.
	next.IsGenerated = strings.Contains(extra, "VIRTUAL") || strings.Contains(extra, "STORED") ||
		strings.Contains(extra, "PERSISTENT")
	return next, err
}

func (c *Client) addIndexes(ctx context.Context, ref TableRef, table *Table) error {
	parts, err := collect(ctx, c.pool, func(row *sql.Rows) (Index, error) {
		part := Index{Columns: []string{""}}
		return part, row.Scan(&part.Name, &part.IsUnique, &part.Columns[0])
	}, selectIndexes, ref.Database, ref.Name)
	table.Indexes = joinParts(parts)
	for _, index := range table.Indexes {
		if index.Name == primaryIndex {
			table.Key = index.Columns
		}
	}
	for position := range table.Columns {
		table.Columns[position].IsPrimary = slices.Contains(table.Key, table.Columns[position].Name)
	}
	return err
}

// joinParts makes one index of the rows with the same name, which follow each other.
func joinParts(parts []Index) []Index {
	joined := []Index{}
	for _, part := range parts {
		if last := len(joined) - 1; last >= 0 && joined[last].Name == part.Name {
			joined[last].Columns = append(joined[last].Columns, part.Columns...)
			continue
		}
		joined = append(joined, part)
	}
	return joined
}

// foreignKeyPart is one column of a foreign key.
type foreignKeyPart struct {
	constraint string
	column     string
	pointsTo   Reference
}

func (c *Client) addReferences(ctx context.Context, ref TableRef, table *Table) error {
	parts, err := collect(ctx, c.pool, func(row *sql.Rows) (foreignKeyPart, error) {
		var part foreignKeyPart
		target := &part.pointsTo
		return part, row.Scan(&part.constraint, &part.column, &target.Table.Database, &target.Table.Name, &target.Column)
	}, selectReferences, ref.Database, ref.Name)
	columnsOf := map[string]int{}
	for _, part := range parts {
		columnsOf[part.constraint]++
	}
	for _, part := range parts {
		// One column of several does not lead to one row.
		position := slices.IndexFunc(table.Columns, func(column Column) bool { return column.Name == part.column })
		if position >= 0 && columnsOf[part.constraint] == 1 {
			table.Columns[position].PointsTo = &part.pointsTo
		}
	}
	return err
}

// CreateStatement returns the CREATE TABLE or CREATE VIEW of a table.
//
//	script, err := client.CreateStatement(ctx, orders)
func (c *Client) CreateStatement(ctx context.Context, ref TableRef) (string, error) {
	statements, err := collect(ctx, c.pool, func(row *sql.Rows) (string, error) {
		// A view has two more columns than a table.
		names, err := row.Columns()
		if err != nil {
			return "", err
		}
		fields := make([]sql.NullString, len(names))
		if err := row.Scan(pointersTo(fields)...); err != nil || len(fields) < 2 {
			return "", err
		}
		return fields[1].String, nil
	}, `SHOW CREATE TABLE `+ref.quoted())
	if err != nil || len(statements) == 0 {
		return "", err
	}
	return statements[0], nil
}

// pointersTo is what Scan takes, which is untyped.
func pointersTo[T any](fields []T) []any {
	pointers := make([]any, len(fields))
	for index := range fields {
		pointers[index] = &fields[index]
	}
	return pointers
}
