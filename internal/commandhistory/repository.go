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
	// The ones that the user added stay, however many ran since.
	deleteOldest = `DELETE FROM used_commands WHERE host_id = ?1 AND added_order IS NULL AND command NOT IN
		(SELECT command FROM used_commands WHERE host_id = ?1 AND added_order IS NULL ORDER BY used_order DESC LIMIT ?2)`
	selectCommands = `SELECT command, added_order IS NOT NULL FROM used_commands WHERE host_id = ?
		ORDER BY added_order DESC, used_order DESC`
	deleteRan = `DELETE FROM used_commands WHERE host_id = ? AND added_order IS NULL`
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

// Suggestions are the commands of one host, those that the user added apart from those
// that only ran. Both have the latest first.
//
//	for _, command := range suggestions.Added { fmt.Println(command) }
type Suggestions struct {
	Added []string `json:"added"`
	Ran   []string `json:"ran"`
}

// List returns the commands of the host.
//
//	suggestions, err := history.List(ctx, id)
func (r *Repository) List(ctx context.Context, id host.ID) (Suggestions, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Suggestions{}, err
	}
	suggestions, err := readSuggestions(ctx, handle, id)
	if err != nil {
		return Suggestions{}, fmt.Errorf("list the commands of host %q: %w", id, err)
	}
	return suggestions, nil
}

func readSuggestions(ctx context.Context, handle *sql.DB, id host.ID) (Suggestions, error) {
	suggestions := Suggestions{Added: []string{}, Ran: []string{}}
	rows, err := handle.QueryContext(ctx, selectCommands, id)
	if err != nil {
		return suggestions, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var command string
		var isAdded bool
		if err := rows.Scan(&command, &isAdded); err != nil {
			return suggestions, err
		}
		if isAdded {
			suggestions.Added = append(suggestions.Added, command)
		} else {
			suggestions.Ran = append(suggestions.Ran, command)
		}
	}
	return suggestions, rows.Err()
}

// Forget removes every command of the host that the user did not add.
//
//	err := history.Forget(ctx, id)
func (r *Repository) Forget(ctx context.Context, id host.ID) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, deleteRan, id); err != nil {
		return fmt.Errorf("forget the commands of host %q: %w", id, err)
	}
	return nil
}
