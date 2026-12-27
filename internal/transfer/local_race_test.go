package transfer_test

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// raceLength is how long the swaps go on: seconds were not needed to win the
// race thousands of times before paths were opened in one step (issue #24).
const raceLength = 400 * time.Millisecond

func exchange(first, second string) error {
	return unix.Renameat2(unix.AT_FDCWD, first, unix.AT_FDCWD, second, unix.RENAME_EXCHANGE)
}

// swapForever is a program of the agent that keeps exchanging two names until
// the test ends.
func swapForever(t *testing.T, first, second string) {
	t.Helper()
	done := make(chan struct{})
	var swapping sync.WaitGroup
	swapping.Go(func() {
		for {
			select {
			case <-done:
				return
			default:
				_ = exchange(first, second)
			}
		}
	})
	t.Cleanup(func() { close(done); swapping.Wait() })
}

// contested returns a directory that takes turns with a link to a hidden one.
func contested(t *testing.T) (visible, hidden string) {
	t.Helper()
	root := temporary(t)
	visible, hidden = filepath.Join(root, "x"), filepath.Join(root, ".ssh")
	must(t, os.Mkdir(visible, 0o700))
	must(t, os.Mkdir(hidden, 0o700))
	write(t, filepath.Join(visible, "config"), "harmless")
	link := filepath.Join(root, "y")
	must(t, os.Symlink(hidden, link))
	swapForever(t, visible, link)
	return visible, hidden
}

func TestASwappedDirectoryNeverLeaksAHiddenFile(t *testing.T) {
	visible, hidden := contested(t)
	write(t, filepath.Join(hidden, "config"), "secret")
	opened := 0
	for end := time.Now().Add(raceLength); time.Now().Before(end); {
		source, err := localDisk().Source(t.Context(), filepath.Join(visible, "config"))
		if err != nil {
			continue
		}
		opened++
		read, _ := io.ReadAll(source)
		_ = source.Close()
		if string(read) == "secret" || strings.Contains(source.Path(), ".ssh") {
			t.Fatalf("Source() = %q holding %q after %d openings, want never the hidden file", source.Path(), read, opened)
		}
	}
	if opened == 0 {
		t.Error("the file was never opened: expected the visible one now and then")
	}
}

func TestASwappedDirectoryNeverTakesADownloadIntoAHiddenOne(t *testing.T) {
	visible, hidden := contested(t)
	for end := time.Now().Add(raceLength); time.Now().Before(end); {
		destination, err := localDisk().Destination(t.Context(), filepath.Join(visible, "out"))
		if err != nil {
			continue
		}
		if destination.Prepare(0o600) == nil {
			_ = destination.Commit()
		}
		_ = destination.Close()
		if written := names(t, hidden); len(written) != 0 {
			t.Fatalf("files in the hidden directory = %q, want none", written)
		}
	}
}
