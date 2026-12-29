package files_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCreatingAndRenamingReplaceNothing(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	created, err := browser.CreateFile(t.Context(), sessionID, folder, "a b.txt")
	if err != nil || created != filepath.Join(folder, "a b.txt") {
		t.Fatalf("CreateFile() = %q, %v", created, err)
	}
	_, err = browser.CreateFolder(t.Context(), sessionID, folder, "sub")
	must(t, err)
	_, err = browser.CreateFolder(t.Context(), sessionID, folder, "sub")
	expectCode(t, err, "exists")
	_, err = browser.Rename(t.Context(), sessionID, created, "sub")
	expectCode(t, err, "exists")
	renamed, err := browser.Rename(t.Context(), sessionID, created, "c")
	if err != nil || renamed != filepath.Join(folder, "c") {
		t.Errorf("Rename() = %q, %v", renamed, err)
	}
	expectNames(t, folder, "c", "sub")
}

func TestANameThatNoFileCanHaveIsRefused(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	for _, name := range []string{"", ".", "..", "/a", "a/", "a//b", "a/../b", "a\x00", "\xff"} {
		_, err := browser.CreateFile(t.Context(), sessionID, folder, name)
		expectCode(t, err, "invalid_name")
		_, err = browser.CreateFolder(t.Context(), sessionID, folder, name)
		expectCode(t, err, "invalid_name")
		_, err = browser.Rename(t.Context(), sessionID, filepath.Join(folder, "c"), name)
		expectCode(t, err, "invalid_name")
	}
	expectNames(t, folder)
}

func TestRenamingMovesNothingToAnotherFolder(t *testing.T) {
	folder := t.TempDir()
	must(t, os.Mkdir(filepath.Join(folder, "sub"), 0o755))
	old := write(t, filepath.Join(folder, "a"), "")
	_, err := browse(t, nil).Rename(t.Context(), sessionID, old, "sub/a")
	expectCode(t, err, "invalid_name")
	expectNames(t, folder, "a", "sub")
}

func TestCreatingAddsTheFoldersThatTheNameHas(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	created, err := browser.CreateFile(t.Context(), sessionID, folder, "conf.d/ssl/site.conf")
	if err != nil || created != filepath.Join(folder, "conf.d/ssl/site.conf") {
		t.Fatalf("CreateFile() = %q, %v", created, err)
	}
	must(t, os.Symlink("conf.d", filepath.Join(folder, "link")))
	_, err = browser.CreateFolder(t.Context(), sessionID, folder, "link/more")
	must(t, err)
	expectNames(t, filepath.Join(folder, "conf.d"), "more", "ssl")
	expectNames(t, filepath.Join(folder, "conf.d/ssl"), "site.conf")
}

func TestCreatingUnderAFileOrOverAnEntryAddsNoFolder(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "a"), "")
	browser := browse(t, nil)
	_, err := browser.CreateFile(t.Context(), sessionID, folder, "a/b/c")
	params := expectCode(t, err, "not_a_folder")
	if params["path"] != filepath.Join(folder, "a") {
		t.Errorf("path = %q, want the file that is in the way", params["path"])
	}
	_, err = browser.CreateFolder(t.Context(), sessionID, folder, "a")
	expectCode(t, err, "exists")
	expectNames(t, folder, "a")
}

func TestTakenNamesTheFilesThatAreThere(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "b"), "")
	must(t, os.Symlink("none", filepath.Join(folder, "d")))
	taken, err := browse(t, nil).Taken(t.Context(), sessionID, folder, []string{"a", "b", "c", "d"})
	if err != nil || !slices.Equal(taken, []string{"b", "d"}) {
		t.Errorf("Taken() = %q, %v; want b and d", taken, err)
	}
}
