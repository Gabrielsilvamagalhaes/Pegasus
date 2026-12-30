package mysql

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// FileFormat is how saved rows are written. Its text is also the extension of the file.
//
//	name := "orders." + string(mysql.JSONFile)
type FileFormat string

// The formats of a file.
const (
	// CSVFile has the names of the columns in its first line. NULL is an empty field.
	CSVFile FileFormat = "csv"
	// JSONFile is a list with one object for each row.
	JSONFile FileFormat = "json"
)

// rowFile writes rows in one format. start comes first and finish last, both once.
type rowFile interface {
	start(columns []ResultColumn) error
	add(cells []Cell) error
	finish() error
}

func newRowFile(format FileFormat, to io.Writer) (rowFile, error) {
	switch format {
	case CSVFile:
		return newCSVRows(to), nil
	case JSONFile:
		return newJSONRows(to), nil
	}
	return nil, fmt.Errorf("invalid file format %q: expected csv or json", format)
}

// SaveRows writes all rows of a selection to a file, with whole values.
//
//	err := client.SaveRows(ctx, orders, selection, mysql.CSVFile, file)
func (c *Client) SaveRows(
	ctx context.Context, ref TableRef, selection Selection, format FileFormat, to io.Writer,
) error {
	file, err := newRowFile(format, to)
	if err != nil {
		return err
	}
	table, err := c.known(ctx, ref)
	if err != nil {
		return err
	}
	query, err := c.selectRows(ctx, ref, table, selection)
	if err != nil {
		return err
	}
	return failureOf(writeRows(ctx, c.pool, "SELECT "+query, file))
}

// SaveResult runs the last statement of a query again, which has to be one that reads, and
// writes all of its rows to a file.
//
//	err := client.SaveResult(ctx, "query-1", query, mysql.JSONFile, file)
func (c *Client) SaveResult(ctx context.Context, id TabID, query Query, format FileFormat, to io.Writer) error {
	file, err := newRowFile(format, to)
	if err != nil {
		return err
	}
	query.OnlyLast = true
	return c.within(ctx, id, query, func(ctx context.Context, tab *queryTab, statements []sqltext.Statement) error {
		return writeRows(ctx, tab.connection, statements[0].Text, file)
	})
}

func writeRows(ctx context.Context, from queryer, query string, file rowFile) (err error) {
	rows, err := from.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	columns, err := resultColumns(rows)
	if err != nil {
		return err
	}
	if err := file.start(columns); err != nil {
		return err
	}
	return errors.Join(addRows(rows, kindsOfResult(columns), file), file.finish())
}

func addRows(rows *sql.Rows, kinds []Kind, file rowFile) error {
	for rows.Next() {
		cells, err := readCells(rows, kinds, cellOf)
		if err != nil {
			return err
		}
		if err := file.add(cells); err != nil {
			return err
		}
	}
	return rows.Err()
}
