package commandhistory

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the table of the commands, for sqlitedb.New. It refers to the
// one of the hosts.
//
//	database := sqlitedb.New(path, host.Migrations(), commandhistory.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	// MaxCommands is how many commands of one host are remembered.
	MaxCommands = 500
	// maxCommandBytes leaves out what nobody types again.
	maxCommandBytes = 1000
)

const (
	upsertCommand = `INSERT INTO used_commands (host_id, command, used_order)
		VALUES (?1, ?2, (SELECT coalesce(max(used_order), 0) + 1 FROM used_commands WHERE host_id = ?1))
		ON CONFLICT (host_id, command) DO UPDATE SET used_order = excluded.used_order`
	deleteOldest = `DELETE FROM used_commands WHERE host_id = ?1 AND command NOT IN
		(SELECT command FROM used_commands WHERE host_id = ?1 ORDER BY used_order DESC LIMIT ?2)`
	selectCommands = `SELECT command FROM used_commands WHERE host_id = ? ORDER BY used_order DESC`
	deleteCommands = `DELETE FROM used_commands WHERE host_id = ?`
)

// Database gives access to the migrated database. *sqlitedb.Database implements it.
//
//	var database commandhistory.Database = sqlitedb.New(path, commandhistory.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Repository keeps the commands in SQLite. Its errors never quote one.
//
//	history := commandhistory.NewRepository(database)
type Repository struct{ database Database }

// NewRepository returns the repository over database.
//
//	history := commandhistory.NewRepository(database)
func NewRepository(database Database) *Repository { return &Repository{database: database} }

// Remember keeps command as the latest one of the host, unless it may hold a secret
// or is not one to suggest. It reports whether it did.
//
//	isKept, err := history.Remember(ctx, id, "docker compose up -d")
func (r *Repository) Remember(ctx context.Context, id host.ID, command string) (bool, error) {
	if !isWorthKeeping(command) || MayHoldSecret(command) {
		return false, nil
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	if _, err := handle.ExecContext(ctx, upsertCommand, id, command); err != nil {
		return false, fmt.Errorf("remember a command of host %q: %w", id, err)
	}
	if _, err := handle.ExecContext(ctx, deleteOldest, id, MaxCommands); err != nil {
		return false, fmt.Errorf("drop the oldest commands of host %q: %w", id, err)
	}
	return true, nil
}

// isWorthKeeping leaves out a line that starts with a space, which shells take as the
// wish to keep it out of their history too.
func isWorthKeeping(command string) bool {
	return command != "" && len(command) <= maxCommandBytes && command[0] != ' ' &&
		utf8.ValidString(command) && !strings.ContainsFunc(command, unicode.IsControl)
}

// List returns the commands of the host, the latest first.
//
//	commands, err := history.List(ctx, id)
func (r *Repository) List(ctx context.Context, id host.ID) ([]string, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	commands, err := readCommands(ctx, handle, id)
	if err != nil {
		return nil, fmt.Errorf("list the commands of host %q: %w", id, err)
	}
	return commands, nil
}

func readCommands(ctx context.Context, handle *sql.DB, id host.ID) ([]string, error) {
	rows, err := handle.QueryContext(ctx, selectCommands, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	commands := []string{}
	for rows.Next() {
		var command string
		if err := rows.Scan(&command); err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	return commands, rows.Err()
}

// Forget removes every command of the host.
//
//	err := history.Forget(ctx, id)
func (r *Repository) Forget(ctx context.Context, id host.ID) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, deleteCommands, id); err != nil {
		return fmt.Errorf("forget the commands of host %q: %w", id, err)
	}
	return nil
}
