package agentchange

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	insertChange = `INSERT INTO agent_changes
		(changed_at, tool, approval, host_id, host_name, address, port, login_user, path, missing,
		 lines_known, lines_added, lines_removed,
		 before_exists, before_size, before_version, before_mode, before_sealed,
		 after_size, after_version, after_mode, after_sealed, batch, batch_folder)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	selectChanges = `SELECT id, changed_at, undone_at, tool, approval, host_id, host_name, address, port, login_user,
		path, missing, lines_known, lines_added, lines_removed,
		before_exists, before_size, before_version, before_mode, before_sealed IS NOT NULL,
		after_size, after_version, after_mode, after_sealed IS NOT NULL,
		batch, batch_folder
		FROM agent_changes`
	ofBatch        = ` WHERE batch = ?`
	newestFirst    = ` ORDER BY id DESC`
	selectContents = `SELECT before_sealed, after_sealed FROM agent_changes WHERE id = ?`
	markChange     = `UPDATE agent_changes SET undone_at = ? WHERE id = ?`
	deleteChange   = `DELETE FROM agent_changes WHERE id = ?`
	deleteChanges  = `DELETE FROM agent_changes`
	deleteExpired  = `DELETE FROM agent_changes WHERE changed_at <= ?`
	// deleteOverLimit keeps the newest changes whose contents fit together.
	deleteOverLimit = `DELETE FROM agent_changes WHERE id IN (SELECT id FROM (
		SELECT id, SUM(COALESCE(LENGTH(before_sealed), 0) + COALESCE(LENGTH(after_sealed), 0))
			OVER (ORDER BY id DESC) AS total FROM agent_changes) WHERE total > ?)`
)

// Database gives access to the migrated database. *sqlitedb.Database implements it.
//
//	var database agentchange.Database = sqlitedb.New(path, agentchange.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// repository keeps the changes in SQLite, their contents only as the seal made them.
type repository struct{ database Database }

// sealedContents are the encrypted contents of a change, nil where one is not kept.
type sealedContents struct{ before, after []byte }

func (r repository) insert(ctx context.Context, change Change, sealed sealedContents) (ID, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return 0, err
	}
	login, before, after := change.Login, change.Before, change.After
	written, err := handle.ExecContext(ctx, insertChange,
		change.At.UnixMilli(), change.Tool, change.Approval, login.HostID, change.HostName, login.Address, login.Port,
		login.User, change.Path, change.Missing, change.HasLines, change.LinesAdded, change.LinesRemoved,
		before.Exists, before.Size, before.Mark, before.Mode, sealed.before,
		after.Size, after.Mark, after.Mode, sealed.after, change.Batch.ID, change.Batch.Folder)
	if err != nil {
		return 0, fmt.Errorf("keep a change of an agent: %w", err)
	}
	id, err := written.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read the ID of a kept change: %w", err)
	}
	return ID(id), nil
}

func (r repository) list(ctx context.Context) ([]Change, error) { return r.query(ctx, newestFirst) }

func (r repository) listBatch(ctx context.Context, batch BatchID) ([]Change, error) {
	if batch == "" {
		return nil, nil
	}
	return r.query(ctx, ofBatch+newestFirst, batch)
}

func (r repository) query(ctx context.Context, chosen string, values ...any) ([]Change, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectChanges+chosen, values...)
	if err != nil {
		return nil, fmt.Errorf("list the changes of agents: %w", err)
	}
	defer func() { _ = rows.Close() }()
	changes := []Change{}
	for rows.Next() {
		change, err := scanChange(rows)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, rows.Err()
}

// scanner is a row or the current one of several.
type scanner interface{ Scan(into ...any) error }

func scanChange(row scanner) (Change, error) {
	var (
		change Change
		at     int64
		undone sql.NullInt64
	)
	login, before, after := &change.Login, &change.Before, &change.After
	err := row.Scan(&change.ID, &at, &undone, &change.Tool, &change.Approval, &login.HostID, &change.HostName,
		&login.Address, &login.Port, &login.User, &change.Path, &change.Missing,
		&change.HasLines, &change.LinesAdded, &change.LinesRemoved,
		&before.Exists, &before.Size, &before.Mark, &before.Mode, &change.keepsBefore,
		&after.Size, &after.Mark, &after.Mode, &change.keepsAfter,
		&change.Batch.ID, &change.Batch.Folder)
	if err != nil {
		return Change{}, fmt.Errorf("read a change of an agent: %w", err)
	}
	change.At, after.Exists = time.UnixMilli(at), true
	if undone.Valid {
		change.UndoneAt = time.UnixMilli(undone.Int64)
	}
	return change, nil
}

func (r repository) find(ctx context.Context, id ID) (Change, sealedContents, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Change{}, sealedContents{}, err
	}
	var sealed sealedContents
	change, err := scanChange(handle.QueryRowContext(ctx, selectChanges+` WHERE id = ?`, id))
	if err == nil {
		err = handle.QueryRowContext(ctx, selectContents, id).Scan(&sealed.before, &sealed.after)
	}
	if errors.Is(err, sql.ErrNoRows) {
		return Change{}, sealedContents{}, failed("expired", fmt.Errorf("%w: %d", ErrUnknownChange, id))
	}
	return change, sealed, err
}

// mark notes that the change is undone since at, or not when it is the zero time.
func (r repository) mark(ctx context.Context, id ID, at time.Time) error {
	undone := sql.NullInt64{Int64: at.UnixMilli(), Valid: !at.IsZero()}
	return r.change(ctx, "note that a change was undone", markChange, undone, id)
}

func (r repository) change(ctx context.Context, attempted, statement string, values ...any) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, statement, values...); err != nil {
		return fmt.Errorf("%s: %w", attempted, err)
	}
	return nil
}

// makeRoom deletes what expired and what does not fit anymore.
func (r repository) makeRoom(ctx context.Context, expiredBy time.Time, limit int64) error {
	return errors.Join(
		r.change(ctx, "delete the expired changes", deleteExpired, expiredBy.UnixMilli()),
		r.change(ctx, "delete the changes over the limit", deleteOverLimit, limit),
	)
}
