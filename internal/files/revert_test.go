package files_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
)

func TestLookReadsAnyFileAndToleratesNone(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	binary := write(t, filepath.Join(folder, "logo.png"), "\x89PNG\x00\xff")
	large := write(t, filepath.Join(folder, "dump"), strings.Repeat("x", files.MaxTextBytes+1))

	seen, err := browser.Look(t.Context(), sessionID, binary)
	must(t, err)
	if !seen.Exists || string(seen.Content) != "\x89PNG\x00\xff" || seen.Version != files.VersionOf(seen.Content) {
		t.Errorf("Look(binary) = %+v", seen)
	}
	seen, err = browser.Look(t.Context(), sessionID, large)
	must(t, err)
	info, err := os.Stat(large)
	must(t, err)
	if seen.Content != nil || seen.Size != files.MaxTextBytes+1 || seen.Version != files.VersionOfLarge(info.Size(), info.ModTime()) {
		t.Errorf("Look(large) = %d bytes, version %q", seen.Size, seen.Version)
	}
	seen, err = browser.Look(t.Context(), sessionID, filepath.Join(folder, "none"))
	must(t, err)
	if seen.Exists || seen.Version != files.NoFile {
		t.Errorf("Look(nothing) = %+v, want no file", seen)
	}
	if _, err = browser.Look(t.Context(), sessionID, folder); !errors.Is(err, files.ErrNotAFile) {
		t.Errorf("Look(folder) error = %v, want ErrNotAFile", err)
	}
}

func TestRecreateGivesTheFileItsModeAndReplacesNothing(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	target := filepath.Join(folder, "key.conf")
	must(t, browser.Recreate(t.Context(), sessionID, target, []byte("secret\n"), 0o600))
	expectContent(t, target, "secret\n")
	if info, err := os.Stat(target); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v, %v; want 0600", info.Mode(), err)
	}
	err := browser.Recreate(t.Context(), sessionID, target, []byte("other"), 0o644)
	if !errors.Is(err, files.ErrExists) {
		t.Errorf("Recreate() over a file error = %v, want ErrExists", err)
	}
	expectContent(t, target, "secret\n")
	expectNames(t, folder, "key.conf")
}

func TestRemoveOnlyDeletesTheVersionThatWasSeen(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	target := write(t, filepath.Join(folder, "new.conf"), "mine")
	err := browser.Remove(t.Context(), sessionID, target, files.VersionOf([]byte("the agent's")))
	if !errors.Is(err, files.ErrChanged) {
		t.Errorf("Remove() of another version error = %v, want ErrChanged", err)
	}
	expectContent(t, target, "mine")
	must(t, browser.Remove(t.Context(), sessionID, target, files.VersionOf([]byte("mine"))))
	expectNames(t, folder)
}
