package host

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const updateAllowlist = `UPDATE hosts SET policy_allowlist = ? WHERE id = ?`

// AllowLine adds exactly this command to the allowlist of the host, for a
// session that logged in to login, and reports whether the list changed. It
// fails with ErrNotFound, with ErrLoginChanged when the host has another login
// by now, and with a *policy.Refusal for a command no entry can stand for.
//
//	isNew, err := hosts.AllowLine(ctx, entry.HostID, login, "docker ps")
func (r *Repository) AllowLine(ctx context.Context, id ID, login ssh.Target, command string) (isNew bool, err error) {
	err = r.changeAllowlist(ctx, id, login, func(stored policy.Policy) ([]policy.Entry, error) {
		extended, err := stored.WithLine(login.User, command)
		isNew = err == nil && len(extended.Allowlist) > len(stored.Allowlist)
		return extended.Allowlist, err
	})
	return isNew && err == nil, err
}

// DisallowLine takes back what AllowLine added.
//
//	err := hosts.DisallowLine(ctx, entry.HostID, login, "docker ps")
func (r *Repository) DisallowLine(ctx context.Context, id ID, login ssh.Target, command string) error {
	return r.changeAllowlist(ctx, id, login, func(stored policy.Policy) ([]policy.Entry, error) {
		isLine := func(entry policy.Entry) bool { return entry == policy.Entry(command) }
		return slices.DeleteFunc(stored.Allowlist, isLine), nil
	})
}

// changeAllowlist reads and writes in one transaction, which starts by taking
// the lock of the writer, so it loses no change that somebody makes meanwhile.
func (r *Repository) changeAllowlist(
	ctx context.Context, id ID, login ssh.Target, change func(policy.Policy) ([]policy.Entry, error),
) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("change the allowlist of host %q: %w", id, err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := rewriteAllowlist(ctx, tx, id, login, change); err != nil {
		return fmt.Errorf("change the allowlist of host %q: %w", id, err)
	}
	return tx.Commit()
}

func rewriteAllowlist(
	ctx context.Context, tx *sql.Tx, id ID, login ssh.Target, change func(policy.Policy) ([]policy.Entry, error),
) error {
	stored, current, err := scanPolicy(tx.QueryRowContext(ctx, selectPolicy, id), id)
	if err != nil {
		return err
	}
	if current != login {
		return ErrLoginChanged
	}
	entries, err := change(stored)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, updateAllowlist, storedAllowlist(entries), id)
	return err
}
