package database

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

const (
	columns = `id, name, engine, reach, host_id, address, port, encryption, certificate, login, database, read_only,
		agent_allowed, agent_reads_freely`
	// selectAll ends in the reference as a yes or no: only Passwords reads it.
	selectAll        = `SELECT ` + columns + `, password_ref IS NOT NULL FROM database_connections`
	selectSorted     = selectAll + ` ORDER BY name COLLATE NOCASE, id`
	selectOne        = selectAll + ` WHERE id = ?`
	insertConnection = `INSERT INTO database_connections (` + columns + `) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	updateConnection = `UPDATE database_connections SET name = ?, engine = ?, reach = ?, host_id = ?, address = ?,
		port = ?, encryption = ?, certificate = ?, login = ?, database = ?, read_only = ?,
		agent_allowed = ?, agent_reads_freely = ? WHERE id = ?`
	updateReadOnly   = `UPDATE database_connections SET read_only = ? WHERE id = ?`
	deleteConnection = `DELETE FROM database_connections WHERE id = ?`
	selectRef        = `SELECT password_ref FROM database_connections WHERE id = ?`
	updateRef        = `UPDATE database_connections SET password_ref = ? WHERE id = ?`
)

// Storage gives access to the migrated database of Pegasus. *sqlitedb.Database
// implements it.
//
//	var storage database.Storage = sqlitedb.New(path, host.Migrations(), database.Migrations())
type Storage interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Repository stores the connections in SQLite.
//
//	connections := database.NewRepository(storage)
type Repository struct {
	storage Storage
}

// NewRepository returns the repository over storage.
//
//	connections := database.NewRepository(storage)
func NewRepository(storage Storage) *Repository { return &Repository{storage: storage} }

// List returns every connection, ordered by name.
//
//	saved, err := connections.List(ctx)
func (r *Repository) List(ctx context.Context) (listed []Connection, err error) {
	handle, err := r.storage.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectSorted)
	if err != nil {
		return nil, fmt.Errorf("list database connections: %w", err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []Connection{}
	for rows.Next() {
		next, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("read database connection: %w", err)
		}
		listed = append(listed, next)
	}
	return listed, rows.Err()
}

// Get returns one connection. It fails with ErrNotFound when it is gone.
//
//	saved, err := connections.Get(ctx, id)
func (r *Repository) Get(ctx context.Context, id ID) (Connection, error) {
	handle, err := r.storage.Handle(ctx)
	if err != nil {
		return Connection{}, err
	}
	found, err := scan(handle.QueryRowContext(ctx, selectOne, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Connection{}, notFound(id)
	}
	if err != nil {
		return Connection{}, fmt.Errorf("get database connection %q: %w", id, err)
	}
	return found, nil
}

// Create saves a new connection and returns it as stored.
//
//	saved, err := connections.Create(ctx, details)
func (r *Repository) Create(ctx context.Context, details Details) (Connection, error) {
	details = details.normalized()
	if err := details.Validate(); err != nil {
		return Connection{}, err
	}
	id := ID(rand.Text())
	if err := r.change(ctx, id, insertConnection, append([]any{id}, details.bound()...)...); err != nil {
		return Connection{}, err
	}
	return r.Get(ctx, id)
}

// Update replaces the details of a connection and returns it as stored. It keeps the
// reference to the password: Passwords.Forget removes one that is not to be used again.
//
//	saved, err := connections.Update(ctx, id, details)
func (r *Repository) Update(ctx context.Context, id ID, details Details) (Connection, error) {
	details = details.normalized()
	if err := details.Validate(); err != nil {
		return Connection{}, err
	}
	if err := r.change(ctx, id, updateConnection, append(details.bound(), id)...); err != nil {
		return Connection{}, err
	}
	return r.Get(ctx, id)
}

// SetReadOnly saves whether the connection opens read only.
//
//	err := connections.SetReadOnly(ctx, id, true)
func (r *Repository) SetReadOnly(ctx context.Context, id ID, isReadOnly bool) error {
	return r.change(ctx, id, updateReadOnly, isReadOnly, id)
}

// Delete removes a connection. Forget its password first, or the keyring keeps it.
//
//	err := connections.Delete(ctx, id)
func (r *Repository) Delete(ctx context.Context, id ID) error {
	return r.change(ctx, id, deleteConnection, id)
}

// passwordRef is empty for a connection without a saved password.
func (r *Repository) passwordRef(ctx context.Context, id ID) (host.SecretRef, error) {
	handle, err := r.storage.Handle(ctx)
	if err != nil {
		return "", err
	}
	var ref sql.NullString
	err = handle.QueryRowContext(ctx, selectRef, id).Scan(&ref)
	if errors.Is(err, sql.ErrNoRows) {
		return "", notFound(id)
	}
	if err != nil {
		return "", fmt.Errorf("find the password of database connection %q: %w", id, err)
	}
	return host.SecretRef(ref.String), nil
}

func (r *Repository) setPasswordRef(ctx context.Context, id ID, ref host.SecretRef) error {
	return r.change(ctx, id, updateRef, sql.NullString{String: string(ref), Valid: ref != ""}, id)
}

// change runs a statement that must touch the connection id. The arguments are
// whatever the statement binds, which database/sql takes untyped.
func (r *Repository) change(ctx context.Context, id ID, statement string, arguments ...any) error {
	handle, err := r.storage.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return fmt.Errorf("write database connection %q: %w", id, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("write database connection %q: %w", id, err)
	}
	if changed == 0 {
		return notFound(id)
	}
	return nil
}

// bound lists the values of columns after the ID, untyped as database/sql takes them.
func (d Details) bound() []any {
	return []any{
		d.Name, d.Engine, d.Reach, sql.NullString{String: string(d.HostID), Valid: d.HostID != ""}, d.Address,
		d.Port, d.Encryption, d.Certificate, d.User, d.Database, d.ReadOnly, d.AgentAllowed, d.AgentReadsFreely,
	}
}

// scanner is what *sql.Row and *sql.Rows share.
type scanner interface {
	Scan(destinations ...any) error
}

func scan(row scanner) (Connection, error) {
	var next Connection
	var hostID sql.NullString
	err := row.Scan(&next.ID, &next.Name, &next.Engine, &next.Reach, &hostID, &next.Address, &next.Port,
		&next.Encryption, &next.Certificate, &next.User, &next.Database, &next.ReadOnly, &next.AgentAllowed, &next.AgentReadsFreely,
		&next.HasPassword)
	next.HostID = host.ID(hostID.String)
	return next, err
}
