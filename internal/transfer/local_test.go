package transfer_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// temporary returns a directory without links in its path.
func temporary(t *testing.T) string {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	return directory
}

func write(t *testing.T, path, content string) string {
	t.Helper()
	must(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func content(t *testing.T, path string) string {
	t.Helper()
	read, err := os.ReadFile(path)
	must(t, err)
	return string(read)
}

func names(t *testing.T, directory string) []string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	must(t, err)
	listed := []string{}
	for _, entry := range entries {
		listed = append(listed, entry.Name())
	}
	return listed
}

func localDisk(protected ...string) transfer.LocalDisk {
	return transfer.NewLocalDisk(transfer.NewPathRules("", protected...))
}

func TestALocalSourceShowsWhereTheLinkLeads(t *testing.T) {
	directory := temporary(t)
	real := write(t, filepath.Join(directory, "real.txt"), "abc")
	link := filepath.Join(directory, "notes.txt")
	must(t, os.Symlink(real, link))
	source, err := localDisk().Source(t.Context(), link)
	must(t, err)
	defer func() { _ = source.Close() }()
	if source.Path() != real || source.Size() != 3 {
		t.Errorf("Source() = %q of %d bytes, want %q of 3", source.Path(), source.Size(), real)
	}
}

func TestALocalSourceRefusesAllButPlainFiles(t *testing.T) {
	directory, secrets := temporary(t), temporary(t)
	secret := write(t, filepath.Join(secrets, "secret"), "s")
	path := func(name string) string { return filepath.Join(directory, name) }
	must(t, os.Symlink(secret, path("to-secret")))
	must(t, os.Symlink(directory, path("to-directory")))
	must(t, syscall.Mkfifo(path("fifo"), 0o600))
	must(t, os.Link(write(t, path("first"), "x"), path("second")))
	must(t, os.Truncate(write(t, path("large"), ""), transfer.MaxFileBytes+1))
	cases := map[string]error{
		path("to-secret"): transfer.ErrUnusable, secret: transfer.ErrProtected,
		path("to-directory"): transfer.ErrDirectory, directory: transfer.ErrDirectory,
		path("fifo"): transfer.ErrUnusable, path("second"): transfer.ErrUnusable,
		path("large"): transfer.ErrTooLarge, path("missing"): transfer.ErrUnusable,
		"/dev/null": transfer.ErrProtected,
	}
	for asked, want := range cases {
		if _, err := localDisk(secrets).Source(t.Context(), asked); !errors.Is(err, want) {
			t.Errorf("Source(%q) error = %v, want %v", asked, err, want)
		}
	}
}

func TestALocalSourceNoticesThatItsContentChanged(t *testing.T) {
	path := write(t, filepath.Join(temporary(t), "a"), "abc")
	source, err := localDisk().Source(t.Context(), path)
	must(t, err)
	defer func() { _ = source.Close() }()
	write(t, path, "xyz")
	_, err = io.ReadAll(source)
	must(t, err)
	if err := source.Verify(); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Verify() = %v, want ErrChanged", err)
	}
}

func destinationFor(t *testing.T, path string) transfer.Destination {
	t.Helper()
	destination, err := localDisk().Destination(t.Context(), path)
	must(t, err)
	t.Cleanup(func() { _ = destination.Close() })
	return destination
}

func fill(t *testing.T, destination transfer.Destination, text string) {
	t.Helper()
	must(t, destination.Prepare(0o755))
	_, err := io.WriteString(destination, text)
	must(t, err)
}

func expectMode(t *testing.T, path string, want fs.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	must(t, err)
	if info.Mode() != want {
		t.Errorf("mode of %q = %v, want %v", path, info.Mode(), want)
	}
}

func TestADownloadedFileIsNeverExecutable(t *testing.T) {
	directory := temporary(t)
	fresh, replaced := filepath.Join(directory, "new"), write(t, filepath.Join(directory, "old"), "old")
	must(t, os.Chmod(replaced, 0o755))
	for path, mode := range map[string]fs.FileMode{fresh: 0o600, replaced: 0o644} {
		destination := destinationFor(t, path)
		fill(t, destination, "new content")
		must(t, destination.Commit())
		expectMode(t, path, mode)
		if content(t, path) != "new content" {
			t.Errorf("content of %q = %q", path, content(t, path))
		}
	}
}

func TestADestinationThatIsNotAPlainFileIsRefused(t *testing.T) {
	directory := temporary(t)
	link := filepath.Join(directory, "link")
	must(t, os.Symlink(write(t, filepath.Join(directory, "target"), "x"), link))
	cases := map[string]error{
		link: transfer.ErrUnusable, directory: transfer.ErrDirectory,
		filepath.Join(directory, "missing", "a"): transfer.ErrUnusable,
		filepath.Join(directory, ".bashrc"):      transfer.ErrProtected,
	}
	for path, want := range cases {
		if _, err := localDisk().Destination(t.Context(), path); !errors.Is(err, want) {
			t.Errorf("Destination(%q) error = %v, want %v", path, err, want)
		}
	}
}

func TestADestinationReplacesOnlyWhatTheQuestionSaid(t *testing.T) {
	cases := map[string]func(path, victim string){
		"a file appeared":      func(path, _ string) { write(t, path, "theirs") },
		"a link was planted":   func(path, victim string) { must(t, os.Symlink(victim, path)) },
		"the file was swapped": func(path, victim string) { must(t, os.Rename(victim, path)) },
	}
	for name, meddle := range cases {
		directory := temporary(t)
		path, victim := filepath.Join(directory, "out"), write(t, filepath.Join(directory, "victim"), "theirs")
		if name == "the file was swapped" {
			write(t, path, "old")
		}
		destination := destinationFor(t, path)
		fill(t, destination, "downloaded")
		meddle(path, victim)
		if err := destination.Commit(); !errors.Is(err, transfer.ErrChanged) {
			t.Errorf("%s: Commit() = %v, want ErrChanged", name, err)
		}
		must(t, destination.Close())
		if content(t, path) != "theirs" {
			t.Errorf("%s: content = %q, want it untouched", name, content(t, path))
		}
	}
}

func TestADestinationDoesNotFollowADirectoryThatWasSwapped(t *testing.T) {
	root := temporary(t)
	chosen, elsewhere := filepath.Join(root, "chosen"), filepath.Join(root, "elsewhere")
	must(t, os.Mkdir(chosen, 0o700))
	must(t, os.Mkdir(elsewhere, 0o700))
	destination := destinationFor(t, filepath.Join(chosen, "out"))
	must(t, os.Rename(chosen, filepath.Join(root, "moved")))
	must(t, os.Symlink(elsewhere, chosen))
	if err := destination.Prepare(0o600); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Prepare() = %v, want ErrChanged", err)
	}
	if written := names(t, elsewhere); len(written) != 0 {
		t.Errorf("files elsewhere = %q, want none", written)
	}
}

func TestClosingADestinationRemovesThePart(t *testing.T) {
	directory := temporary(t)
	destination := destinationFor(t, filepath.Join(directory, "out"))
	fill(t, destination, "half")
	must(t, destination.Close())
	must(t, destination.Close())
	if left := names(t, directory); len(left) != 0 {
		t.Errorf("files left = %q, want none", left)
	}
}
