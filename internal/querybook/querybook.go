// Package querybook keeps the queries of the user's databases: those they saved by name,
// and those that ran. They are in the application database of this computer and nowhere
// else, and a statement that sets a password is not among those that ran.
package querybook

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed migrations
var migrations embed.FS

// Migrations returns the scripts of the tables this package owns. They refer to that of
// package database.
//
//	storage := sqlitedb.New(path, host.Migrations(), database.Migrations(), querybook.Migrations())
func Migrations() fs.FS { return migrations }

// Storage gives access to the migrated database of Pegasus. *sqlitedb.Database
// implements it.
//
//	var storage querybook.Storage = sqlitedb.New(path, querybook.Migrations())
type Storage interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Conditions callers branch on with errors.Is.
var (
	// ErrInvalid means that a query cannot be saved as typed.
	ErrInvalid = errors.New("invalid saved query")
	// ErrNameTaken means that another saved query of the connection has the name.
	ErrNameTaken = errors.New("name of a saved query taken")
	// ErrNotFound means that no saved query has the ID.
	ErrNotFound = errors.New("saved query not found")
)

// Failure is an error the user can act on, with a code the interface translates.
//
//	var failure *querybook.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code     string
	value    string
	expected string
	cause    error
}

// Error names the received value and the expected format.
//
//	failure.Error() // `invalid saved query: "": expected a name of 1-100 characters`
func (f *Failure) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", f.cause, f.value, f.expected)
}

// Unwrap returns ErrInvalid, ErrNameTaken or ErrNotFound.
//
//	errors.Is(failure, querybook.ErrNameTaken)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "querybook.<code>".
//
//	failure.FailureCode() // "querybook.name_taken"
func (f *Failure) FailureCode() string { return "querybook." + f.code }

// FailureParams returns the received value for the translation.
//
//	failure.FailureParams() // {"value": "Best customers"}
func (f *Failure) FailureParams() map[string]string { return map[string]string{"value": f.value} }

// listRows reads every row of a statement. The arguments are whatever it binds, which
// database/sql takes untyped.
func listRows[T any](
	ctx context.Context, storage Storage, read func(*sql.Rows) (T, error), statement string, arguments ...any,
) (listed []T, err error) {
	handle, err := storage.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, statement, arguments...)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []T{}
	for rows.Next() {
		next, err := read(rows)
		if err != nil {
			return nil, err
		}
		listed = append(listed, next)
	}
	return listed, rows.Err()
}

// change runs a statement and returns how many rows it touched.
func change(ctx context.Context, storage Storage, statement string, arguments ...any) (int64, error) {
	handle, err := storage.Handle(ctx)
	if err != nil {
		return 0, err
	}
	result, err := handle.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
