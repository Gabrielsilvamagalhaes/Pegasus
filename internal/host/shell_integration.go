package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	selectShellIntegration = `SELECT shell_integration FROM hosts WHERE id = ?`
	updateShellIntegration = `UPDATE hosts SET shell_integration = ? WHERE id = ?`
)

// ShellIntegration reports whether sessions on the host get shell integration.
// It fails with ErrNotFound when the host is gone.
//
//	isOn, err := hosts.ShellIntegration(ctx, saved.ID)
func (r *Repository) ShellIntegration(ctx context.Context, id ID) (bool, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	var isOn bool
	err = handle.QueryRowContext(ctx, selectShellIntegration, id).Scan(&isOn)
	if errors.Is(err, sql.ErrNoRows) {
		return false, notFound(id)
	}
	if err != nil {
		return false, fmt.Errorf("read the shell integration of host %q: %w", id, err)
	}
	return isOn, nil
}

// SetShellIntegration turns the shell integration of a host on or off, for the
// sessions opened from then on. It fails with ErrNotFound when the host is gone.
//
//	err := hosts.SetShellIntegration(ctx, saved.ID, false)
func (r *Repository) SetShellIntegration(ctx context.Context, id ID, isOn bool) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, updateShellIntegration, isOn, id)
	if err != nil {
		return fmt.Errorf("save the shell integration of host %q: %w", id, err)
	}
	return requireChange(result, id)
}
