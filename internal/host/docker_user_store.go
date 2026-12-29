package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const (
	// Each of them is for one login: who may act as whom is a rule of one server about one
	// account.
	selectDockerUser = `SELECT d.name FROM host_docker_users d JOIN hosts h ON h.id = d.host_id
		WHERE h.id = ? AND h.address = ? AND h.port = ? AND h.user = ?`
	saveDockerUser = `INSERT INTO host_docker_users (host_id, name)
		SELECT id, ? FROM hosts WHERE id = ? AND address = ? AND port = ? AND user = ?
		ON CONFLICT (host_id) DO UPDATE SET name = excluded.name`
)

// DockerUser returns who Docker runs as for a session with login, empty for the user of
// the login and for a host that has another login by now.
//
//	user, err := hosts.DockerUser(ctx, saved.ID, login)
func (r *Repository) DockerUser(ctx context.Context, id ID, login ssh.Target) (string, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return "", err
	}
	var user string
	endpoint := login.Endpoint
	err = handle.QueryRowContext(ctx, selectDockerUser, id, endpoint.Address, endpoint.Port, login.User).Scan(&user)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("read the docker user of host %q: %w", id, err)
	}
	return user, nil
}

// SetDockerUser keeps who Docker runs as on a host. An empty user goes back to the one of
// the login. It fails with ErrNotFound when the host is gone or has another login by now.
//
//	err := hosts.SetDockerUser(ctx, saved.ID, login, "ops")
func (r *Repository) SetDockerUser(ctx context.Context, id ID, login ssh.Target, user string) error {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	endpoint := login.Endpoint
	result, err := handle.ExecContext(ctx, saveDockerUser, user, id, endpoint.Address, endpoint.Port, login.User)
	if err != nil {
		return fmt.Errorf("save the docker user of host %q: %w", id, err)
	}
	return requireChange(result, id)
}
