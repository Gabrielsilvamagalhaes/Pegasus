package mysql

import (
	"context"
	"database/sql"
	"encoding/csv"
	"errors"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// SaveRows writes all rows of a selection as CSV, with whole values. NULL is an empty field.
//
//	err := client.SaveRows(ctx, orders, selection, file)
func (c *Client) SaveRows(ctx context.Context, ref TableRef, selection Selection, to io.Writer) error {
	table, err := c.known(ctx, ref)
	if err != nil {
		return err
	}
	query, err := c.selectRows(ctx, ref, table, selection)
	if err != nil {
		return err
	}
	return failureOf(writeCSV(ctx, c.pool, "SELECT "+query, to))
}

// SaveResult runs the last statement of a query again, which has to be one that reads, and
// writes all of its rows as CSV.
//
//	err := client.SaveResult(ctx, "query-1", query, file)
func (c *Client) SaveResult(ctx context.Context, id TabID, query Query, to io.Writer) error {
	query.OnlyLast = true
	return c.within(ctx, id, query, func(ctx context.Context, tab *queryTab, statements []sqltext.Statement) error {
		return writeCSV(ctx, tab.connection, statements[0].Text, to)
	})
}

func writeCSV(ctx context.Context, from queryer, query string, to io.Writer) (err error) {
	rows, err := from.QueryContext(ctx, query)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	columns, err := resultColumns(rows)
	if err != nil {
		return err
	}
	names := make([]string, len(columns))
	for index, column := range columns {
		names[index] = column.Name
	}
	writer := csv.NewWriter(to)
	if err := writer.Write(names); err != nil {
		return err
	}
	return writeRecords(rows, kindsOfResult(columns), writer)
}

func writeRecords(rows *sql.Rows, kinds []Kind, writer *csv.Writer) error {
	record := make([]string, len(kinds))
	for rows.Next() {
		cells, err := readCells(rows, kinds, cellOf)
		if err != nil {
			return err
		}
		for index, cell := range cells {
			record[index] = cell.Text
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}
	writer.Flush()
	return errors.Join(rows.Err(), writer.Error())
}
