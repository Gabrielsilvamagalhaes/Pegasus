package files_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

func openText(t *testing.T, browser *files.Browser, path string) files.OpenedFile {
	t.Helper()
	opened, err := browser.Open(t.Context(), sessionID, path)
	must(t, err)
	return opened
}

func TestASaveKeepsTheModeAndReplacesWhatALinkLeadsTo(t *testing.T) {
	folder := t.TempDir()
	target := write(t, filepath.Join(folder, "target"), "old")
	must(t, os.Chmod(target, 0o640))
	must(t, os.Mkdir(filepath.Join(folder, "sub"), 0o755))
	link := filepath.Join(folder, "sub", "link")
	must(t, os.Symlink("../target", link))
	browser := browse(t, nil)
	version, err := browser.Save(t.Context(), sessionID, link, "new", openText(t, browser, link).Version)
	must(t, err)
	expectContent(t, target, "new")
	expectNames(t, folder, "sub", "target")
	expectNames(t, filepath.Join(folder, "sub"), "link")
	info, err := os.Lstat(link)
	must(t, err)
	if info.Mode()&fs.ModeSymlink == 0 {
		t.Errorf("the link = %v, want still a link", info.Mode())
	}
	info, err = os.Stat(target)
	must(t, err)
	if info.Mode().Perm() != 0o640 {
		t.Errorf("the mode = %v, want 0640", info.Mode())
	}
	if again := openText(t, browser, target); again.Version != version {
		t.Errorf("Save() = %q, want the version %q of what is there", version, again.Version)
	}
}

func TestASaveOverAnotherVersionWritesNothing(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "old")
	browser := browse(t, nil)
	opened := openText(t, browser, path)
	write(t, path, "new") // the same size
	_, err := browser.Save(t.Context(), sessionID, path, "mine", opened.Version)
	params := expectCode(t, err, "changed")
	expectContent(t, path, "new")
	expectNames(t, folder, "a")

	_, err = browser.Save(t.Context(), sessionID, path, "mine", files.Version(params["version"]))
	must(t, err)
	expectContent(t, path, "mine")
}

func TestAFileThatIsGoneIsOnlyWrittenAgainWhenAsked(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "old")
	browser := browse(t, nil)
	opened := openText(t, browser, path)
	must(t, os.Remove(path))
	_, err := browser.Save(t.Context(), sessionID, path, "mine", opened.Version)
	if params := expectCode(t, err, "changed"); params["version"] != string(files.NoFile) {
		t.Errorf("params = %v, want the version of no file", params)
	}
	expectNames(t, folder)
	_, err = browser.Save(t.Context(), sessionID, path, "mine", files.NoFile)
	must(t, err)
	expectContent(t, path, "mine")
}

func TestAChangeWhileTheTextIsWrittenIsNoticed(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "old")
	browser := browse(t, func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Write {
			return os.WriteFile(path, []byte("theirs"), 0o644)
		}
		return nil
	})
	opened := openText(t, browser, path)
	_, err := browser.Save(t.Context(), sessionID, path, "mine", opened.Version)
	expectCode(t, err, "changed")
	expectContent(t, path, "theirs")
	expectNames(t, folder, "a")
}

func TestAFileThatIsClosedToTheUserIsNotReplaced(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "old")
	must(t, os.Chmod(path, 0o444))
	browser := browse(t, nil)
	_, err := browser.Save(t.Context(), sessionID, path, "new", openText(t, browser, path).Version)
	if params := expectCode(t, err, "not_writable"); params["owner"] == "" || params["path"] != path {
		t.Errorf("params = %v, want the owner and the path", params)
	}
	expectContent(t, path, "old")
	expectNames(t, folder, "a")
}

func TestAFileInAClosedFolderIsWrittenInPlace(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "a longer old text")
	must(t, os.Chmod(folder, 0o555))
	t.Cleanup(func() { _ = os.Chmod(folder, 0o755) })
	browser := browse(t, nil)
	_, err := browser.Save(t.Context(), sessionID, path, "new", openText(t, browser, path).Version)
	must(t, err)
	expectContent(t, path, "new")
}

func refuse(kinds ...sftpchanneltest.Request) requestHook {
	return func(kind sftpchanneltest.Request, _ string) error {
		if slices.Contains(kinds, kind) {
			return errors.New("no space")
		}
		return nil
	}
}

func TestASaveThatFailsSaysWhatIsLeft(t *testing.T) {
	const writing, removing, rmdir = sftpchanneltest.Write, sftpchanneltest.Remove, sftpchanneltest.Rmdir
	for name, tc := range map[string]struct {
		onRequest requestHook
		code      string
		left      int
	}{
		"the text cannot be written":     {refuse(writing), "refused", 1},
		"it cannot be put in place":      {refuse(sftpchanneltest.Extended), "refused", 1},
		"the part file cannot be erased": {refuse(writing, removing, rmdir), "part_left", 2},
		// Without the mode of the file the text goes into the file itself.
		"it fails in the file": {refuse(sftpchanneltest.SetFstat), "half_written", 1},
	} {
		folder := t.TempDir()
		path := write(t, filepath.Join(folder, "a"), "old")
		browser := browse(t, tc.onRequest)
		_, err := browser.Save(t.Context(), sessionID, path, "new", openText(t, browser, path).Version)
		params := expectCode(t, err, tc.code)
		if entries, _ := os.ReadDir(folder); len(entries) != tc.left {
			t.Errorf("%s: %d entries, want %d", name, len(entries), tc.left)
		}
		if tc.code == "part_left" && !strings.HasPrefix(filepath.Base(params["part"]), ".pegasus-") {
			t.Errorf("%s: params = %v, want the part file", name, params)
		}
	}
}

func TestAConnectionThatEndsWhileTheFileIsPutInPlaceIsUncertain(t *testing.T) {
	path := write(t, filepath.Join(t.TempDir(), "a"), "old")
	channels := &FakeChannels{test: t}
	channels.onRequest = func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Extended {
			channels.opened[0].Cut()
		}
		return nil
	}
	browser := files.NewBrowser(channels)
	t.Cleanup(browser.Close)
	_, err := browser.Save(t.Context(), sessionID, path, "new", openText(t, browser, path).Version)
	expectCode(t, err, "uncertain")
	if !errors.Is(err, files.ErrUncertain) {
		t.Errorf("error = %v, want ErrUncertain", err)
	}
}

func TestACopyElsewhereReplacesNothing(t *testing.T) {
	folder := t.TempDir()
	taken, free := write(t, filepath.Join(folder, "a"), "old"), filepath.Join(folder, "b")
	browser := browse(t, nil)
	_, err := browser.SaveNew(t.Context(), sessionID, taken, "new")
	expectCode(t, err, "exists")
	expectContent(t, taken, "old")
	_, err = browser.SaveNew(t.Context(), sessionID, free, "new")
	must(t, err)
	expectContent(t, free, "new")
	info, err := os.Stat(free)
	must(t, err)
	if info.Mode().Perm()&0o444 != 0o444 {
		t.Errorf("the mode = %v, want the one of new files", info.Mode())
	}
	_, err = browser.SaveNew(t.Context(), sessionID, free+"c", strings.Repeat("x", files.MaxTextBytes+1))
	expectCode(t, err, "too_large")
}

func TestATextThatIsAlreadyThereCountsAsSaved(t *testing.T) {
	path := write(t, filepath.Join(t.TempDir(), "a"), "old")
	browser := browse(t, nil)
	opened := openText(t, browser, path)
	write(t, path, "mine") // as a save whose answer was lost
	version, err := browser.Save(t.Context(), sessionID, path, "mine", opened.Version)
	must(t, err)
	if again := openText(t, browser, path); again.Version != version {
		t.Errorf("Save() = %q, want the version %q of what is there", version, again.Version)
	}
}
