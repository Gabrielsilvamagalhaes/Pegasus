package serveralert

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"sync"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns.
//
//	database := sqlitedb.New(path, serveralert.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	selectLimits = `SELECT server, cpu_on, cpu_percent, memory_on, memory_percent, storage_on, storage_percent
		FROM server_alert_limits`
	upsertLimits = `INSERT OR REPLACE INTO server_alert_limits
		(server, cpu_on, cpu_percent, memory_on, memory_percent, storage_on, storage_percent)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	deleteLimits = `DELETE FROM server_alert_limits WHERE server = ?`

	everyServer = ""
)

// Database gives access to the migrated database. *sqlitedb.Database implements it.
//
//	var database serveralert.Database = sqlitedb.New(path, serveralert.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// LimitBook holds the limits of every server and those that only one server has. It is
// safe for concurrent use.
//
//	book := serveralert.NewLimitBook(ctx, database)
//	err := book.SetShared(ctx, limits)
type LimitBook struct {
	database Database

	mutex sync.Mutex
	// saved is by Server.String, and by everyServer for what the others follow.
	saved map[string]Limits
}

// NewLimitBook reads what was saved. When that cannot be read the defaults count: an
// alert too many costs less than a full disk nobody hears of.
//
//	book := serveralert.NewLimitBook(ctx, database)
func NewLimitBook(ctx context.Context, database Database) *LimitBook {
	saved, err := readLimits(ctx, database)
	if err != nil {
		slog.Error("server_alert_limits_unreadable", "error", err.Error())
		saved = map[string]Limits{}
	}
	return &LimitBook{database: database, saved: saved}
}

func readLimits(ctx context.Context, database Database) (map[string]Limits, error) {
	handle, err := database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectLimits)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	saved := map[string]Limits{}
	for rows.Next() {
		var server string
		var limits Limits
		if err := rows.Scan(&server, &limits.CPU.IsOn, &limits.CPU.Percent, &limits.Memory.IsOn,
			&limits.Memory.Percent, &limits.Storage.IsOn, &limits.Storage.Percent); err != nil {
			return nil, err
		}
		saved[server] = limits
	}
	return saved, rows.Err()
}

// LimitsOf returns what counts for a server.
//
//	limits := book.LimitsOf(server)
func (b *LimitBook) LimitsOf(server Server) ServerLimits {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if own, isOwn := b.saved[server.String()]; isOwn {
		return ServerLimits{Limits: own, IsOwn: true}
	}
	if shared, isSaved := b.saved[everyServer]; isSaved {
		return ServerLimits{Limits: shared}
	}
	return ServerLimits{Limits: DefaultLimits()}
}

// SetShared saves the limits of every server without its own. When they cannot be saved
// nothing changes.
//
//	err := book.SetShared(ctx, limits)
func (b *LimitBook) SetShared(ctx context.Context, limits Limits) error {
	return b.save(ctx, everyServer, limits)
}

// SetOwn saves limits that count for one server only.
//
//	err := book.SetOwn(ctx, server, limits)
func (b *LimitBook) SetOwn(ctx context.Context, server Server, limits Limits) error {
	return b.save(ctx, server.String(), limits)
}

// DropOwn has a server follow the limits of every server again.
//
//	err := book.DropOwn(ctx, server)
func (b *LimitBook) DropOwn(ctx context.Context, server Server) error {
	return b.change(ctx, func(saved map[string]Limits) { delete(saved, server.String()) }, deleteLimits, server.String())
}

func (b *LimitBook) save(ctx context.Context, key string, limits Limits) error {
	if err := limits.check(); err != nil {
		return err
	}
	return b.change(ctx, func(saved map[string]Limits) { saved[key] = limits }, upsertLimits, key,
		limits.CPU.IsOn, limits.CPU.Percent, limits.Memory.IsOn, limits.Memory.Percent,
		limits.Storage.IsOn, limits.Storage.Percent)
}

// change keeps the book as it was when the statement fails.
func (b *LimitBook) change(ctx context.Context, apply func(map[string]Limits), statement string, values ...any) error {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	handle, err := b.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the limits of alerts: %w", err)
	}
	if _, err := handle.ExecContext(ctx, statement, values...); err != nil {
		return fmt.Errorf("save the limits of alerts: %w", err)
	}
	changed := maps.Clone(b.saved)
	apply(changed)
	b.saved = changed
	return nil
}
