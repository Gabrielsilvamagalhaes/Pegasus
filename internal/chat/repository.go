package chat

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrations embed.FS

// Migrations returns the tables of the chats, for sqlitedb.New.
//
//	database := sqlitedb.New(path, host.Migrations(), chat.Migrations())
func Migrations() fs.FS { return migrations }

// maxListed bounds the list of earlier chats. Older ones stay in the database.
const maxListed = 200

const (
	upsertChat = `INSERT INTO chats (id, title, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET title = excluded.title, updated_at = excluded.updated_at`
	upsertItem = `INSERT INTO chat_items (chat_id, position, kind, state, body, tool, session_id, exit_code, attachments,
		connection_id, database_name, row_count, engine_model, engine_effort)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (chat_id, position) DO UPDATE SET kind = excluded.kind, state = excluded.state,
		body = excluded.body, tool = excluded.tool, session_id = excluded.session_id, exit_code = excluded.exit_code,
		attachments = excluded.attachments, connection_id = excluded.connection_id,
		database_name = excluded.database_name, row_count = excluded.row_count,
		engine_model = excluded.engine_model, engine_effort = excluded.engine_effort`
	selectChats = `SELECT c.id, c.title, c.updated_at,
		MAX(1, (SELECT COUNT(*) FROM chat_team_members m WHERE m.team_id = l.team_id))
		FROM chats c LEFT JOIN chat_last_teams l ON l.chat_id = c.id ORDER BY c.updated_at DESC, c.id LIMIT ?`
	selectChat  = `SELECT id, title, updated_at FROM chats WHERE id = ?`
	selectItems = `SELECT position, kind, state, body, tool, session_id, exit_code, attachments,
		connection_id, database_name, row_count, engine_model, engine_effort FROM chat_items
		WHERE chat_id = ? ORDER BY position`
	deleteChat = `DELETE FROM chats WHERE id = ?`
)

// Database gives access to the migrated database. *sqlitedb.Database implements it.
//
//	var database chat.Database = sqlitedb.New(path, chat.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Repository keeps the chats in SQLite. Its errors never quote what was said.
//
//	chats := chat.NewRepository(database)
type Repository struct{ database Database }

// NewRepository returns the repository over database.
//
//	chats := chat.NewRepository(sqlitedb.New(path, chat.Migrations()))
func NewRepository(database Database) *Repository { return &Repository{database: database} }

// Save writes the chat and the items that are new or changed.
//
//	err := chats.Save(ctx, summary, items)
func (r *Repository) Save(ctx context.Context, summary Summary, items []Item) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	writing, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("save chat %q: %w", summary.ID, err)
	}
	defer func() { _ = writing.Rollback() }()
	if err := write(ctx, writing, summary, items); err != nil {
		return fmt.Errorf("save chat %q: %w", summary.ID, err)
	}
	if err := writing.Commit(); err != nil {
		return fmt.Errorf("save chat %q: %w", summary.ID, err)
	}
	return nil
}

func write(ctx context.Context, writing *sql.Tx, summary Summary, items []Item) error {
	if _, err := writing.ExecContext(ctx, upsertChat, summary.ID, summary.Title, summary.UpdatedAt); err != nil {
		return err
	}
	for _, item := range items {
		if _, err := writing.ExecContext(ctx, upsertItem, summary.ID, item.Position, item.Kind, item.State,
			item.Text, item.Tool, item.SessionID, item.ExitCode, item.Attachments,
			item.ConnectionID, item.Database, item.RowCount, item.Engine.Model, item.Engine.Effort); err != nil {
			return err
		}
	}
	return nil
}

// List returns the chats, the latest first.
//
//	earlier, err := chats.List(ctx)
func (r *Repository) List(ctx context.Context) ([]Summary, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectChats, maxListed)
	if err != nil {
		return nil, fmt.Errorf("list the chats: %w", err)
	}
	defer func() { _ = rows.Close() }()
	summaries := []Summary{}
	for rows.Next() {
		var summary Summary
		if err := rows.Scan(&summary.ID, &summary.Title, &summary.UpdatedAt, &summary.Agents); err != nil {
			return nil, fmt.Errorf("list the chats: %w", err)
		}
		summaries = append(summaries, summary)
	}
	return summaries, rows.Err()
}

// Load returns a chat with its items, or ErrUnknownChat.
//
//	summary, items, err := chats.Load(ctx, id)
func (r *Repository) Load(ctx context.Context, id ID) (Summary, []Item, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Summary{}, nil, err
	}
	var summary Summary
	err = handle.QueryRowContext(ctx, selectChat, id).Scan(&summary.ID, &summary.Title, &summary.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Summary{}, nil, fmt.Errorf("chat %q: %w", id, ErrUnknownChat)
	}
	if err != nil {
		return Summary{}, nil, fmt.Errorf("read chat %q: %w", id, err)
	}
	items, err := loadItems(ctx, handle, id)
	if err != nil {
		return Summary{}, nil, fmt.Errorf("read chat %q: %w", id, err)
	}
	return summary, items, nil
}

func loadItems(ctx context.Context, handle *sql.DB, id ID) ([]Item, error) {
	rows, err := handle.QueryContext(ctx, selectItems, id)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	items := []Item{}
	for rows.Next() {
		var item Item
		if err := rows.Scan(&item.Position, &item.Kind, &item.State, &item.Text, &item.Tool,
			&item.SessionID, &item.ExitCode, &item.Attachments,
			&item.ConnectionID, &item.Database, &item.RowCount, &item.Engine.Model, &item.Engine.Effort); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

// Delete forgets a chat with all its items. One that is not there is no error.
//
//	err := chats.Delete(ctx, id)
func (r *Repository) Delete(ctx context.Context, id ID) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, deleteChat, id); err != nil {
		return fmt.Errorf("delete chat %q: %w", id, err)
	}
	return nil
}
