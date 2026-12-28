package update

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
//	database := sqlitedb.New(path, update.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	selectAutomatic = `SELECT automatic_checks FROM update_settings WHERE id = 1`
	upsertAutomatic = `INSERT INTO update_settings (id, automatic_checks) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET automatic_checks = excluded.automatic_checks`
)

// Database gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database update.Database = sqlitedb.New(path, update.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// AutomaticChecks is whether Pegasus looks for a new version by itself, as the
// user chose. It does unless they turned it off.
//
//	automatic := update.NewAutomaticChecks(ctx, database)
//	err := automatic.SetEnabled(ctx, false)
type AutomaticChecks struct {
	database  Database
	isEnabled atomic.Bool
}

// NewAutomaticChecks reads what was saved last. When that cannot be read it is
// off: the user may have said no.
//
//	automatic := update.NewAutomaticChecks(ctx, database)
func NewAutomaticChecks(ctx context.Context, database Database) *AutomaticChecks {
	automatic := &AutomaticChecks{database: database}
	isEnabled, err := automatic.read(ctx)
	if err != nil {
		slog.Error("update_setting_unreadable", "error", err.Error())
	}
	automatic.isEnabled.Store(isEnabled)
	return automatic
}

func (a *AutomaticChecks) read(ctx context.Context) (isEnabled bool, err error) {
	handle, err := a.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	err = handle.QueryRowContext(ctx, selectAutomatic).Scan(&isEnabled)
	if errors.Is(err, sql.ErrNoRows) {
		return true, nil
	}
	return isEnabled, err
}

// Enabled tells whether Pegasus looks by itself.
//
//	shown := automatic.Enabled()
func (a *AutomaticChecks) Enabled() bool { return a.isEnabled.Load() }

// SetEnabled saves the choice. When it cannot be saved nothing changes.
//
//	err := automatic.SetEnabled(ctx, false)
func (a *AutomaticChecks) SetEnabled(ctx context.Context, isEnabled bool) error {
	handle, err := a.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the automatic update checks: %w", err)
	}
	if _, err := handle.ExecContext(ctx, upsertAutomatic, isEnabled); err != nil {
		return fmt.Errorf("save the automatic update checks: %w", err)
	}
	a.isEnabled.Store(isEnabled)
	return nil
}
