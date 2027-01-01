package files_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

func TestATextIsOpenedAsItIs(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	for name, text := range map[string]string{
		"empty": "", "marked": "\ufeffa\r\nb", "large": strings.Repeat("0123456\n", files.MaxTextBytes/8),
	} {
		opened, err := browser.Open(t.Context(), sessionID, write(t, filepath.Join(folder, name), text))
		if err != nil || opened.Text != text {
			t.Errorf("Open(%s) = %d bytes, %v; want %d", name, len(opened.Text), err, len(text))
		}
	}
}

func TestAFileThatSaysItIsEmptyIsReadToTheEnd(t *testing.T) {
	opened, err := browse(t, nil).Open(t.Context(), sessionID, "/proc/self/status")
	if err != nil || !strings.Contains(opened.Text, "Pid:") {
		t.Errorf("Open() = %q, %v; want the status", opened.Text, err)
	}
}

func TestAClosedFileComesWithItsOwner(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "a"), "x")
	browser := browse(t, func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Open || kind == sftpchanneltest.Mkdir {
			return fs.ErrPermission
		}
		return nil
	})
	// The fake server also closes /etc/passwd, so the owner has a number and no name.
	want := strconv.Itoa(os.Getuid())
	if want == "0" {
		want = "root"
	}
	_, err := browser.Open(t.Context(), sessionID, path)
	if params := expectCode(t, err, "no_permission"); params["owner"] != want {
		t.Errorf("params = %v, want the owner %s", params, want)
	}
	_, err = browser.CreateFile(t.Context(), sessionID, folder, "conf.d/new")
	if params := expectCode(t, err, "no_permission"); params["owner"] != want {
		t.Errorf("params = %v, want the owner %s of the folder", params, want)
	}
}

func TestWhatIsNoTextIsNotOpened(t *testing.T) {
	folder := t.TempDir()
	path := func(name string) string { return filepath.Join(folder, name) }
	write(t, path("latin1"), "caf\xe9")
	write(t, path("nul"), "a\x00b")
	write(t, path("large"), strings.Repeat("x", files.MaxTextBytes+1))
	must(t, syscall.Mkfifo(path("pipe"), 0o600))
	must(t, os.Mkdir(path("folder"), 0o700))
	browser := browse(t, nil)
	for name, want := range map[string]error{
		"latin1": files.ErrNotText, "nul": files.ErrNotText, "large": files.ErrTooLarge,
		"pipe": files.ErrNotAFile, "folder": files.ErrNotAFile,
	} {
		if _, err := browser.Open(t.Context(), sessionID, path(name)); !errors.Is(err, want) {
			t.Errorf("Open(%s) error = %v, want %v", name, err, want)
		}
	}
	_, err := browser.Open(t.Context(), sessionID, path("large"))
	if params := expectCode(t, err, "too_large"); params["size"] != "2097153" {
		t.Errorf("params = %v, want the size", params)
	}
}
