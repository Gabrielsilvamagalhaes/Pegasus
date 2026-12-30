package approval

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"strconv"
	"time"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns.
//
//	database := sqlitedb.New(path, approval.Migrations())
func Migrations() fs.FS { return migrationFiles }

// Limits of how long a request waits. Below a minute nobody gets to read it, and
// after an hour the question is an old one.
const (
	MinTimeoutMinutes = 1
	MaxTimeoutMinutes = 60
	// NoTimeout, as minutes or as a duration, has requests wait until they are answered.
	NoTimeout = 0
)

const defaultMinutes = int(DefaultTimeout / time.Minute)

const (
	selectTimeout = `SELECT timeout_minutes, is_unlimited FROM approval_settings WHERE id = 1`
	upsertTimeout = `INSERT INTO approval_settings (id, timeout_minutes, is_unlimited) VALUES (1, ?, ?)
		ON CONFLICT (id) DO UPDATE SET timeout_minutes = excluded.timeout_minutes, is_unlimited = excluded.is_unlimited`
)

// Database gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database approval.Database = sqlitedb.New(path, approval.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// TimeoutSetting is how long the requests of a queue wait, as the user chose.
//
//	setting := approval.NewTimeoutSetting(ctx, database, queue)
//	err := setting.SetMinutes(ctx, 10)
type TimeoutSetting struct {
	database Database
	queue    *Queue
}

// NewTimeoutSetting applies what was saved last to queue. The default stays when
// that cannot be read.
//
//	setting := approval.NewTimeoutSetting(ctx, database, queue)
func NewTimeoutSetting(ctx context.Context, database Database, queue *Queue) *TimeoutSetting {
	setting := &TimeoutSetting{database: database, queue: queue}
	minutes, err := setting.read(ctx)
	if err != nil {
		slog.Error("approval_timeout_unreadable", "error", err.Error())
		return setting
	}
	queue.setTimeout(time.Duration(minutes) * time.Minute)
	return setting
}

// Minutes returns how long the next request waits, or NoTimeout.
//
//	shown := setting.Minutes()
func (s *TimeoutSetting) Minutes() int { return int(s.queue.currentTimeout() / time.Minute) }

// SetMinutes saves how long requests wait, from the next one on. It fails with an
// *InvalidTimeout outside of MinTimeoutMinutes to MaxTimeoutMinutes, unless it is
// NoTimeout.
//
//	err := setting.SetMinutes(ctx, 10)
func (s *TimeoutSetting) SetMinutes(ctx context.Context, minutes int) error {
	if err := checkMinutes(minutes); err != nil {
		return err
	}
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the approval timeout: %w", err)
	}
	stored, isUnlimited := minutes, minutes == NoTimeout
	if isUnlimited {
		stored = defaultMinutes // which the table wants in any case
	}
	if _, err := handle.ExecContext(ctx, upsertTimeout, stored, isUnlimited); err != nil {
		return fmt.Errorf("save the approval timeout: %w", err)
	}
	s.queue.setTimeout(time.Duration(minutes) * time.Minute)
	return nil
}

func (s *TimeoutSetting) read(ctx context.Context) (minutes int, err error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return 0, err
	}
	isUnlimited := false
	err = handle.QueryRowContext(ctx, selectTimeout).Scan(&minutes, &isUnlimited)
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return defaultMinutes, nil
	case err != nil:
		return 0, err
	case isUnlimited:
		return NoTimeout, nil
	default:
		return minutes, checkRange(minutes)
	}
}

func checkMinutes(minutes int) error {
	if minutes == NoTimeout {
		return nil
	}
	return checkRange(minutes)
}

func checkRange(minutes int) error {
	if minutes < MinTimeoutMinutes || minutes > MaxTimeoutMinutes {
		return &InvalidTimeout{Minutes: minutes}
	}
	return nil
}

// InvalidTimeout is a timeout that cannot be saved. It has a code that the
// interface translates.
//
//	var invalid *approval.InvalidTimeout
//	if errors.As(err, &invalid) { explain(invalid.Minutes) }
type InvalidTimeout struct{ Minutes int }

// Error names the received value and the expected range.
//
//	message := invalid.Error()
func (i *InvalidTimeout) Error() string {
	return fmt.Sprintf("invalid approval timeout of %d minutes: expected %d to %d, or 0 for no limit", i.Minutes, MinTimeoutMinutes, MaxTimeoutMinutes)
}

// FailureCode returns "approval.invalid_timeout".
//
//	invalid.FailureCode()
func (*InvalidTimeout) FailureCode() string { return "approval.invalid_timeout" }

// FailureParams returns the received value and the range for the translation.
//
//	invalid.FailureParams() // {"value": "61", "min": "1", "max": "60"}
func (i *InvalidTimeout) FailureParams() map[string]string {
	return map[string]string{
		"value": strconv.Itoa(i.Minutes), "min": strconv.Itoa(MinTimeoutMinutes), "max": strconv.Itoa(MaxTimeoutMinutes),
	}
}
