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

// The sudo password is of one login. The password of the login itself is asked
// for again when the server refuses it, and stays.
func TestAHostWithAnotherLoginLosesItsSudoPassword(t *testing.T) {
	for name, change := range map[string]func(*host.Details){
		"user":    func(d *host.Details) { d.User = "someone" },
		"address": func(d *host.Details) { d.Address = "203.0.113.8" },
		"port":    func(d *host.Details) { d.Port = 2222 },
	} {
		t.Run(name, func(t *testing.T) {
			secrets := openHostSecrets(t)
			secrets.save(t, host.SudoSecret, "s3cret-sudo")
			secrets.save(t, host.PasswordSecret, "s3cret-login")
			secrets.edit(t, func(d *host.Details) { d.Name = "web-2" })
			if saved, err := secrets.Has(t.Context(), secrets.host.ID, host.SudoSecret); err != nil || !saved {
				t.Errorf("Has() = %t, %v after another name, want the password kept", saved, err)
			}
			secrets.store.FailWith(vault.ErrLocked)
			secrets.edit(t, change)
			if _, err := secrets.Read(t.Context(), secrets.host.ID, host.SudoSecret); !errors.Is(err, vault.ErrNotFound) {
				t.Errorf("Read() error = %v, want ErrNotFound also with a locked keyring", err)
			}
			if err := secrets.ForgetOutdated(t.Context(), secrets.host.ID); !errors.Is(err, vault.ErrNotForgotten) {
				t.Errorf("ForgetOutdated() error = %v, want ErrNotForgotten", err)
			}
			secrets.store.FailWith(nil)
			for range 2 {
				if err := secrets.ForgetOutdated(t.Context(), secrets.host.ID); err != nil {
					t.Errorf("ForgetOutdated() error = %v", err)
				}
			}
			if left := secrets.store.Values(); len(left) != 1 || string(left[0]) != "s3cret-login" {
				t.Errorf("%d secrets are left, want the one of the login", len(left))
			}
		})
	}
}

// A host that changes twice while the keyring is locked, and is then deleted.
func TestOutdatedSecretsGoWithTheHost(t *testing.T) {
	secrets := openHostSecrets(t)
	for _, user := range []string{"one", "two"} {
		secrets.save(t, host.SudoSecret, vault.Secret("s3cret-"+user))
		secrets.edit(t, func(d *host.Details) { d.User = user })
	}
	if err := secrets.ForgetHost(t.Context(), secrets.host.ID); err != nil || len(secrets.store.Values()) != 0 {
		t.Errorf("ForgetHost() = %v and %d secrets are left, want none", err, len(secrets.store.Values()))
	}
	if err := secrets.hosts.Delete(t.Context(), secrets.host.ID); err != nil {
		t.Errorf("Delete() error = %v", err)
	}
}

func (s *savedSecrets) edit(t *testing.T, change func(*host.Details)) {
	t.Helper()
	change(&s.host.Details)
	if _, err := s.hosts.Update(t.Context(), s.host.ID, s.host.Details); err != nil {
		t.Fatalf("Update() error = %v", err)
	}
}
