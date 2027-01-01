package agentsmd_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeHosts lists Saved.
type FakeHosts struct{ Saved []host.Host }

func (f *FakeHosts) List(context.Context) ([]host.Host, error) { return f.Saved, nil }

const webID host.ID = "ABCDEFGH234567"

func named(id host.ID, name string) host.Host {
	return host.Host{ID: id, Details: host.Details{Name: name}}
}

func newStore(t *testing.T) (*agentsmd.Store, *FakeHosts, string) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "servers")
	hosts := &FakeHosts{Saved: []host.Host{named(webID, "web-prod-1"), named("ZYXWVUTS765432", "web-prod-1")}}
	return agentsmd.NewStore(root, hosts), hosts, root
}

// save writes the file of webID over the one that is there.
func save(t *testing.T, store *agentsmd.Store, text string) agentsmd.File {
	t.Helper()
	seen := read(t, store, webID)
	saved, err := store.Save(t.Context(), webID, text, seen.Version)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	return saved
}

func read(t *testing.T, store *agentsmd.Store, id host.ID) agentsmd.File {
	t.Helper()
	file, err := store.Read(t.Context(), id)
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	return file
}

func TestAHostWithoutAFileHasNoRulesAndNoFolder(t *testing.T) {
	store, _, root := newStore(t)
	file := read(t, store, webID)
	if file.HasRules() || file.Version != "" || file.Path != filepath.Join(root, "web-prod-1-abcdefgh", "AGENTS.md") {
		t.Errorf("Read() = %+v, want an empty file with its path", file)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Errorf("reading created %s", root)
	}
}

func TestHostsOfTheSameNameHaveFilesOfTheirOwn(t *testing.T) {
	store, _, _ := newStore(t)
	saved := save(t, store, "- Do not restart the database.\n")
	if saved.Text != "- Do not restart the database.\n" || saved.Version == "" || saved.HostName != "web-prod-1" {
		t.Errorf("Save() = %+v", saved)
	}
	if other := read(t, store, "ZYXWVUTS765432"); other.HasRules() {
		t.Errorf("the other host reads %+v", other)
	}
	info, err := os.Stat(saved.Path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want a file for the user alone", info, err)
	}
}

func TestANewNameOfTheHostMovesItsFile(t *testing.T) {
	store, hosts, root := newStore(t)
	before := save(t, store, "rules")
	hosts.Saved[0] = named(webID, "../Loja São Paulo/1")
	after := read(t, store, webID)
	if after.Text != "rules" || after.Path != filepath.Join(root, "-Loja-São-Paulo-1-abcdefgh", "AGENTS.md") {
		t.Errorf("Read() = %+v, want the rules under the new name", after)
	}
	if _, err := os.Stat(before.Path); !os.IsNotExist(err) {
		t.Errorf("%s is still there", before.Path)
	}
}

func TestSaveRefusesToWriteOverAnotherEditor(t *testing.T) {
	store, _, _ := newStore(t)
	seen := save(t, store, "mine")
	if err := os.WriteFile(seen.Path, []byte("from another editor"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Save(t.Context(), webID, "mine again", seen.Version); !errors.Is(err, agentsmd.ErrChanged) {
		t.Errorf("Save() error = %v, want ErrChanged", err)
	}
	if got := read(t, store, webID).Text; got != "from another editor" {
		t.Errorf("text = %q, want it untouched", got)
	}
}

func TestABlankTextRemovesTheFileAndItsFolder(t *testing.T) {
	store, _, _ := newStore(t)
	before := save(t, store, "rules")
	if after := save(t, store, " \n"); after.HasRules() || after.Version != "" {
		t.Errorf("Save() = %+v, want no file", after)
	}
	if _, err := os.Stat(filepath.Dir(before.Path)); !os.IsNotExist(err) {
		t.Error("the empty folder is still there")
	}
}

func TestForgetKeepsWhatElseIsInTheFolder(t *testing.T) {
	store, _, _ := newStore(t)
	if err := store.Forget(t.Context(), webID); err != nil {
		t.Errorf("Forget() without a file: error = %v", err)
	}
	file := save(t, store, "rules")
	other := filepath.Join(filepath.Dir(file.Path), "mine.txt")
	if err := os.WriteFile(other, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Forget(t.Context(), webID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Errorf("another file of the user is gone: %v", err)
	}
	if read(t, store, webID).HasRules() {
		t.Error("the rules are still there")
	}
}

func TestSaveWritesThroughALink(t *testing.T) {
	store, _, _ := newStore(t)
	file := save(t, store, "rules")
	kept := filepath.Join(t.TempDir(), "web.md")
	if err := errors.Join(os.Rename(file.Path, kept), os.Symlink(kept, file.Path)); err != nil {
		t.Fatal(err)
	}
	save(t, store, "new rules")
	if content, err := os.ReadFile(kept); err != nil || string(content) != "new rules" {
		t.Errorf("the linked file has %q, %v", content, err)
	}
}

func TestReadRefusesWhatNoAgentCanGet(t *testing.T) {
	store, _, _ := newStore(t)
	path := save(t, store, "rules").Path
	for _, test := range []struct {
		name, content string
		want          error
	}{
		{"too long", strings.Repeat("a", agentsmd.MaxBytes+1), agentsmd.ErrTooLong},
		{"no text", "\xff\xfe", agentsmd.ErrNotText},
		{"NUL", "a\x00b", agentsmd.ErrNotText},
	} {
		if err := os.WriteFile(path, []byte(test.content), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := store.Read(t.Context(), webID); !errors.Is(err, test.want) {
			t.Errorf("%s: error = %v, want %v", test.name, err, test.want)
		}
	}
	if err := errors.Join(os.Remove(path), os.Mkdir(path, 0o700)); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read(t.Context(), webID); !errors.Is(err, agentsmd.ErrNotText) {
		t.Errorf("a folder: error = %v, want ErrNotText", err)
	}
}

func TestAnUnknownHostIsNotFound(t *testing.T) {
	store, _, _ := newStore(t)
	if _, err := store.Read(t.Context(), "gone"); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("Read() error = %v, want ErrNotFound", err)
	}
	if _, err := store.Save(t.Context(), webID, strings.Repeat("a", agentsmd.MaxBytes+1), ""); !errors.Is(err, agentsmd.ErrTooLong) {
		t.Errorf("Save() error = %v, want ErrTooLong", err)
	}
}
