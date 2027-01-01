package host

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	selectLastConnections = `SELECT host_id, connected_at FROM host_last_connections`
	// It inserts only for a host that still leads to that server, and says so by the changed
	// rows. Sessions that open together may be noted in the other order.
	noteConnection = `INSERT INTO host_last_connections (host_id, connected_at)
		SELECT id, ? FROM hosts WHERE id = ? AND address = ? AND port = ?
		ON CONFLICT (host_id) DO UPDATE SET connected_at = max(connected_at, excluded.connected_at)`
)

// LastConnection says when the user last connected to a host.
//
//	last := host.LastConnection{HostID: saved.ID, At: time.Now().UnixMilli()}
type LastConnection struct {
	HostID ID `json:"hostId"`
	// At is in milliseconds since 1970.
	At int64 `json:"at"`
}

// LastConnections returns one for every host the user connected to.
//
//	listed, err := hosts.LastConnections(ctx)
func (r *Repository) LastConnections(ctx context.Context) (listed []LastConnection, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectLastConnections)
	if err != nil {
		return nil, fmt.Errorf("list the last connections: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []LastConnection{}
	for rows.Next() {
		var last LastConnection
		if err := rows.Scan(&last.HostID, &last.At); err != nil {
			return nil, fmt.Errorf("read a last connection: %w", err)
		}
		listed = append(listed, last)
	}
	return listed, rows.Err()
}

// NoteConnection keeps that the user connected to the server at address and port. It fails
// with ErrNotFound when the host is gone or leads to another server by now.
//
//	err := hosts.NoteConnection(ctx, saved.ID, saved.Address, saved.Port, time.Now())
func (r *Repository) NoteConnection(ctx context.Context, id ID, address string, port int, at time.Time) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, noteConnection, at.UnixMilli(), id, address, port)
	if err != nil {
		return fmt.Errorf("note the connection to host %q: %w", id, err)
	}
	return requireChange(result, id)
}
