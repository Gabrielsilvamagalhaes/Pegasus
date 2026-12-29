package files_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

func TestDeletingAFolderNeedsTheWordForItsContent(t *testing.T) {
	outside, folder := write(t, filepath.Join(t.TempDir(), "outside"), "kept"), t.TempDir()
	full, empty := filepath.Join(folder, "full"), filepath.Join(folder, "empty")
	must(t, os.MkdirAll(filepath.Join(full, "deep", "deeper"), 0o755))
	for _, name := range []string{"a", "b", "deep/c", "deep/deeper/\xff"} {
		write(t, filepath.Join(full, name), "x")
	}
	must(t, os.Symlink(filepath.Dir(outside), filepath.Join(full, "deep", "link")))
	must(t, os.Mkdir(empty, 0o755))
	browser := browse(t, nil)
	err := browser.Delete(t.Context(), sessionID, full, false)
	expectCode(t, err, "not_empty")
	if !errors.Is(err, files.ErrNotEmpty) {
		t.Errorf("error = %v, want ErrNotEmpty", err)
	}
	expectNames(t, folder, "empty", "full")
	must(t, browser.Delete(t.Context(), sessionID, empty, false))
	must(t, browser.Delete(t.Context(), sessionID, full, true))
	expectNames(t, folder)
	expectContent(t, outside, "kept")
}

// No server is behind this one, because the fake server would delete the files of this
// computer if the check were missing.
func TestTheRootFolderIsRefusedBeforeAnyServerIsAsked(t *testing.T) {
	browser := files.NewBrowser(&FakeChannels{test: t, err: errors.New("no server may be asked")})
	expectCode(t, browser.Delete(t.Context(), sessionID, "/", false), "no_permission")
}

func TestDeletingALinkKeepsWhatItLeadsTo(t *testing.T) {
	folder := t.TempDir()
	real := filepath.Join(folder, "real")
	must(t, os.Mkdir(real, 0o755))
	kept := write(t, filepath.Join(real, "a"), "kept")
	must(t, os.Symlink("real", filepath.Join(folder, "link")))
	must(t, browse(t, nil).Delete(t.Context(), sessionID, filepath.Join(folder, "link"), true))
	expectNames(t, folder, "real")
	expectContent(t, kept, "kept")
}

func TestAFolderThatIsDeletedInPartSaysSo(t *testing.T) {
	sub := filepath.Join(t.TempDir(), "sub")
	must(t, os.MkdirAll(filepath.Join(sub, "kept"), 0o755))
	write(t, filepath.Join(sub, "a"), "x")
	browser := browse(t, func(kind sftpchanneltest.Request, path string) error {
		if kind == sftpchanneltest.Rmdir && filepath.Base(path) == "kept" {
			return errors.New("busy")
		}
		return nil
	})
	err := browser.Delete(t.Context(), sessionID, sub, true)
	if params := expectCode(t, err, "partly_deleted"); params["count"] != "1" {
		t.Errorf("params = %v, want 1 deleted", params)
	}
}
