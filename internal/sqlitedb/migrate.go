package sqlitedb

import (
	"cmp"
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
)

var migrationName = regexp.MustCompile(`^\d{4}_[a-z0-9_]+\.sql$`)

const createLedger = `CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`

type migration struct {
	name   string
	script string
}

// collectMigrations reads the scripts of every source, in order of file name.
func collectMigrations(sources []fs.FS) ([]migration, error) {
	var collected []migration
	for _, source := range sources {
		read, err := readMigrations(source)
		if err != nil {
			return nil, err
		}
		collected = append(collected, read...)
	}
	slices.SortFunc(collected, func(a, b migration) int { return cmp.Compare(a.name, b.name) })
	for i := 1; i < len(collected); i++ {
		if collected[i].name == collected[i-1].name {
			return nil, fmt.Errorf("duplicate migration %q: expected unique file names", collected[i].name)
		}
	}
	return collected, nil
}

func readMigrations(source fs.FS) ([]migration, error) {
	paths, err := fs.Glob(source, "migrations/*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}
	read := make([]migration, 0, len(paths))
	for _, file := range paths {
		name := path.Base(file)
		if !migrationName.MatchString(name) {
			return nil, fmt.Errorf("invalid migration %q: expected <4-digit issue>_<name>.sql", name)
		}
		script, err := fs.ReadFile(source, file)
		if err != nil {
			return nil, fmt.Errorf("read migration %q: %w", name, err)
		}
		read = append(read, migration{name: name, script: string(script)})
	}
	return read, nil
}

// migrate applies what the database has not seen yet. It goes by name, not by
// the highest number: issues merge out of order, so 0005 can arrive after 0006.
func migrate(ctx context.Context, handle *sql.DB, migrations []migration) error {
	if _, err := handle.ExecContext(ctx, createLedger); err != nil {
		return fmt.Errorf("create the migration ledger: %w", err)
	}
	for _, pending := range migrations {
		if err := applyOnce(ctx, handle, pending); err != nil {
			return fmt.Errorf("apply migration %q: %w", pending.name, err)
		}
	}
	return nil
}

// applyOnce runs the script and records it in one transaction.
func applyOnce(ctx context.Context, handle *sql.DB, pending migration) error {
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var applied bool
	seen := `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE name = ?)`
	if err := tx.QueryRowContext(ctx, seen, pending.name).Scan(&applied); err != nil || applied {
		return err
	}
	if _, err := tx.ExecContext(ctx, pending.script); err != nil {
		return err
	}
	record := `INSERT INTO schema_migrations (name) VALUES (?)`
	if _, err := tx.ExecContext(ctx, record, pending.name); err != nil {
		return err
	}
	return tx.Commit()
}
