package mysql

import (
	"context"
	"database/sql"
	"errors"
	"slices"
)

const (
	selectDatabases = `SELECT SCHEMA_NAME FROM information_schema.SCHEMATA ORDER BY SCHEMA_NAME`
	selectTables    = `SELECT TABLE_NAME, TABLE_TYPE <> 'BASE TABLE', TABLE_ROWS
		FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME`
)

// ownDatabases are those that MySQL keeps for itself. They show only when chosen by name.
var ownDatabases = []string{"information_schema", "mysql", "performance_schema", "sys"}

// TableSummary is one table or view of a database.
//
//	for _, table := range tables { show(table.Name, table.Rows) }
type TableSummary struct {
	Name   string `json:"name"`
	IsView bool   `json:"isView"`
	// Rows is what MySQL estimates, and -1 for a view.
	Rows int64 `json:"rows"`
}

// Databases lists what the user can see: the database of the settings, or all of them.
//
//	names, err := client.Databases(ctx)
func (c *Client) Databases(ctx context.Context) ([]string, error) {
	if c.settings.Database != "" {
		return []string{c.settings.Database}, nil
	}
	names, err := collect(ctx, c.pool, func(row *sql.Rows) (string, error) {
		var name string
		return name, row.Scan(&name)
	}, selectDatabases)
	return slices.DeleteFunc(names, func(name string) bool { return slices.Contains(ownDatabases, name) }), err
}

// Tables lists the tables and views of a database by name.
//
//	tables, err := client.Tables(ctx, "shop")
func (c *Client) Tables(ctx context.Context, database string) ([]TableSummary, error) {
	return collect(ctx, c.pool, func(row *sql.Rows) (TableSummary, error) {
		var next TableSummary
		var rows sql.NullInt64
		err := row.Scan(&next.Name, &next.IsView, &rows)
		next.Rows = -1
		if rows.Valid && !next.IsView {
			next.Rows = rows.Int64
		}
		return next, err
	}, selectTables, database)
}

// queryer is what a pool, a connection and a transaction share.
type queryer interface {
	QueryContext(ctx context.Context, query string, arguments ...any) (*sql.Rows, error)
}

// collect reads all rows of a query. The arguments are what it binds, which
// database/sql takes untyped. It never returns a nil slice without an error.
func collect[T any](
	ctx context.Context, from queryer, read func(*sql.Rows) (T, error), query string, arguments ...any,
) (collected []T, err error) {
	rows, err := from.QueryContext(ctx, query, arguments...)
	if err != nil {
		return nil, failureOf(err)
	}
	defer func() { err = failureOf(errors.Join(err, rows.Close())) }()
	collected = []T{}
	for rows.Next() {
		next, err := read(rows)
		if err != nil {
			return nil, err
		}
		collected = append(collected, next)
	}
	return collected, rows.Err()
}
