package host

import (
	"context"
	"crypto/rand"
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// Import is a host that comes from elsewhere, together with how it
// authenticates. It holds no secret.
//
//	found := host.Import{Details: details, Authentication: host.Authentication{Method: host.PasswordAuth}}
type Import struct {
	Details
	Authentication Authentication `json:"authentication"`
}

// Validate reports the first value that cannot be saved.
//
//	if err := found.Validate(); err != nil { return err }
func (i Import) Validate() error {
	if err := i.Details.Validate(); err != nil {
		return err
	}
	return i.Authentication.Validate()
}

func (i Import) normalized() Import {
	return Import{Details: i.Details.normalized(), Authentication: i.Authentication.normalized()}
}

// SameLogin reports whether both log in as one user at one address and port.
// Host names compare without case.
//
//	if saved.SameLogin(found.Details) { /* already there */ }
func (d Details) SameLogin(other Details) bool {
	return strings.EqualFold(d.Address, other.Address) && d.Port == other.Port && d.User == other.User
}

// Import saves new hosts, all of them or none, and returns them as stored. It
// changes no host that is there.
//
//	saved, err := hosts.Import(ctx, []host.Import{found})
func (r *Repository) Import(ctx context.Context, found []Import) ([]Host, error) {
	saved := make([]Host, 0, len(found))
	found = slices.Clone(found) // what the caller holds stays as it was given
	for i := range found {
		found[i] = found[i].normalized()
		if err := found[i].Validate(); err != nil {
			return nil, err
		}
		saved = append(saved, Host{ID: ID(rand.Text()), Details: found[i].Details})
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	if err := writeImports(ctx, handle, saved, found); err != nil {
		return nil, fmt.Errorf("import %d hosts: %w", len(found), err)
	}
	return saved, nil
}

// writeImports stores each host with the authentication found at its position.
func writeImports(ctx context.Context, handle *sql.DB, saved []Host, found []Import) error {
	tx, err := handle.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	for i, imported := range saved {
		if err := writeIn(ctx, tx, imported, insertHost); err != nil {
			return err
		}
		authentication := found[i].Authentication
		if _, err := tx.ExecContext(ctx, updateAuthentication,
			authentication.Method, authentication.KeyPath, imported.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}
