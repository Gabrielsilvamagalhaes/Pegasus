// Package vaulttest holds the named fakes of package vault, for tests of the
// packages that use it. None of them touches the OS keyring.
package vaulttest

import (
	"context"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeSecretStore keeps secrets in memory and fails every call with the error
// given to FailWith.
//
//	store := vaulttest.NewFakeSecretStore()
//	store.FailWith(vault.ErrUnavailable)
type FakeSecretStore struct {
	mutex   sync.Mutex
	err     error
	secrets map[host.SecretRef]vault.Secret
}

// NewFakeSecretStore returns an empty store that works.
//
//	secrets := vault.NewHostSecrets(refs, vaulttest.NewFakeSecretStore())
func NewFakeSecretStore() *FakeSecretStore {
	return &FakeSecretStore{secrets: map[host.SecretRef]vault.Secret{}}
}

// FailWith makes every later call fail with err, and nil makes them work again.
//
//	store.FailWith(vault.ErrLocked)
func (f *FakeSecretStore) FailWith(err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.err = err
}

// Values returns every secret in the store, in no order.
//
//	if len(store.Values()) != 0 { t.Error("entry left behind") }
func (f *FakeSecretStore) Values() []vault.Secret {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	values := make([]vault.Secret, 0, len(f.secrets))
	for _, secret := range f.secrets {
		values = append(values, secret)
	}
	return values
}

// Save implements vault.SecretStore.
//
//	err := store.Save(ctx, ref, "s3cret")
func (f *FakeSecretStore) Save(_ context.Context, ref host.SecretRef, secret vault.Secret) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.err != nil {
		return f.err
	}
	f.secrets[ref] = secret
	return nil
}

// Read implements vault.SecretStore.
//
//	secret, err := store.Read(ctx, ref)
func (f *FakeSecretStore) Read(_ context.Context, ref host.SecretRef) (vault.Secret, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.err != nil {
		return "", f.err
	}
	secret, ok := f.secrets[ref]
	if !ok {
		return "", vault.ErrNotFound
	}
	return secret, nil
}

// Delete implements vault.SecretStore.
//
//	err := store.Delete(ctx, ref)
func (f *FakeSecretStore) Delete(_ context.Context, ref host.SecretRef) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.err != nil {
		return f.err
	}
	if _, ok := f.secrets[ref]; !ok {
		return vault.ErrNotFound
	}
	delete(f.secrets, ref)
	return nil
}
