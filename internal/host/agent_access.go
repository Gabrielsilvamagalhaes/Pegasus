package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	selectAgentAllowed = `SELECT agent_allowed FROM hosts WHERE id = ?`
	updateAgentAllowed = `UPDATE hosts SET agent_allowed = ? WHERE id = ?`
	selectAgentHosts   = `SELECT h.id, h.name, h.address, h.port, h.user, t.tag
		FROM hosts h LEFT JOIN host_tags t ON t.host_id = h.id
		WHERE h.agent_allowed = 1
		ORDER BY h.name COLLATE NOCASE, h.id, t.position`
)

// AgentAllowed reports whether the user lets the agent use the host. It fails
// with ErrNotFound when the host is gone.
//
//	allowed, err := hosts.AgentAllowed(ctx, saved.ID)
func (r *Repository) AgentAllowed(ctx context.Context, id ID) (bool, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return false, err
	}
	var allowed bool
	err = handle.QueryRowContext(ctx, selectAgentAllowed, id).Scan(&allowed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, notFound(id)
	}
	if err != nil {
		return false, fmt.Errorf("read the agent access of host %q: %w", id, err)
	}
	return allowed, nil
}

// SetAgentAllowed turns the "allow agent" switch of a host on or off. It fails
// with ErrNotFound when the host is gone.
//
//	err := hosts.SetAgentAllowed(ctx, saved.ID, true)
func (r *Repository) SetAgentAllowed(ctx context.Context, id ID, allowed bool) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, updateAgentAllowed, allowed, id)
	if err != nil {
		return fmt.Errorf("save the agent access of host %q: %w", id, err)
	}
	return requireChange(result, id)
}

// ListAgentAllowed returns the hosts whose switch is on, ordered by name.
//
//	usable, err := hosts.ListAgentAllowed(ctx)
func (r *Repository) ListAgentAllowed(ctx context.Context) ([]Host, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	listed, err := readAgentHosts(ctx, handle)
	if err != nil {
		return nil, fmt.Errorf("list the hosts the agent may use: %w", err)
	}
	return listed, nil
}

// readAgentHosts filters in the statement that reads the hosts, so a switch
// turned off meanwhile cannot leave its host in the list.
func readAgentHosts(ctx context.Context, handle *sql.DB) (listed []Host, err error) {
	rows, err := handle.QueryContext(ctx, selectAgentHosts)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []Host{}
	for rows.Next() {
		if listed, err = scanRow(rows, listed); err != nil {
			return nil, err
		}
	}
	return listed, rows.Err()
}
