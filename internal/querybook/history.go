package querybook

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// MaxRuns is how many queries of one connection are remembered.
const MaxRuns = 500

const (
	upsertRun = `INSERT INTO ran_queries
		(connection_id, database, text, ran_at, times, outcome, amount, has_more, milliseconds, message)
		VALUES (?, ?, ?, ?, 1, ?, ?, ?, ?, ?)
		ON CONFLICT (connection_id, database, text) DO UPDATE SET ran_at = excluded.ran_at, times = times + 1,
		outcome = excluded.outcome, amount = excluded.amount, has_more = excluded.has_more,
		milliseconds = excluded.milliseconds, message = excluded.message`
	deleteOldest = `DELETE FROM ran_queries WHERE connection_id = ?1 AND id NOT IN
		(SELECT id FROM ran_queries WHERE connection_id = ?1 ORDER BY ran_at DESC, id DESC LIMIT ?2)`
	selectRuns = `SELECT id, database, text, ran_at, times, outcome, amount, has_more, milliseconds, message
		FROM ran_queries WHERE connection_id = ? ORDER BY ran_at DESC, id DESC`
	deleteRun  = `DELETE FROM ran_queries WHERE connection_id = ? AND id = ?`
	deleteRuns = `DELETE FROM ran_queries WHERE connection_id = ?`
)

// Outcome is how a query ended.
//
//	if run.Outcome == querybook.Failed { show(run.Message) }
type Outcome string

// The ways a query ends.
const (
	// Read gave rows, as many as Run.Amount.
	Read Outcome = "read"
	// Changed gave none, and reached Run.Amount rows.
	Changed Outcome = "changed"
	// Failed is for the reason in Run.Message.
	Failed Outcome = "failed"
	// Stopped is by the user.
	Stopped Outcome = "stopped"
)

// RunID identifies a query in the history.
//
//	err := history.Remove(ctx, connection.ID, run.ID)
type RunID int64

// Run is a query that the user ran, the last time it did.
//
//	run := querybook.Run{Database: "shop", Text: "SELECT 1", Outcome: querybook.Read, Amount: 1}
type Run struct {
	Database string  `json:"database"`
	Text     string  `json:"text"`
	Outcome  Outcome `json:"outcome"`
	Amount   int64   `json:"amount"`
	// HasMore tells that there are more rows than Amount.
	HasMore      bool   `json:"hasMore"`
	Milliseconds int64  `json:"milliseconds"`
	Message      string `json:"message"`
}

// RememberedRun is a Run of the history. The same text in the same database is there once.
//
//	for _, run := range runs { show(run.Text, run.Times) }
type RememberedRun struct {
	ID RunID `json:"id"`
	Run
	// RanAt is in milliseconds since 1970.
	RanAt int64 `json:"ranAt"`
	// Times is how often it ran.
	Times int `json:"times"`
}

// History stores the queries that ran. Its errors never quote one.
//
//	history := querybook.NewHistory(storage, time.Now)
type History struct {
	storage Storage
	now     func() time.Time
}

// NewHistory returns the history in storage. now is the clock.
//
//	history := querybook.NewHistory(storage, time.Now)
func NewHistory(storage Storage, now func() time.Time) *History {
	return &History{storage: storage, now: now}
}

// Remember keeps a run as the latest one of the connection, unless its text sets a
// password or is too long. The oldest go once there are more than MaxRuns.
//
//	err := history.Remember(ctx, connection.ID, run)
func (h *History) Remember(ctx context.Context, connection database.ID, run Run) error {
	run.Text = strings.TrimSpace(run.Text)
	if run.Text == "" || len(run.Text) > maxTextBytes || sqltext.SetsPassword(run.Text) {
		return nil
	}
	_, err := change(ctx, h.storage, upsertRun, connection, run.Database, run.Text, h.now().UnixMilli(),
		run.Outcome, run.Amount, run.HasMore, run.Milliseconds, run.Message)
	if err != nil {
		return fmt.Errorf("remember a query of connection %q: %w", connection, err)
	}
	if _, err := change(ctx, h.storage, deleteOldest, connection, MaxRuns); err != nil {
		return fmt.Errorf("drop the oldest queries of connection %q: %w", connection, err)
	}
	return nil
}

// List returns what ran in a connection, the latest first.
//
//	runs, err := history.List(ctx, connection.ID)
func (h *History) List(ctx context.Context, connection database.ID) ([]RememberedRun, error) {
	read := func(rows *sql.Rows) (RememberedRun, error) {
		var next RememberedRun
		return next, rows.Scan(&next.ID, &next.Database, &next.Text, &next.RanAt, &next.Times, &next.Outcome,
			&next.Amount, &next.HasMore, &next.Milliseconds, &next.Message)
	}
	runs, err := listRows(ctx, h.storage, read, selectRuns, connection)
	if err != nil {
		return nil, fmt.Errorf("list the queries that ran in connection %q: %w", connection, err)
	}
	return runs, nil
}

// Remove takes one query out of the history. It is no error when it is not there.
//
//	err := history.Remove(ctx, connection.ID, run.ID)
func (h *History) Remove(ctx context.Context, connection database.ID, id RunID) error {
	if _, err := change(ctx, h.storage, deleteRun, connection, id); err != nil {
		return fmt.Errorf("remove query %d of connection %q: %w", id, connection, err)
	}
	return nil
}

// Forget removes everything that ran in a connection. Saved queries stay.
//
//	err := history.Forget(ctx, connection.ID)
func (h *History) Forget(ctx context.Context, connection database.ID) error {
	if _, err := change(ctx, h.storage, deleteRuns, connection); err != nil {
		return fmt.Errorf("forget the queries of connection %q: %w", connection, err)
	}
	return nil
}
