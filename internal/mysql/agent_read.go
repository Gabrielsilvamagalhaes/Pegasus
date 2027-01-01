package mysql

import (
	"context"
	"database/sql"
	"strconv"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// MaxReadBytes is how much of a result ReadAll keeps in memory. It is far more than an
// agent can take in, and there so that one query cannot use up the memory of this computer.
const MaxReadBytes = 32 * 1024 * 1024

// Why CheckReading refuses, beside ReadOnly and EmptyQuery.
const (
	// SeveralStatements means that an agent sent more than one statement.
	SeveralStatements FailureKind = "several_statements"
	// ServerFile means that a query reads a file of the computer that MySQL runs on.
	ServerFile FailureKind = "server_file"
)

// CheckReading tells why an agent cannot run text, or returns nil. What a backslash means
// is up to the server, so ReadAll looks again once it is connected.
//
//	if err := mysql.CheckReading("DELETE FROM orders"); err != nil { return err }
func CheckReading(text string) error {
	err := checkReading(sqltext.Split(text, sqltext.BackslashEscapes))
	if err == nil || checkReading(sqltext.Split(text, sqltext.PlainBackslashes)) == nil {
		return nil
	}
	return err
}

func checkReading(statements []sqltext.Statement) error {
	switch {
	case len(statements) == 0:
		return &Failure{Kind: EmptyQuery}
	case len(statements) > 1:
		return &Failure{Kind: SeveralStatements, Params: map[string]string{"statements": strconv.Itoa(len(statements))}}
	case statements[0].ReadsServerFile():
		return &Failure{Kind: ServerFile}
	}
	return allowed(statements, true)
}

// ReadAll runs the only statement of a query in a read only session, also while the user
// lets the connection change data, and returns all rows with their whole values. HasMore is
// set when they are more than MaxReadBytes.
//
//	result, err := client.ReadAll(ctx, tab, mysql.Query{Text: "SELECT * FROM orders", Database: "shop"})
func (c *Client) ReadAll(ctx context.Context, id TabID, query Query) (Result, error) {
	var result Result
	err := c.withinMode(ctx, id, query, true, func(
		ctx context.Context, tab *queryTab, statements []sqltext.Statement,
	) error {
		if err := checkReading(statements); err != nil {
			return err
		}
		started := time.Now()
		var err error
		result, err = tab.runUntil(ctx, statements[0], &byteCount{left: MaxReadBytes})
		result.Statements, result.Milliseconds = 1, time.Since(started).Milliseconds()
		return err
	})
	return result, err
}

// byteCount is an amount of whole values.
type byteCount struct{ left int }

func (b *byteCount) isReachedBy(*Result) bool { return b.left <= 0 }

func (b *byteCount) cell(raw sql.RawBytes, kind Kind) Cell {
	cell := cellOf(raw, kind)
	// A value takes some memory by itself, also an empty one.
	b.left -= len(cell.Text) + cellCost
	return cell
}

const cellCost = 24
