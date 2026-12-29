package commandhistory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Why a command is not added. None of them quotes it, as it may hold a secret.
//
//	if errors.Is(err, commandhistory.ErrMayHoldSecret) { return codeSecret }
var (
	ErrMayHoldSecret  = errors.New("the command looks like it holds a password, a token or a key")
	ErrAlreadyAdded   = errors.New("the command was added before")
	ErrNotSuggestable = fmt.Errorf("invalid command: expected one line of 1 to %d bytes", maxCommandBytes)
)

const (
	nextAddedOrder  = `SELECT coalesce(max(added_order), 0) + 1 FROM used_commands WHERE host_id = ?`
	selectAdded     = `SELECT coalesce(max(added_order), 0) FROM used_commands WHERE host_id = ? AND command = ?`
	deleteCommand   = `DELETE FROM used_commands WHERE host_id = ? AND command = ?`
	upsertAddedLine = `INSERT INTO used_commands (host_id, command, used_order, added_order) VALUES (?, ?, 0, ?)
		ON CONFLICT (host_id, command) DO UPDATE SET added_order = excluded.added_order`
)

// Add keeps command among those that the user added, which are suggested first. One
// that ran before moves there.
//
//	err := history.Add(ctx, id, "docker compose logs -f")
func (r *Repository) Add(ctx context.Context, id host.ID, command string) error {
	return r.Replace(ctx, id, "", command)
}

// Replace puts command in the place of old, which may be one that only ran. The result
// is one that the user added.
//
//	err := history.Replace(ctx, id, "df -h", "df -h /srv")
func (r *Repository) Replace(ctx context.Context, id host.ID, old, command string) error {
	command = strings.TrimSpace(command)
	if err := checkAdded(command); err != nil {
		return err
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change the commands of host %q: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := replaceIn(ctx, tx, id, old, command); err != nil {
		return fmt.Errorf("change the commands of host %q: %w", id, err)
	}
	return tx.Commit()
}

// Remove takes one command away from the suggestions of the host.
//
//	err := history.Remove(ctx, id, "df -h")
func (r *Repository) Remove(ctx context.Context, id host.ID, command string) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, deleteCommand, id, command); err != nil {
		return fmt.Errorf("remove a command of host %q: %w", id, err)
	}
	return nil
}

func checkAdded(command string) error {
	if !isWorthKeeping(command) {
		return ErrNotSuggestable
	}
	if MayHoldSecret(command) {
		return ErrMayHoldSecret
	}
	return nil
}

func replaceIn(ctx context.Context, tx *sql.Tx, id host.ID, old, command string) error {
	oldOrder, err := addedOrder(ctx, tx, id, old)
	if err != nil {
		return err
	}
	if command != old {
		order, err := addedOrder(ctx, tx, id, command)
		if err != nil {
			return err
		}
		if order > 0 {
			return ErrAlreadyAdded
		}
		if _, err := tx.ExecContext(ctx, deleteCommand, id, old); err != nil {
			return err
		}
	}
	return keepAdded(ctx, tx, id, command, oldOrder)
}

// addedOrder is 0 for a command that the user did not add.
func addedOrder(ctx context.Context, tx *sql.Tx, id host.ID, command string) (int64, error) {
	var order int64
	err := tx.QueryRowContext(ctx, selectAdded, id, command).Scan(&order)
	return order, err
}

// keepAdded gives the command the place of the one before it, or the first one for 0.
func keepAdded(ctx context.Context, tx *sql.Tx, id host.ID, command string, order int64) error {
	if order == 0 {
		if err := tx.QueryRowContext(ctx, nextAddedOrder, id).Scan(&order); err != nil {
			return err
		}
	}
	_, err := tx.ExecContext(ctx, upsertAddedLine, id, command, order)
	return err
}
