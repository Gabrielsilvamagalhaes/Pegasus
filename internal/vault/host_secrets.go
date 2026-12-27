package vault

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// SecretRefs stores where the secrets of each host are. *host.SecretRefs
// implements it.
//
//	var refs vault.SecretRefs = host.NewSecretRefs(database)
type SecretRefs interface {
	Find(ctx context.Context, id host.ID, kind host.SecretKind) (host.SecretRef, error)
	ListRefs(ctx context.Context, id host.ID) ([]host.SecretRef, error)
	ListOutdated(ctx context.Context, id host.ID) ([]host.SecretRef, error)
	Put(ctx context.Context, id host.ID, kind host.SecretKind, ref host.SecretRef) error
	Remove(ctx context.Context, ref host.SecretRef) error
}

// HostSecrets saves the secrets of the hosts: the values in a SecretStore and
// only their references in the database. It is safe for concurrent use.
//
//	secrets := vault.NewHostSecrets(host.NewSecretRefs(database), vault.NewKeyring())
type HostSecrets struct {
	refs  SecretRefs
	store SecretStore
	// changing keeps two first saves from leaving an entry without a reference.
	changing sync.Mutex
}

// NewHostSecrets returns the secrets whose references are in refs and whose
// values are in store.
//
//	secrets := vault.NewHostSecrets(refs, store)
func NewHostSecrets(refs SecretRefs, store SecretStore) *HostSecrets {
	return &HostSecrets{refs: refs, store: store}
}

// Save keeps a secret of a host, replacing the one it had. Without a keyring
// it fails with ErrUnavailable or ErrLocked and writes nothing anywhere.
//
//	err := secrets.Save(ctx, saved.ID, host.PasswordSecret, vault.Secret(typed))
func (h *HostSecrets) Save(ctx context.Context, id host.ID, kind host.SecretKind, secret Secret) error {
	h.changing.Lock()
	defer h.changing.Unlock()
	ref, err := h.refs.Find(ctx, id, kind)
	if errors.Is(err, host.ErrNoSecretRef) {
		return h.saveFirst(ctx, id, kind, secret)
	}
	if err != nil {
		return err
	}
	if err := h.store.Save(ctx, ref, secret); err != nil {
		return fmt.Errorf("replace the %s of host %q: %w", kind, id, err)
	}
	return nil
}

// saveFirst writes the keyring first: a missing keyring then leaves the
// database untouched.
func (h *HostSecrets) saveFirst(ctx context.Context, id host.ID, kind host.SecretKind, secret Secret) error {
	ref := host.SecretRef(rand.Text())
	if err := h.store.Save(ctx, ref, secret); err != nil {
		return fmt.Errorf("save the %s of host %q: %w", kind, id, err)
	}
	err := h.refs.Put(ctx, id, kind, ref)
	if err == nil {
		return nil
	}
	// Nothing would point to the entry any more, even if the caller left.
	if undo := h.store.Delete(context.WithoutCancel(ctx), ref); undo != nil {
		slog.Error("secret_entry_orphaned", "host_id", id, "kind", kind, "secret_ref", ref, "error", undo.Error())
		return fmt.Errorf("%w: %q: %w: %w", ErrOrphaned, ref, undo, err)
	}
	return err
}

// Read returns a saved secret, or ErrNotFound when the host has none.
//
//	secret, err := secrets.Read(ctx, saved.ID, host.PasswordSecret)
func (h *HostSecrets) Read(ctx context.Context, id host.ID, kind host.SecretKind) (Secret, error) {
	ref, err := h.refs.Find(ctx, id, kind)
	if errors.Is(err, host.ErrNoSecretRef) {
		return "", fmt.Errorf("%w: %w", ErrNotFound, err)
	}
	if err != nil {
		return "", err
	}
	secret, err := h.store.Read(ctx, ref)
	if err != nil {
		return "", fmt.Errorf("read the %s of host %q: %w", kind, id, err)
	}
	return secret, nil
}

// Has reports whether a secret was saved, without asking the keyring.
//
//	saved, err := secrets.Has(ctx, id, host.PasswordSecret)
func (h *HostSecrets) Has(ctx context.Context, id host.ID, kind host.SecretKind) (bool, error) {
	_, err := h.refs.Find(ctx, id, kind)
	if errors.Is(err, host.ErrNoSecretRef) {
		return false, nil
	}
	return err == nil, err
}

// Forget removes one secret of a host. A host that has none is not an error.
//
//	err := secrets.Forget(ctx, id, host.PasswordSecret)
func (h *HostSecrets) Forget(ctx context.Context, id host.ID, kind host.SecretKind) error {
	h.changing.Lock()
	defer h.changing.Unlock()
	ref, err := h.refs.Find(ctx, id, kind)
	if errors.Is(err, host.ErrNoSecretRef) {
		return nil
	}
	if err != nil {
		return err
	}
	return h.forget(ctx, ref)
}

// ForgetHost removes every secret of a host, of any kind. It runs before the
// host is deleted. When it fails with ErrNotForgotten the references that are
// left still lead to the entries, so it can be tried again.
//
//	err := secrets.ForgetHost(ctx, id)
func (h *HostSecrets) ForgetHost(ctx context.Context, id host.ID) error {
	h.changing.Lock()
	defer h.changing.Unlock()
	refs, err := h.refs.ListRefs(ctx, id)
	if err != nil {
		return err
	}
	return h.forgetAll(ctx, refs)
}

// ForgetOutdated removes the secrets that a host lost with its old login. It runs
// after a host was saved, and can be tried again as ForgetHost can. Nothing uses
// those secrets anymore, also when it fails.
//
//	err := secrets.ForgetOutdated(ctx, saved.ID)
func (h *HostSecrets) ForgetOutdated(ctx context.Context, id host.ID) error {
	h.changing.Lock()
	defer h.changing.Unlock()
	refs, err := h.refs.ListOutdated(ctx, id)
	if err != nil {
		return err
	}
	return h.forgetAll(ctx, refs)
}

func (h *HostSecrets) forgetAll(ctx context.Context, refs []host.SecretRef) error {
	for _, ref := range refs {
		if err := h.forget(ctx, ref); err != nil {
			return err
		}
	}
	return nil
}

func (h *HostSecrets) forget(ctx context.Context, ref host.SecretRef) error {
	if err := h.store.Delete(ctx, ref); err != nil && !errors.Is(err, ErrNotFound) {
		return fmt.Errorf("%w: %w", ErrNotForgotten, err)
	}
	return h.refs.Remove(ctx, ref)
}
