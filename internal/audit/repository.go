package audit

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	closeInterrupted = `UPDATE audit_entries
		SET outcome = CASE WHEN outcome = 'pending' AND is_transfer = 1 THEN 'not_run' ELSE 'unknown' END
		WHERE outcome IN ('running', 'pending')`
	insertEntry = `INSERT INTO audit_entries
		(recorded_at, client_id, session_id, host_id, host_name, command, cut, invalid_input, is_transfer, shared, is_input,
		is_query, database_name, decision, outcome)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', 'pending')`
	finishEntry = `UPDATE audit_entries SET decision = ?, outcome = ?, exit_code = ? WHERE seq = ?`
)

// Database gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database audit.Database = sqlitedb.New(path, audit.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// WallClock tells the time. The system clock is the default.
//
//	journal := audit.NewRepository(database).WithClock(clock)
type WallClock interface {
	Now() time.Time
}

type systemWallClock struct{}

func (systemWallClock) Now() time.Time { return time.Now() }

// Repository keeps the record in SQLite. It is safe for concurrent use.
//
//	journal := audit.NewRepository(database)
type Repository struct {
	database Database
	clock    WallClock
}

// NewRepository returns the repository over database.
//
//	journal := audit.NewRepository(sqlitedb.New(path, audit.Migrations()))
func NewRepository(database Database) *Repository {
	return &Repository{database: database, clock: systemWallClock{}}
}

// WithClock changes the clock that dates the entries. Call it before the first
// Begin.
//
//	journal := audit.NewRepository(database).WithClock(clock)
func (r *Repository) WithClock(clock WallClock) *Repository {
	r.clock = clock
	return r
}

// Begin records an attempt, without a result yet. Its errors never quote the
// command.
//
//	id, err := journal.Begin(ctx, attempt)
func (r *Repository) Begin(ctx context.Context, attempt Attempt) (EntryID, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return 0, err
	}
	command, cut := bounded(attempt.Command, MaxCommandBytes)
	sessionID, _ := bounded(string(attempt.SessionID), maxSessionBytes)
	written, err := handle.ExecContext(ctx, insertEntry, r.clock.Now().UnixMilli(), attempt.ClientID, sessionID,
		attempt.HostID, attempt.HostName, []byte(command), cut, attempt.InvalidInput, attempt.IsTransfer, attempt.Shared, attempt.IsInput,
		attempt.IsQuery, attempt.DatabaseName)
	if err != nil {
		return 0, fmt.Errorf("write an audit entry of client %q: %w", attempt.ClientID, err)
	}
	id, err := written.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read the ID of an audit entry: %w", err)
	}
	return EntryID(id), nil
}

func bounded(text string, limit int) (kept string, cut bool) {
	if len(text) <= limit {
		return text, false
	}
	return text[:limit], true
}

// Finish records how an attempt ended. A later call replaces the result, as for
// a command whose end is seen after its call returned.
//
//	err := journal.Finish(ctx, id, audit.Result{Outcome: audit.OutcomeNotRun})
func (r *Repository) Finish(ctx context.Context, id EntryID, result Result) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	written, err := handle.ExecContext(ctx, finishEntry, result.Decision, result.Outcome, result.ExitCode, id)
	if err != nil {
		return fmt.Errorf("write the result of audit entry %d: %w", id, err)
	}
	changed, err := written.RowsAffected()
	if err == nil && changed == 0 {
		err = errors.New("there is no such entry")
	}
	if err != nil {
		return fmt.Errorf("write the result of audit entry %d: %w", id, err)
	}
	return nil
}

// CloseInterrupted gives the commands that an earlier run of the application left
// running an unknown outcome: nobody hears how they end anymore. The same goes for
// those whose call was still in progress, which may have run (issue #22, f87), and
// for a file transfer that was being copied; one that never started did not run
// (issue #24). Call it before the first Begin, and only in the one application that
// serves agents: the commands of another one still run. It returns how many there
// were.
//
//	closed, err := journal.CloseInterrupted(ctx)
func (r *Repository) CloseInterrupted(ctx context.Context) (int64, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return 0, err
	}
	written, err := handle.ExecContext(ctx, closeInterrupted)
	if err != nil {
		return 0, fmt.Errorf("close the audit entries of an earlier run: %w", err)
	}
	return written.RowsAffected()
}
