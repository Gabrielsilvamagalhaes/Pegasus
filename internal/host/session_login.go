package host

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// CheckLogin tells whether a session that logged in to login still has the login
// of its host. It fails with ErrNotFound when the host is gone and with
// ErrLoginChanged when it has another one by now: what was saved for the host is
// not for that session then. No error holds the login.
//
//	err := hosts.CheckLogin(ctx, entry.HostID, login)
func (r *Repository) CheckLogin(ctx context.Context, id ID, login ssh.Target) error {
	_, current, err := r.readPolicy(ctx, id)
	if err != nil {
		return err
	}
	if current != login {
		return fmt.Errorf("check the login of host %q: %w", id, ErrLoginChanged)
	}
	return nil
}
