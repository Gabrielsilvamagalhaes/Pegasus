package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const (
	selectPolicy = `SELECT policy_level, policy_allowlist, address, port, user FROM hosts WHERE id = ?`
	// updatePolicy only takes automatic for the user it was checked for, so a
	// host that gets another one at this moment cannot slip through.
	updatePolicy = `UPDATE hosts SET policy_level = ?1, policy_allowlist = ?2
		WHERE id = ?3 AND (?1 <> 'automatic' OR user = ?4)`
)

// entrySeparator cannot be part of a valid entry.
const entrySeparator = "\n"

// ErrLoginChanged means that a host was edited meanwhile: after the session was
// opened, so its policy is about another account or server, or while its policy
// was being saved.
//
//	if errors.Is(err, host.ErrLoginChanged) { askTheUser() }
var ErrLoginChanged = errors.New("the host has another login by now")

// AgentPolicy is the policy of a host as its settings show it.
//
//	shown, err := hosts.AgentPolicy(ctx, saved.ID)
type AgentPolicy struct {
	policy.Policy
	// CanBeAutomatic is what policy.CanBeAutomatic says about the login user.
	CanBeAutomatic bool `json:"canBeAutomatic"`
}

// AgentPolicy returns the policy as it is stored, which may not be valid when
// something else wrote to the file. It fails with ErrNotFound when the host is
// gone.
//
//	shown, err := hosts.AgentPolicy(ctx, saved.ID)
func (r *Repository) AgentPolicy(ctx context.Context, id ID) (AgentPolicy, error) {
	stored, login, err := r.readPolicy(ctx, id)
	if err != nil {
		return AgentPolicy{}, err
	}
	return AgentPolicy{Policy: stored, CanBeAutomatic: policy.CanBeAutomatic(login.User)}, nil
}

// SessionPolicy returns the policy for a session that logged in to login. It
// fails with ErrNotFound when the host is gone and with ErrLoginChanged when it
// has another login by now: a root session must not run under the level its
// host got as another user. No error holds the login.
//
//	chosen, err := hosts.SessionPolicy(ctx, entry.HostID, login)
func (r *Repository) SessionPolicy(ctx context.Context, id ID, login ssh.Target) (policy.Policy, error) {
	stored, current, err := r.readPolicy(ctx, id)
	if err != nil {
		return policy.Policy{}, err
	}
	if current != login {
		return policy.Policy{}, fmt.Errorf("read the policy of host %q: %w", id, ErrLoginChanged)
	}
	return stored, nil
}

// SetAgentPolicy saves the policy, which counts from the next command on. It
// fails with ErrNotFound, or with a *policy.Refusal for one that is not valid
// or not possible for the login user.
//
//	err := hosts.SetAgentPolicy(ctx, saved.ID, policy.Policy{Level: policy.ApproveAll})
func (r *Repository) SetAgentPolicy(ctx context.Context, id ID, chosen policy.Policy) error {
	chosen = chosen.Normalized()
	_, login, err := r.readPolicy(ctx, id)
	if err != nil {
		return err
	}
	if err := chosen.ValidateFor(login.User); err != nil {
		return err
	}
	return r.writePolicy(ctx, id, chosen, login.User)
}

// writePolicy fails with ErrLoginChanged when checkedUser is not the login user
// anymore and the level depends on it.
func (r *Repository) writePolicy(ctx context.Context, id ID, chosen policy.Policy, checkedUser string) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, updatePolicy, chosen.Level, storedAllowlist(chosen.Allowlist), id, checkedUser)
	if err != nil {
		return fmt.Errorf("save the policy of host %q: %w", id, err)
	}
	if err := requireChange(result, id); !errors.Is(err, ErrNotFound) {
		return err
	}
	if _, _, err := r.readPolicy(ctx, id); err != nil {
		return err
	}
	return fmt.Errorf("save the policy of host %q: %w", id, ErrLoginChanged)
}

func (r *Repository) readPolicy(ctx context.Context, id ID) (stored policy.Policy, login ssh.Target, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return stored, login, err
	}
	return scanPolicy(handle.QueryRowContext(ctx, selectPolicy, id), id)
}

func scanPolicy(row *sql.Row, id ID) (stored policy.Policy, login ssh.Target, err error) {
	var lines sql.Null[string]
	err = row.Scan(&stored.Level, &lines, &login.Endpoint.Address, &login.Endpoint.Port, &login.User)
	if errors.Is(err, sql.ErrNoRows) {
		return stored, login, notFound(id)
	}
	if err != nil {
		return stored, login, fmt.Errorf("read the policy of host %q: %w", id, err)
	}
	stored.Allowlist = readAllowlist(lines)
	return stored, login, nil
}

// storedAllowlist is NULL for the list that ships with the application.
func storedAllowlist(entries []policy.Entry) sql.Null[string] {
	if slices.Equal(entries, policy.DefaultAllowlist()) {
		return sql.Null[string]{}
	}
	lines := make([]string, len(entries))
	for index, entry := range entries {
		lines[index] = string(entry)
	}
	return sql.Null[string]{V: strings.Join(lines, entrySeparator), Valid: true}
}

func readAllowlist(lines sql.Null[string]) []policy.Entry {
	if !lines.Valid {
		return policy.DefaultAllowlist()
	}
	entries := []policy.Entry{}
	if lines.V == "" {
		return entries
	}
	for line := range strings.SplitSeq(lines.V, entrySeparator) {
		entries = append(entries, policy.Entry(line))
	}
	return entries
}
