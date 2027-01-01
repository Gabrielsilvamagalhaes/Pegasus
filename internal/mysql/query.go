package mysql

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// ResultRows is how many rows of a result the user gets at first, and with every "more".
const ResultRows = 1000

// Query is what the user runs in a tab.
//
//	query := mysql.Query{Text: "SELECT * FROM orders", Database: "shop"}
type Query struct {
	// Text can hold several statements. They run one after another, and the result is of the last.
	Text string `json:"text"`
	// Database is the one that names without a database are in, when the tab runs its first query.
	Database string `json:"database"`
	// Limit is how many rows to read, and 0 for ResultRows.
	Limit int `json:"limit"`
	// OnlyLast runs the last statement alone, to read more of its rows. It has to be one that reads.
	OnlyLast bool `json:"onlyLast"`
	// IsConfirmed is the answer of the user to EveryRow.
	IsConfirmed bool `json:"isConfirmed"`
}

// ResultColumn is one column of a result.
//
//	for _, column := range result.Columns { show(column.Name) }
type ResultColumn struct {
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
}

// Result is what the last statement of a query gave.
//
//	result, err := client.Run(ctx, tab, query)
type Result struct {
	// Columns is empty for a statement that gives no rows.
	Columns []ResultColumn `json:"columns"`
	Rows    [][]Cell       `json:"rows"`
	// HasMore tells that there are rows after the limit.
	HasMore bool `json:"hasMore"`
	// CanRepeat tells that the statement only reads, so that more of it can be read.
	CanRepeat bool `json:"canRepeat"`
	// Changed is how many rows a statement without rows reached.
	Changed      int64 `json:"changed"`
	Statements   int   `json:"statements"`
	Milliseconds int64 `json:"milliseconds"`
}

// Run runs a query in a tab, which has a connection of its own: what one query sets is
// there for the next. It fails with EveryRow until the user confirms a statement that
// reaches every row of a table, and with ReadOnly before anything is sent.
//
//	result, err := client.Run(ctx, "query-1", mysql.Query{Text: "SELECT 1"})
func (c *Client) Run(ctx context.Context, id TabID, query Query) (Result, error) {
	var result Result
	err := c.within(ctx, id, query, func(ctx context.Context, tab *queryTab, statements []sqltext.Statement) error {
		if err := tab.confirm(ctx, statements, query); err != nil {
			return err
		}
		started := time.Now()
		var err error
		for index, statement := range statements {
			limit := 0
			if index == len(statements)-1 {
				limit = max(query.Limit, ResultRows)
			}
			if result, err = tab.run(ctx, statement, limit); err != nil {
				return atStatement(err, index, len(statements))
			}
		}
		result.Statements, result.Milliseconds = len(statements), time.Since(started).Milliseconds()
		return nil
	})
	return result, err
}

// atStatement says which of several statements failed: those before it did run.
func atStatement(err error, index, count int) error {
	err = failureOf(err)
	if count == 1 {
		return err
	}
	return with(with(err, "statement", strconv.Itoa(index+1)), "statements", strconv.Itoa(count))
}

// Stop ends what a tab runs, and leaves its connection and an open transaction as they
// are. It does nothing when nothing runs.
//
//	client.Stop(ctx, "query-1")
func (c *Client) Stop(ctx context.Context, id TabID) {
	c.mutex.Lock()
	tab := c.tabs[id]
	c.mutex.Unlock()
	if tab != nil {
		tab.stop(ctx)
	}
}

// CloseTab ends the connection of a tab, with whatever it runs.
//
//	client.CloseTab("query-1")
func (c *Client) CloseTab(id TabID) {
	c.mutex.Lock()
	tab := c.tabs[id]
	delete(c.tabs, id)
	c.mutex.Unlock()
	if tab != nil {
		tab.drop()
	}
}

// within prepares the connection of a tab, and gives work the statements that may run.
func (c *Client) within(
	ctx context.Context, id TabID, query Query,
	work func(ctx context.Context, tab *queryTab, statements []sqltext.Statement) error,
) error {
	return c.withinMode(ctx, id, query, c.readOnly.Load(), work)
}

func (c *Client) withinMode(
	ctx context.Context, id TabID, query Query, isReadOnly bool,
	work func(ctx context.Context, tab *queryTab, statements []sqltext.Statement) error,
) error {
	tab := c.tab(id)
	if !tab.running.TryLock() {
		return &Failure{Kind: Busy}
	}
	defer tab.running.Unlock()
	ctx, finish := tab.begin(ctx)
	defer finish()
	statements, err := tab.prepare(ctx, query, isReadOnly)
	if err == nil {
		err = work(ctx, tab, statements)
	}
	return tab.explain(ctx, err)
}

// prepare returns the statements of query, once there is a connection for them.
func (t *queryTab) prepare(ctx context.Context, query Query, isReadOnly bool) ([]sqltext.Statement, error) {
	if err := t.connect(ctx, query.Database); err != nil {
		return nil, err
	}
	if err := t.restrict(ctx, isReadOnly); err != nil {
		return nil, err
	}
	statements, err := t.read(ctx, query)
	if err != nil {
		return nil, err
	}
	return statements, allowed(statements, isReadOnly || query.OnlyLast)
}

func allowed(statements []sqltext.Statement, onlyReads bool) error {
	for _, statement := range statements {
		if onlyReads && !statement.Reads() {
			return &Failure{Kind: ReadOnly, Params: map[string]string{"verb": statement.Verb()}}
		}
	}
	return nil
}

// confirm fails with EveryRow for the first statement that nobody confirmed.
func (t *queryTab) confirm(ctx context.Context, statements []sqltext.Statement, query Query) error {
	for _, statement := range statements {
		if query.IsConfirmed || !statement.ReachesEveryRow() {
			continue
		}
		return &Failure{Kind: EveryRow, Params: map[string]string{
			"verb": statement.Verb(), paramTable: statement.Table(), "rows": t.rowsOf(ctx, statement.Table()),
		}}
	}
	return nil
}

// rowsOf is empty when the rows cannot be counted, or not in time.
func (t *queryTab) rowsOf(ctx context.Context, table string) string {
	if table == "" {
		return ""
	}
	counted, err := collect(ctx, t.connection, func(row *sql.Rows) (string, error) {
		var rows string
		return rows, row.Scan(&rows)
	}, "SELECT "+countHint+"COUNT(*) FROM "+table)
	if err != nil || len(counted) == 0 {
		return ""
	}
	return counted[0]
}

// run runs one statement and reads up to limit of its rows.
func (t *queryTab) run(ctx context.Context, statement sqltext.Statement, limit int) (Result, error) {
	return t.runUntil(ctx, statement, rowCount(limit))
}

// enough tells whether a row that was just read is one too many.
type enough interface {
	isReachedBy(result *Result) bool
	cell(raw sql.RawBytes, kind Kind) Cell
}

// rowCount is a number of rows with values that are cut for the screen.
type rowCount int

func (r rowCount) isReachedBy(result *Result) bool { return len(result.Rows) == int(r) }

func (r rowCount) cell(raw sql.RawBytes, kind Kind) Cell { return shortened(raw, kind) }

func (t *queryTab) runUntil(ctx context.Context, statement sqltext.Statement, limit enough) (Result, error) {
	result := Result{Columns: []ResultColumn{}, Rows: [][]Cell{}, CanRepeat: statement.Reads()}
	rows, err := t.connection.QueryContext(ctx, statement.Text)
	if err != nil {
		return result, err
	}
	err = t.readResult(ctx, rows, limit, &result)
	closed := rows.Close()
	if err != nil || closed != nil && !result.HasMore {
		return result, errors.Join(err, closed)
	}
	if len(result.Columns) == 0 {
		err = t.connection.QueryRowContext(ctx, `SELECT ROW_COUNT()`).Scan(&result.Changed)
	}
	return result, err
}

func resultColumns(rows *sql.Rows) ([]ResultColumn, error) {
	types, err := rows.ColumnTypes()
	columns := make([]ResultColumn, len(types))
	for index, column := range types {
		columns[index] = ResultColumn{Name: column.Name(), Kind: kindOfResult(column)}
	}
	return columns, err
}

func (t *queryTab) readResult(ctx context.Context, rows *sql.Rows, limit enough, result *Result) error {
	columns, err := resultColumns(rows)
	if err != nil {
		return err
	}
	result.Columns = columns
	kinds := kindsOfResult(columns)
	for rows.Next() {
		if limit.isReachedBy(result) {
			result.HasMore = true
			// Closing reads the rest of the rows, which can be very many.
			t.kill(ctx)
			return nil
		}
		cells, err := readCells(rows, kinds, limit.cell)
		if err != nil {
			return err
		}
		result.Rows = append(result.Rows, cells)
	}
	return rows.Err()
}

func kindsOfResult(columns []ResultColumn) []Kind {
	kinds := make([]Kind, len(columns))
	for index, column := range columns {
		kinds[index] = column.Kind
	}
	return kinds
}
