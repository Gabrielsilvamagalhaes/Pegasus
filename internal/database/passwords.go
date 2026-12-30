package database

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Passwords keeps the passwords of the connections: the values in the keyring and only
// their references in the database. It is safe for concurrent use.
//
//	passwords := database.NewPasswords(connections, vault.NewKeyring())
type Passwords struct {
	connections *Repository
	store       vault.SecretStore
	// changing keeps two first saves from leaving an entry without a reference.
	changing sync.Mutex
}

// NewPasswords returns the passwords whose values are in store.
//
//	passwords := database.NewPasswords(connections, vault.NewKeyring())
func NewPasswords(connections *Repository, store vault.SecretStore) *Passwords {
	return &Passwords{connections: connections, store: store}
}

// Save keeps the password of a connection, replacing the one it had.
//
//	err := passwords.Save(ctx, saved.ID, typed)
func (p *Passwords) Save(ctx context.Context, id ID, password vault.Secret) error {
	p.changing.Lock()
	defer p.changing.Unlock()
	ref, err := p.connections.passwordRef(ctx, id)
	if err != nil {
		return err
	}
	if ref == "" {
		return p.saveFirst(ctx, id, password)
	}
	if err := p.store.Save(ctx, ref, password); err != nil {
		return fmt.Errorf("replace the password of database connection %q: %w", id, err)
	}
	return nil
}

// saveFirst writes the keyring first: a missing keyring then leaves the database untouched.
func (p *Passwords) saveFirst(ctx context.Context, id ID, password vault.Secret) error {
	ref := host.SecretRef(rand.Text())
	if err := p.store.Save(ctx, ref, password); err != nil {
		return fmt.Errorf("save the password of database connection %q: %w", id, err)
	}
	err := p.connections.setPasswordRef(ctx, id, ref)
	if err == nil {
		return nil
	}
	// Nothing would point to the entry any more, even if the caller left.
	if undo := p.store.Delete(context.WithoutCancel(ctx), ref); undo != nil {
		slog.Error("database_password_orphaned", "connection_id", id, "secret_ref", ref, "error", undo.Error())
		return fmt.Errorf("%w: %q: %w: %w", vault.ErrOrphaned, ref, undo, err)
	}
	return err
}

// Read returns the saved password. It fails with vault.ErrNotFound when there is none.
//
//	password, err := passwords.Read(ctx, saved.ID)
func (p *Passwords) Read(ctx context.Context, id ID) (vault.Secret, error) {
	ref, err := p.connections.passwordRef(ctx, id)
	if err != nil {
		return "", err
	}
	if ref == "" {
		return "", fmt.Errorf("%w: database connection %q has no saved password", vault.ErrNotFound, id)
	}
	password, err := p.store.Read(ctx, ref)
	if err != nil {
		return "", fmt.Errorf("read the password of database connection %q: %w", id, err)
	}
	return password, nil
}

// Forget removes the saved password. It is no error when there is none. When it fails
// the reference is still there, so it can be tried again.
//
//	err := passwords.Forget(ctx, saved.ID)
func (p *Passwords) Forget(ctx context.Context, id ID) error {
	p.changing.Lock()
	defer p.changing.Unlock()
	ref, err := p.connections.passwordRef(ctx, id)
	if err != nil || ref == "" {
		return err
	}
	if err := p.store.Delete(ctx, ref); err != nil && !errors.Is(err, vault.ErrNotFound) {
		return fmt.Errorf("%w: %w", vault.ErrNotForgotten, err)
	}
	return p.connections.setPasswordRef(ctx, id, "")
}
