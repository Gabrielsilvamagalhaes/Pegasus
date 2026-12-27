package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

const (
	selectSecretRef  = `SELECT ref FROM host_secrets WHERE host_id = ? AND kind = ?`
	selectSecretRefs = `SELECT ref FROM host_secrets WHERE host_id = ? ORDER BY kind`
	// selectOutdatedRefs finds what 0018_sudo_of_a_login.sql set aside.
	selectOutdatedRefs = `SELECT ref FROM host_secrets WHERE host_id = ? AND kind GLOB 'outdated:*' ORDER BY kind`
	deleteSecretRef    = `DELETE FROM host_secrets WHERE ref = ?`
	// Selecting from hosts turns a host that is gone into "nothing inserted".
	upsertSecretRef = `INSERT INTO host_secrets (host_id, kind, ref)
		SELECT id, ?, ? FROM hosts WHERE id = ?
		ON CONFLICT (host_id, kind) DO UPDATE SET ref = excluded.ref`
)

// ErrNoSecretRef means the host has no saved secret of that kind.
var ErrNoSecretRef = errors.New("no saved secret")

// SecretRef names an entry of the OS keyring. It is random and says nothing
// about the secret, so it can be stored and logged.
//
//	ref := host.SecretRef(rand.Text())
type SecretRef string

// SecretKind is what a saved secret of a host is for. A host has at most one
// secret of each kind.
//
//	saved, err := secrets.Has(ctx, id, host.SudoSecret)
type SecretKind string

// PasswordSecret is the login password of a host.
const PasswordSecret SecretKind = "password"

// PassphraseSecret is the passphrase of the private key of a host.
const PassphraseSecret SecretKind = "passphrase"

// SudoSecret is the password sudo asks the login user of a host for. It is of that
// login: a host that gets another one loses it.
const SudoSecret SecretKind = "sudo"

// SecretRefs stores where the secrets of each host are, never the secrets.
//
//	refs := host.NewSecretRefs(database)
type SecretRefs struct {
	database Database
}

// NewSecretRefs returns the references stored in database.
//
//	refs := host.NewSecretRefs(sqlitedb.New(path, host.Migrations()))
func NewSecretRefs(database Database) *SecretRefs {
	return &SecretRefs{database: database}
}

// Find returns the reference of one secret, or ErrNoSecretRef.
//
//	ref, err := refs.Find(ctx, saved.ID, host.PasswordSecret)
func (s *SecretRefs) Find(ctx context.Context, id ID, kind SecretKind) (SecretRef, error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return "", err
	}
	var ref SecretRef
	err = handle.QueryRowContext(ctx, selectSecretRef, id, kind).Scan(&ref)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%w: %s of host %q", ErrNoSecretRef, kind, id)
	}
	if err != nil {
		return "", fmt.Errorf("find the %s reference of host %q: %w", kind, id, err)
	}
	return ref, nil
}

// ListRefs returns the references of every secret of a host.
//
//	all, err := refs.ListRefs(ctx, saved.ID)
func (s *SecretRefs) ListRefs(ctx context.Context, id ID) ([]SecretRef, error) {
	return s.list(ctx, selectSecretRefs, id)
}

// ListOutdated returns the references of the secrets that a host lost with its old
// login. Nothing finds them by their kind anymore.
//
//	outdated, err := refs.ListOutdated(ctx, saved.ID)
func (s *SecretRefs) ListOutdated(ctx context.Context, id ID) ([]SecretRef, error) {
	return s.list(ctx, selectOutdatedRefs, id)
}

func (s *SecretRefs) list(ctx context.Context, statement string, id ID) ([]SecretRef, error) {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return nil, err
	}
	listed, err := readSecretRefs(ctx, handle, statement, id)
	if err != nil {
		return nil, fmt.Errorf("list the secret references of host %q: %w", id, err)
	}
	return listed, nil
}

// Put records where a secret of a saved host is, replacing the reference it
// had. It fails with ErrNotFound when the host is gone.
//
//	err := refs.Put(ctx, saved.ID, host.PasswordSecret, ref)
func (s *SecretRefs) Put(ctx context.Context, id ID, kind SecretKind, ref SecretRef) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, upsertSecretRef, kind, ref, id)
	if err != nil {
		return fmt.Errorf("save the %s reference of host %q: %w", kind, id, err)
	}
	return requireChange(result, id)
}

// Remove forgets a reference. One that is already gone is not an error.
//
//	err := refs.Remove(ctx, ref)
func (s *SecretRefs) Remove(ctx context.Context, ref SecretRef) error {
	handle, err := s.database.Handle(ctx)
	if err != nil {
		return err
	}
	if _, err := handle.ExecContext(ctx, deleteSecretRef, ref); err != nil {
		return fmt.Errorf("remove secret reference %q: %w", ref, err)
	}
	return nil
}

func readSecretRefs(ctx context.Context, handle *sql.DB, statement string, id ID) (listed []SecretRef, err error) {
	rows, err := handle.QueryContext(ctx, statement, id)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, rows.Close()) }()
	for rows.Next() {
		var ref SecretRef
		if err := rows.Scan(&ref); err != nil {
			return nil, err
		}
		listed = append(listed, ref)
	}
	return listed, rows.Err()
}
