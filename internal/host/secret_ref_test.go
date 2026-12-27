package host_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openSecretRefs(t *testing.T) (*host.Repository, *host.SecretRefs, host.Host) {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts := host.NewRepository(database)
	saved, err := hosts.Create(t.Context(), web())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	return hosts, host.NewSecretRefs(database), saved
}

func putRef(t *testing.T, refs *host.SecretRefs, id host.ID, kind host.SecretKind, ref host.SecretRef) {
	t.Helper()
	if err := refs.Put(t.Context(), id, kind, ref); err != nil {
		t.Fatalf("Put(%q, %q) error = %v", kind, ref, err)
	}
}

func TestAHostKeepsOneReferencePerKind(t *testing.T) {
	_, refs, saved := openSecretRefs(t)
	if _, err := refs.Find(t.Context(), saved.ID, host.PasswordSecret); !errors.Is(err, host.ErrNoSecretRef) {
		t.Errorf("Find() error = %v, want ErrNoSecretRef", err)
	}
	putRef(t, refs, saved.ID, host.PasswordSecret, "ref-1")
	putRef(t, refs, saved.ID, host.PasswordSecret, "ref-2")
	putRef(t, refs, saved.ID, "sudo", "ref-3")
	if ref, err := refs.Find(t.Context(), saved.ID, host.PasswordSecret); err != nil || ref != "ref-2" {
		t.Errorf("Find() = %q, %v, want ref-2", ref, err)
	}
	listed, err := refs.ListRefs(t.Context(), saved.ID)
	if want := []host.SecretRef{"ref-2", "ref-3"}; err != nil || !slices.Equal(listed, want) {
		t.Errorf("ListRefs() = %q, %v, want %q", listed, err, want)
	}
}

func TestPutNeedsASavedHost(t *testing.T) {
	_, refs, _ := openSecretRefs(t)
	if err := refs.Put(t.Context(), "gone", host.PasswordSecret, "ref-1"); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("Put() error = %v, want ErrNotFound", err)
	}
}

func TestAHostWithAReferenceCannotBeDeleted(t *testing.T) {
	hosts, refs, saved := openSecretRefs(t)
	putRef(t, refs, saved.ID, host.PasswordSecret, "ref-1")
	if err := hosts.Delete(t.Context(), saved.ID); err == nil {
		t.Fatal("Delete() = nil error, want the reference to keep the host")
	}
	for range 2 {
		if err := refs.Remove(t.Context(), "ref-1"); err != nil {
			t.Fatalf("Remove() error = %v", err)
		}
	}
	if err := hosts.Delete(t.Context(), saved.ID); err != nil {
		t.Errorf("Delete() after Remove() error = %v", err)
	}
}
