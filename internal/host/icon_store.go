package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	selectIcons = `SELECT h.id, COALESCE(i.kind, 'automatic'), COALESCE(i.name, ''), COALESCE(i.tint, ''),
		COALESCE(i.image, ''), COALESCE(i.system, '')
		FROM hosts h LEFT JOIN host_icons i ON i.host_id = h.id`
	// Both insert only for a host that is still there, and say so by the changed rows.
	saveIcon = `INSERT INTO host_icons (host_id, kind, name, tint, image)
		SELECT id, ?, ?, ?, ? FROM hosts WHERE id = ?
		ON CONFLICT (host_id) DO UPDATE SET kind = excluded.kind, name = excluded.name,
		tint = excluded.tint, image = excluded.image`
	saveSystem = `INSERT INTO host_icons (host_id, system)
		SELECT id, ? FROM hosts WHERE id = ? AND address = ? AND port = ?
		ON CONFLICT (host_id) DO UPDATE SET system = excluded.system`
	selectSystem = `SELECT system FROM host_icons WHERE host_id = ?`
)

// Icons returns the icon of every host.
//
//	icons, err := hosts.Icons(ctx)
func (r *Repository) Icons(ctx context.Context) (icons []ShownIcon, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectIcons)
	if err != nil {
		return nil, fmt.Errorf("list the host icons: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	icons = []ShownIcon{}
	for rows.Next() {
		var shown ShownIcon
		icon := &shown.Icon
		if err := rows.Scan(&shown.HostID, &icon.Kind, &icon.Name, &icon.Tint, &icon.Image, &shown.System); err != nil {
			return nil, fmt.Errorf("read a host icon: %w", err)
		}
		icons = append(icons, shown)
	}
	return icons, rows.Err()
}

// SetIcon saves what the user chose. It fails with ErrInvalidIcon or ErrNotFound.
//
//	err := hosts.SetIcon(ctx, saved.ID, host.Icon{Kind: host.AutomaticIcon})
func (r *Repository) SetIcon(ctx context.Context, id ID, icon Icon) error {
	icon = icon.normalized()
	if err := icon.Validate(); err != nil {
		return err
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, saveIcon, icon.Kind, icon.Name, icon.Tint, icon.Image, id)
	if err != nil {
		return fmt.Errorf("save the icon of host %q: %w", id, err)
	}
	return requireChange(result, id)
}

// System returns what the server of the host said it runs, empty when it was not asked.
//
//	system, err := hosts.System(ctx, saved.ID)
func (r *Repository) System(ctx context.Context, id ID) (System, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return "", err
	}
	var system System
	err = handle.QueryRowContext(ctx, selectSystem, id).Scan(&system)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("read the system of host %q: %w", id, err)
	}
	return system, nil
}

// SetSystem keeps what the server at address and port said it runs. It fails with
// ErrNotFound when the host is gone or leads to another server by now.
//
//	err := hosts.SetSystem(ctx, saved.ID, saved.Address, saved.Port, "ubuntu")
func (r *Repository) SetSystem(ctx context.Context, id ID, address string, port int, system System) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, saveSystem, system, id, address, port)
	if err != nil {
		return fmt.Errorf("save the system of host %q: %w", id, err)
	}
	return requireChange(result, id)
}
