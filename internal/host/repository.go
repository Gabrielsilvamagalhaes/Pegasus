package host

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
)

const (
	selectHosts = `SELECT h.id, h.name, h.address, h.port, h.user, t.tag
		FROM hosts h LEFT JOIN host_tags t ON t.host_id = h.id
		ORDER BY h.name COLLATE NOCASE, h.id, t.position`
	insertHost = `INSERT INTO hosts (name, address, port, user, id) VALUES (?, ?, ?, ?, ?)`
	updateHost = `UPDATE hosts SET name = ?, address = ?, port = ?, user = ? WHERE id = ?`
	deleteHost = `DELETE FROM hosts WHERE id = ?`
	deleteTags = `DELETE FROM host_tags WHERE host_id = ?`
	insertTag  = `INSERT INTO host_tags (host_id, position, tag) VALUES (?, ?, ?)`
)

// Database gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database host.Database = sqlitedb.New(path, host.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Repository stores hosts in SQLite.
//
//	hosts := host.NewRepository(database)
type Repository struct {
	database Database
}

// NewRepository returns the repository over database.
//
//	hosts := host.NewRepository(sqlitedb.New(path, host.Migrations()))
func NewRepository(database Database) *Repository {
	return &Repository{database: database}
}

// List returns every host, ordered by name.
//
//	saved, err := hosts.List(ctx)
func (r *Repository) List(ctx context.Context) ([]Host, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	listed, err := readHosts(ctx, handle)
	if err != nil {
		return nil, fmt.Errorf("list hosts: %w", err)
	}
	return listed, nil
}

// Create saves a new host and returns it as stored.
//
//	saved, err := hosts.Create(ctx, details)
func (r *Repository) Create(ctx context.Context, details Details) (Host, error) {
	return r.save(ctx, Host{ID: ID(rand.Text()), Details: details}, insertHost)
}

// Update replaces the details of a saved host and returns it as stored. It
// fails with ErrNotFound when the host is gone.
//
//	saved, err := hosts.Update(ctx, saved.ID, details)
func (r *Repository) Update(ctx context.Context, id ID, details Details) (Host, error) {
	return r.save(ctx, Host{ID: id, Details: details}, updateHost)
}

// Delete removes a host and its tags. It fails with ErrNotFound when the host
// is gone.
//
//	err := hosts.Delete(ctx, saved.ID)
func (r *Repository) Delete(ctx context.Context, id ID) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, deleteHost, id)
	if err != nil {
		return fmt.Errorf("delete host %q: %w", id, err)
	}
	return requireChange(result, id)
}

func (r *Repository) save(ctx context.Context, saved Host, statement string) (Host, error) {
	saved.Details = saved.normalized()
	if err := saved.Validate(); err != nil {
		return Host{}, err
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Host{}, err
	}
	if err := write(ctx, handle, saved, statement); err != nil {
		return Host{}, fmt.Errorf("save host %q: %w", saved.ID, err)
	}
	return saved, nil
}

// write stores the host and its tags in one transaction.
func write(ctx context.Context, handle *sql.DB, saved Host, statement string) error {
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := writeIn(ctx, tx, saved, statement); err != nil {
		return err
	}
	return tx.Commit()
}

func writeIn(ctx context.Context, tx *sql.Tx, saved Host, statement string) error {
	result, err := tx.ExecContext(ctx, statement, saved.Name, saved.Address, saved.Port, saved.User, saved.ID)
	if err != nil {
		return err
	}
	if err := requireChange(result, saved.ID); err != nil {
		return err
	}
	return replaceTags(ctx, tx, saved)
}

func replaceTags(ctx context.Context, tx *sql.Tx, saved Host) error {
	if _, err := tx.ExecContext(ctx, deleteTags, saved.ID); err != nil {
		return err
	}
	for position, tag := range saved.Tags {
		if _, err := tx.ExecContext(ctx, insertTag, saved.ID, position, tag); err != nil {
			return err
		}
	}
	return nil
}

func requireChange(result sql.Result, id ID) error {
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed == 0 {
		return notFound(id)
	}
	return nil
}
