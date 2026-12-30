// Package systemtray knows whether Pegasus goes on in the system tray once its
// window is closed: what the user chose, and whether the desktop has a tray.
package systemtray

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"sync/atomic"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns.
//
//	database := sqlitedb.New(path, systemtray.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	selectKeepsRunning = `SELECT keeps_running FROM tray_settings WHERE id = 1`
	upsertKeepsRunning = `INSERT INTO tray_settings (id, keeps_running) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET keeps_running = excluded.keeps_running`
	// It changes no row when the user was told before.
	markTold = `INSERT INTO tray_settings (id, is_told) VALUES (1, 1)
		ON CONFLICT (id) DO UPDATE SET is_told = 1 WHERE is_told = 0`
)

// Database gives access to the migrated database. *sqlitedb.Database implements it.
//
//	var database systemtray.Database = sqlitedb.New(path, systemtray.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// ClosingSetting is whether Pegasus goes on after its window is closed, as the user
// chose. It does unless they turned it off (issue #41).
//
//	setting := systemtray.NewClosingSetting(ctx, database)
//	err := setting.SetKeepsRunning(ctx, false)
type ClosingSetting struct {
	database     Database
	keepsRunning atomic.Bool
}

// NewClosingSetting reads what was saved last. When that cannot be read it is on:
// a window that hides loses nothing, and one that quits ends every session.
//
//	setting := systemtray.NewClosingSetting(ctx, database)
func NewClosingSetting(ctx context.Context, database Database) *ClosingSetting {
	setting := &ClosingSetting{database: database}
	keepsRunning, err := setting.read(ctx)
	if err != nil {
		slog.Error("tray_setting_unreadable", "error", err.Error())
	}
	setting.keepsRunning.Store(keepsRunning || err != nil)
	return setting
}

func (c *ClosingSetting) read(ctx context.Context) (keepsRunning bool, err error) {
	handle, err := c.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	err = handle.QueryRowContext(ctx, selectKeepsRunning).Scan(&keepsRunning)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return keepsRunning, err
}

// KeepsRunning tells what the user chose.
//
//	if setting.KeepsRunning() { hide(window) }
func (c *ClosingSetting) KeepsRunning() bool { return c.keepsRunning.Load() }

// SetKeepsRunning saves the choice. When it cannot be saved nothing changes.
//
//	err := setting.SetKeepsRunning(ctx, false)
func (c *ClosingSetting) SetKeepsRunning(ctx context.Context, keepsRunning bool) error {
	handle, err := c.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save what closing the window does: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertKeepsRunning, keepsRunning); err != nil {
		return fmt.Errorf("save what closing the window does: %w", err)
	}
	c.keepsRunning.Store(keepsRunning)
	return nil
}

// TakeFirstTime tells whether the user was never told that Pegasus goes on, and
// remembers that they are now. When that cannot be saved it says no: a notice at
// every closing is worse than none.
//
//	if setting.TakeFirstTime(ctx) { notifier.Notify(title, text) }
func (c *ClosingSetting) TakeFirstTime(ctx context.Context) bool {
	changed, err := c.markTold(ctx)
	if err != nil {
		slog.Warn("tray_notice_not_saved", "error", err.Error())
	}
	return err == nil && changed > 0
}

func (c *ClosingSetting) markTold(ctx context.Context) (changed int64, err error) {
	handle, err := c.database.Handle(ctx)
	if err != nil {
		return 0, err
	}
	result, err := handle.ExecContext(ctx, markTold)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}
