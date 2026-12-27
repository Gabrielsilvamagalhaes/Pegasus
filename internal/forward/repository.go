package forward

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

const (
	columns       = `id, host_id, label, local_port, remote_host, remote_port`
	selectOfHost  = `SELECT ` + columns + ` FROM forwards WHERE host_id = ? ORDER BY label COLLATE NOCASE, id`
	selectOne     = `SELECT ` + columns + ` FROM forwards WHERE id = ?`
	insertForward = `INSERT INTO forwards (` + columns + `) VALUES (?, ?, ?, ?, ?, ?)`
	updateForward = `UPDATE forwards SET label = ?, local_port = ?, remote_host = ?, remote_port = ? WHERE id = ?`
	deleteForward = `DELETE FROM forwards WHERE id = ?`
)

// Database gives access to the migrated database. *sqlitedb.Database
// implements it.
//
//	var database forward.Database = sqlitedb.New(path, host.Migrations(), forward.Migrations())
type Database interface {
	Handle(ctx context.Context) (*sql.DB, error)
}

// Repository stores forwards in SQLite.
//
//	forwards := forward.NewRepository(database)
type Repository struct {
	database Database
}

// NewRepository returns the repository over database.
//
//	forwards := forward.NewRepository(database)
func NewRepository(database Database) *Repository {
	return &Repository{database: database}
}

// List returns the forwards of one host, ordered by label.
//
//	saved, err := forwards.List(ctx, hostID)
func (r *Repository) List(ctx context.Context, hostID host.ID) (listed []Forward, err error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := handle.QueryContext(ctx, selectOfHost, hostID)
	if err != nil {
		return nil, fmt.Errorf("list forwards of host %q: %w", hostID, err)
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	listed = []Forward{}
	for rows.Next() {
		next, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("read forward of host %q: %w", hostID, err)
		}
		listed = append(listed, next)
	}
	return listed, rows.Err()
}

// Get returns one forward. It fails with ErrNotFound when it is gone.
//
//	saved, err := forwards.Get(ctx, id)
func (r *Repository) Get(ctx context.Context, id ID) (Forward, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Forward{}, err
	}
	found, err := scan(handle.QueryRowContext(ctx, selectOne, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Forward{}, notFound(id)
	}
	if err != nil {
		return Forward{}, fmt.Errorf("get forward %q: %w", id, err)
	}
	return found, nil
}

// Create saves a new forward of a saved host and returns it as stored.
//
//	saved, err := forwards.Create(ctx, hostID, details)
func (r *Repository) Create(ctx context.Context, hostID host.ID, details Details) (Forward, error) {
	saved := Forward{ID: ID(rand.Text()), HostID: hostID, Details: details.normalized()}
	if err := saved.Validate(); err != nil {
		return Forward{}, err
	}
	err := r.change(ctx, saved.ID, insertForward,
		saved.ID, hostID, saved.Label, saved.LocalPort, saved.RemoteHost, saved.RemotePort)
	if err != nil {
		return Forward{}, err
	}
	return saved, nil
}

// Update replaces the details of a saved forward and returns it as stored.
//
//	saved, err := forwards.Update(ctx, id, details)
func (r *Repository) Update(ctx context.Context, id ID, details Details) (Forward, error) {
	details = details.normalized()
	if err := details.Validate(); err != nil {
		return Forward{}, err
	}
	err := r.change(ctx, id, updateForward,
		details.Label, details.LocalPort, details.RemoteHost, details.RemotePort, id)
	if err != nil {
		return Forward{}, err
	}
	return r.Get(ctx, id)
}

// Delete removes a forward. It fails with ErrNotFound when it is gone.
//
//	err := forwards.Delete(ctx, id)
func (r *Repository) Delete(ctx context.Context, id ID) error {
	return r.change(ctx, id, deleteForward, id)
}

// change runs a statement that must touch the forward id. The arguments are
// whatever the statement binds, which database/sql takes untyped.
func (r *Repository) change(ctx context.Context, id ID, statement string, arguments ...any) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, statement, arguments...)
	if err != nil {
		return fmt.Errorf("write forward %q: %w", id, err)
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("write forward %q: %w", id, err)
	}
	if changed == 0 {
		return notFound(id)
	}
	return nil
}

// scanner is what *sql.Row and *sql.Rows share.
type scanner interface {
	Scan(destinations ...any) error
}

func scan(row scanner) (Forward, error) {
	var next Forward
	err := row.Scan(&next.ID, &next.HostID, &next.Label, &next.LocalPort, &next.RemoteHost, &next.RemotePort)
	return next, err
}
