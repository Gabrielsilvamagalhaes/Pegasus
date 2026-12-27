package host

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const updateAllowlist = `UPDATE hosts SET policy_allowlist = ? WHERE id = ?`

// AllowLine adds exactly this command to the allowlist of the host, for a
// session that logged in to login. A command that is allowed already changes
// nothing. It fails with ErrNotFound, with ErrLoginChanged when the host has
// another login by now, and with a *policy.Refusal for a command no entry can
// stand for. It reads and writes in one transaction, which starts by taking the
// lock of the writer, so it loses no change that somebody makes meanwhile.
//
//	err := hosts.AllowLine(ctx, entry.HostID, login, "docker ps")
func (r *Repository) AllowLine(ctx context.Context, id ID, login ssh.Target, command string) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("add to the allowlist of host %q: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := addLine(ctx, tx, id, login, command); err != nil {
		return fmt.Errorf("add to the allowlist of host %q: %w", id, err)
	}
	return tx.Commit()
}

func addLine(ctx context.Context, tx *sql.Tx, id ID, login ssh.Target, command string) error {
	stored, current, err := scanPolicy(tx.QueryRowContext(ctx, selectPolicy, id), id)
	if err != nil {
		return err
	}
	if current != login {
		return ErrLoginChanged
	}
	extended, err := stored.WithLine(login.User, command)
	if err != nil || len(extended.Allowlist) == len(stored.Allowlist) {
		return err
	}
	_, err = tx.ExecContext(ctx, updateAllowlist, storedAllowlist(extended.Allowlist), id)
	return err
}
