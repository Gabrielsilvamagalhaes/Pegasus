package mcp

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns.
//
//	database := sqlitedb.New(path, mcp.Migrations())
func Migrations() fs.FS { return migrationFiles }

const (
	selectBlocked = `SELECT blocked FROM agent_block WHERE id = 1`
	upsertBlocked = `INSERT INTO agent_block (id, blocked) VALUES (1, ?)
		ON CONFLICT (id) DO UPDATE SET blocked = excluded.blocked`
)

// BlockDatabase gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database mcp.BlockDatabase = sqlitedb.New(path, mcp.Migrations())
type BlockDatabase interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// AgentBlockStore keeps in SQLite whether the user blocked the agent, so that a
// restart does not let it in again.
//
//	store := mcp.NewAgentBlockStore(database)
type AgentBlockStore struct {
	database BlockDatabase
}

// NewAgentBlockStore returns the store over database.
//
//	store := mcp.NewAgentBlockStore(sqlitedb.New(path, mcp.Migrations()))
func NewAgentBlockStore(database BlockDatabase) *AgentBlockStore {
	return &AgentBlockStore{database: database}
}

// ReadBlocked returns what was saved last, and false when nothing ever was.
//
//	blocked, err := store.ReadBlocked(ctx)
func (s *AgentBlockStore) ReadBlocked(ctx context.Context) (bool, error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return false, fmt.Errorf("read the agent block: %w", err)
	}
	var blocked bool
	err = handle.QueryRowContext(ctx, selectBlocked).Scan(&blocked)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read the agent block: %w", err)
	}
	return blocked, nil
}

// SaveBlocked records whether the agent is blocked.
//
//	err := store.SaveBlocked(ctx, true)
func (s *AgentBlockStore) SaveBlocked(ctx context.Context, blocked bool) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return fmt.Errorf("save the agent block %t: %w", blocked, err)
	}
	if _, err := handle.ExecContext(ctx, upsertBlocked, blocked); err != nil {
		return fmt.Errorf("save the agent block %t: %w", blocked, err)
	}
	return nil
}
