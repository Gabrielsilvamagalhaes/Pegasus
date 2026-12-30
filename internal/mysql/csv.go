package mysql

import (
	"encoding/csv"
	"io"
)

// csvRows writes rows as CSV. NULL is an empty field.
type csvRows struct {
	writer *csv.Writer
	record []string
}

func newCSVRows(to io.Writer) *csvRows {
	return &csvRows{writer: csv.NewWriter(to)}
}

func (c *csvRows) start(columns []ResultColumn) error {
	c.record = make([]string, len(columns))
	for index, column := range columns {
		c.record[index] = column.Name
	}
	return c.writer.Write(c.record)
}

func (c *csvRows) add(cells []Cell) error {
	for index, cell := range cells {
		c.record[index] = cell.Text
	}
	return c.writer.Write(c.record)
}

func (c *csvRows) finish() error {
	c.writer.Flush()
	return c.writer.Error()
}
