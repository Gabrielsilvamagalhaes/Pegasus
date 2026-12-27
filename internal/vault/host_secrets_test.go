package vault_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

type savedSecrets struct {
	*vault.HostSecrets
	dir   string
	hosts *host.Repository
	refs  *host.SecretRefs
	store *vaulttest.FakeSecretStore
	host  host.Host
}

func openHostSecrets(t *testing.T) savedSecrets {
	t.Helper()
	dir := t.TempDir()
	database := sqlitedb.New(filepath.Join(dir, "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts, refs, store := host.NewRepository(database), host.NewSecretRefs(database), vaulttest.NewFakeSecretStore()
	created, err := hosts.Create(t.Context(), host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return savedSecrets{
		HostSecrets: vault.NewHostSecrets(refs, store), dir: dir, hosts: hosts, refs: refs, store: store, host: created,
	}
}

func (s savedSecrets) save(t *testing.T, kind host.SecretKind, secret vault.Secret) {
	t.Helper()
	if err := s.Save(t.Context(), s.host.ID, kind, secret); err != nil {
		t.Fatalf("Save(%q) error = %v", kind, err)
	}
}

// assertNotOnDisk reads every file SQLite wrote, journals included.
func (s savedSecrets) assertNotOnDisk(t *testing.T, secret string) {
	t.Helper()
	files, err := os.ReadDir(s.dir)
	if err != nil || len(files) == 0 {
		t.Fatalf("ReadDir() = %v, %v, want the database", files, err)
	}
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(s.dir, file.Name()))
		if err != nil || strings.Contains(string(content), secret) {
			t.Errorf("%s holds the secret, or cannot be read: %v", file.Name(), err)
		}
	}
}

func TestOnlyTheReferenceReachesTheDatabase(t *testing.T) {
	secrets := openHostSecrets(t)
	secrets.save(t, host.PasswordSecret, "s3cret-old")
	secrets.save(t, host.PasswordSecret, "s3cret-new")
	read, err := secrets.Read(t.Context(), secrets.host.ID, host.PasswordSecret)
	if err != nil || string(read) != "s3cret-new" {
		t.Errorf("Read() returned another secret than the last one, error %v", err)
	}
	if entries := secrets.store.Values(); len(entries) != 1 {
		t.Errorf("the keyring has %d entries, want the replaced one only", len(entries))
	}
	if ref, err := secrets.refs.Find(t.Context(), secrets.host.ID, host.PasswordSecret); err != nil || ref == "" {
		t.Errorf("Find() = %q, %v, want the reference", ref, err)
	}
	secrets.assertNotOnDisk(t, "s3cret")
}

func TestWithoutAKeyringNothingIsWritten(t *testing.T) {
	secrets := openHostSecrets(t)
	secrets.store.FailWith(vault.ErrUnavailable)
	err := secrets.Save(t.Context(), secrets.host.ID, host.PasswordSecret, "s3cret")
	var failure *vault.Failure
	if !errors.As(err, &failure) || failure.FailureCode() != "credentials.keyring_unavailable" {
		t.Errorf("Save() error = %v, want the code credentials.keyring_unavailable", err)
	}
	if strings.Contains(err.Error(), "s3cret") {
		t.Errorf("Save() error holds the secret: %v", err)
	}
	if saved, err := secrets.Has(t.Context(), secrets.host.ID, host.PasswordSecret); saved || err != nil {
		t.Errorf("Has() = %t, %v, want no reference", saved, err)
	}
	secrets.assertNotOnDisk(t, "s3cret")
}

func TestASecretOfAHostThatIsGoneIsNotKept(t *testing.T) {
	secrets := openHostSecrets(t)
	err := secrets.Save(t.Context(), "gone", host.PasswordSecret, "s3cret")
	if !errors.Is(err, host.ErrNotFound) || len(secrets.store.Values()) != 0 {
		t.Errorf("Save() error = %v with %d entries left, want ErrNotFound and none", err, len(secrets.store.Values()))
	}
}

func TestForgetHostRemovesEveryKind(t *testing.T) {
	secrets := openHostSecrets(t)
	secrets.save(t, host.PasswordSecret, "one")
	secrets.save(t, "passphrase", "two")
	if err := secrets.ForgetHost(t.Context(), secrets.host.ID); err != nil || len(secrets.store.Values()) != 0 {
		t.Errorf("ForgetHost() error = %v with %d entries left, want none", err, len(secrets.store.Values()))
	}
	if err := secrets.hosts.Delete(t.Context(), secrets.host.ID); err != nil {
		t.Errorf("Delete() error = %v, want no reference in the way", err)
	}
}

func TestAnEntryThatCannotBeRemovedKeepsItsReference(t *testing.T) {
	secrets := openHostSecrets(t)
	secrets.save(t, host.PasswordSecret, "s3cret")
	secrets.store.FailWith(vault.ErrLocked)
	forget := map[string]error{
		"ForgetHost": secrets.ForgetHost(t.Context(), secrets.host.ID),
		"Forget":     secrets.Forget(t.Context(), secrets.host.ID, host.PasswordSecret),
	}
	for name, err := range forget {
		var failure *vault.Failure
		if !errors.As(err, &failure) || failure.FailureCode() != "credentials.not_forgotten" {
			t.Errorf("%s() error = %v, want the code credentials.not_forgotten", name, err)
		}
	}
	secrets.store.FailWith(nil)
	if _, err := secrets.Read(t.Context(), secrets.host.ID, host.PasswordSecret); err != nil {
		t.Errorf("Read() error = %v, want the secret still reachable", err)
	}
}

func TestForgetAndReadWithoutASecret(t *testing.T) {
	secrets := openHostSecrets(t)
	secrets.save(t, host.PasswordSecret, "s3cret")
	for range 2 {
		if err := secrets.Forget(t.Context(), secrets.host.ID, host.PasswordSecret); err != nil {
			t.Errorf("Forget() error = %v", err)
		}
	}
	if _, err := secrets.Read(t.Context(), secrets.host.ID, host.PasswordSecret); !errors.Is(err, vault.ErrNotFound) {
		t.Errorf("Read() error = %v, want ErrNotFound", err)
	}
}

// FakeLockingRefs locks the keyring just before the reference would be stored.
type FakeLockingRefs struct {
	*host.SecretRefs
	store *vaulttest.FakeSecretStore
}

func (f FakeLockingRefs) Put(context.Context, host.ID, host.SecretKind, host.SecretRef) error {
	f.store.FailWith(vault.ErrLocked)
	return errors.New("disk full")
}

func TestAnEntryLeftBehindIsReported(t *testing.T) {
	saved := openHostSecrets(t)
	secrets := vault.NewHostSecrets(FakeLockingRefs{SecretRefs: saved.refs, store: saved.store}, saved.store)
	err := secrets.Save(t.Context(), saved.host.ID, host.PasswordSecret, "s3cret")
	var failure *vault.Failure
	if !errors.As(err, &failure) || failure.FailureCode() != "credentials.orphaned" || strings.Contains(err.Error(), "s3cret") {
		t.Errorf("Save() error = %v, want the code credentials.orphaned without the secret", err)
	}
}
