package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

const (
	// PageRows is how many rows of a table a page has.
	PageRows = 100
	// Hints that MariaDB takes for a comment. Without them a slow question about a large
	// table goes on in the server after nobody waits for it.
	pageHint  = `/*+ MAX_EXECUTION_TIME(30000) */ `
	countHint = `/*+ MAX_EXECUTION_TIME(5000) */ `
)

// Comparison is how a filter compares a column.
//
//	filter.Comparison = mysql.Contains
type Comparison string

// The comparisons.
const (
	Is       Comparison = "is"
	IsNot    Comparison = "is_not"
	Contains Comparison = "contains"
	MoreThan Comparison = "more_than"
	LessThan Comparison = "less_than"
	IsNull   Comparison = "is_null"
)

var comparisonSigns = map[Comparison]string{Is: "=", IsNot: "<>", MoreThan: ">", LessThan: "<"}

// Selection says which rows of a table to show, and in what order.
//
//	selection := mysql.Selection{Column: "status", Comparison: mysql.Is, Value: "paid", SortBy: "id"}
type Selection struct {
	// Column is empty for all rows.
	Column     string     `json:"column"`
	Comparison Comparison `json:"comparison"`
	Value      string     `json:"value"`
	// SortBy is empty for the order of the primary key.
	SortBy     string `json:"sortBy"`
	Descending bool   `json:"descending"`
}

// Page is a part of the rows of a table. The cells are in the order of Table.Columns.
//
//	page, err := client.Rows(ctx, orders, selection, 0)
type Page struct {
	Rows [][]Cell `json:"rows"`
	// HasMore tells whether there is a row after these.
	HasMore bool `json:"hasMore"`
}

// Rows reads one page. offset counts the rows before it.
//
//	page, err := client.Rows(ctx, orders, mysql.Selection{}, 100)
func (c *Client) Rows(ctx context.Context, ref TableRef, selection Selection, offset int) (Page, error) {
	table, err := c.known(ctx, ref)
	if err != nil {
		return Page{}, err
	}
	query, err := c.selectRows(ctx, ref, table, selection)
	if err != nil {
		return Page{}, err
	}
	kinds := kindsOf(table)
	rows, err := collect(ctx, c.pool, func(row *sql.Rows) ([]Cell, error) {
		return readCells(row, kinds, shortened)
	}, fmt.Sprintf("SELECT %s%s LIMIT %d OFFSET %d", pageHint, query, PageRows+1, max(offset, 0)))
	if err != nil {
		return Page{}, err
	}
	return Page{Rows: rows[:min(len(rows), PageRows)], HasMore: len(rows) > PageRows}, nil
}

// Count counts the rows of a selection. A table that takes too long to count gives -1.
//
//	total, err := client.Count(ctx, orders, selection)
func (c *Client) Count(ctx context.Context, ref TableRef, selection Selection) (int64, error) {
	table, err := c.known(ctx, ref)
	if err != nil {
		return 0, err
	}
	condition, err := c.condition(ctx, table, selection)
	if err != nil {
		return 0, err
	}
	var total int64
	query := "SELECT " + countHint + "COUNT(*) FROM " + ref.quoted() + condition
	err = failureOf(c.pool.QueryRowContext(ctx, query).Scan(&total))
	if isKind(err, TooSlow) {
		return -1, nil
	}
	return total, err
}

// selectRows is the query of a selection behind the word SELECT.
func (c *Client) selectRows(ctx context.Context, ref TableRef, table Table, selection Selection) (string, error) {
	condition, err := c.condition(ctx, table, selection)
	if err != nil {
		return "", err
	}
	order, err := orderOf(table, selection)
	if err != nil {
		return "", err
	}
	names := make([]string, len(table.Columns))
	for index, column := range table.Columns {
		names[index] = sqltext.QuoteName(column.Name)
	}
	return strings.Join(names, ", ") + " FROM " + ref.quoted() + condition + order, nil
}

func (c *Client) condition(ctx context.Context, table Table, selection Selection) (string, error) {
	if selection.Column == "" {
		return "", nil
	}
	column, isKnown := table.column(selection.Column)
	if !isKnown {
		return "", unknownColumn(selection.Column)
	}
	backslashes, err := backslashesOf(ctx, c.pool)
	if err != nil {
		return "", err
	}
	return conditionOn(column, selection, backslashes)
}

func conditionOn(column Column, selection Selection, backslashes sqltext.Backslashes) (string, error) {
	name := sqltext.QuoteName(column.Name)
	switch selection.Comparison {
	case IsNull:
		return " WHERE " + name + " IS NULL", nil
	case Contains:
		pattern := "%" + strings.NewReplacer("|", "||", "%", "|%", "_", "|_").Replace(selection.Value) + "%"
		return " WHERE " + name + " LIKE " + sqltext.Quote(pattern, backslashes) + " ESCAPE '|'", nil
	}
	sign, isKnown := comparisonSigns[selection.Comparison]
	if !isKnown {
		return "", fmt.Errorf("invalid comparison %q: expected is, is_not, contains, more_than, less_than or is_null",
			selection.Comparison)
	}
	if column.Kind == JSON {
		name = "CAST(" + name + " AS CHAR)"
	}
	return " WHERE " + name + " " + sign + " " + literal(Cell{Text: selection.Value}, column.Kind, backslashes), nil
}

// orderOf ends in the primary key: without it rows could repeat on the next page.
func orderOf(table Table, selection Selection) (string, error) {
	var parts []string
	if selection.SortBy != "" {
		if _, isKnown := table.column(selection.SortBy); !isKnown {
			return "", unknownColumn(selection.SortBy)
		}
		part := sqltext.QuoteName(selection.SortBy)
		if selection.Descending {
			part += " DESC"
		}
		parts = append(parts, part)
	}
	for _, name := range table.Key {
		if name != selection.SortBy {
			parts = append(parts, sqltext.QuoteName(name))
		}
	}
	if len(parts) == 0 {
		return "", nil
	}
	return " ORDER BY " + strings.Join(parts, ", "), nil
}

func unknownColumn(name string) error {
	return fmt.Errorf("invalid column %q: expected one of the table", name)
}

func kindsOf(table Table) []Kind {
	kinds := make([]Kind, len(table.Columns))
	for index, column := range table.Columns {
		kinds[index] = column.Kind
	}
	return kinds
}

// backslashesOf asks for the rule that strings follow on a connection.
func backslashesOf(ctx context.Context, from queryer) (sqltext.Backslashes, error) {
	plain, err := collect(ctx, from, func(row *sql.Rows) (bool, error) {
		var isPlain bool
		return isPlain, row.Scan(&isPlain)
	}, `SELECT FIND_IN_SET('NO_BACKSLASH_ESCAPES', @@SESSION.sql_mode) > 0`)
	if err != nil {
		return sqltext.BackslashEscapes, err
	}
	return sqltext.Backslashes(len(plain) == 0 || !plain[0]), nil
}
