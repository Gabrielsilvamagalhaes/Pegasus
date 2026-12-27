package transfer_test

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/pkg/sftp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// serveSFTP answers over a pipe with the files of this computer, so that paths
// of a temporary directory stand for those of a server.
func serveSFTP(t *testing.T) *transfer.SFTP {
	t.Helper()
	near, far := net.Pipe()
	server, err := sftp.NewServer(far)
	must(t, err)
	served := make(chan struct{})
	go func() {
		defer close(served)
		_ = server.Serve()
		_ = server.Close()
	}()
	remote, err := transfer.NewSFTP(t.Context(), near)
	must(t, err)
	t.Cleanup(func() {
		_ = remote.Close()
		_ = far.Close()
		<-served
	})
	return remote
}

func TestSFTPRefusesAllButPlainFiles(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	path := func(name string) string { return filepath.Join(directory, name) }
	must(t, os.Symlink(directory, path("to-directory")))
	must(t, os.Symlink("/dev/null", path("to-device")))
	must(t, syscall.Mkfifo(path("fifo"), 0o600))
	must(t, os.Truncate(write(t, path("large"), ""), transfer.MaxFileBytes+1))
	sources := map[string]error{
		directory: transfer.ErrDirectory, path("to-directory"): transfer.ErrDirectory,
		path("fifo"): transfer.ErrUnusable, path("to-device"): transfer.ErrUnusable,
		"/proc/version": transfer.ErrUnusable, path("large"): transfer.ErrTooLarge,
		"relative": transfer.ErrInvalidPath,
	}
	for asked, want := range sources {
		if _, err := remote.Source(t.Context(), asked); !errors.Is(err, want) {
			t.Errorf("Source(%q) error = %v, want %v", asked, err, want)
		}
	}
	for asked, want := range map[string]error{
		directory: transfer.ErrDirectory, path("fifo"): transfer.ErrUnusable,
		path("to-device"): transfer.ErrUnusable, "/dev/new": transfer.ErrUnusable,
	} {
		if _, err := remote.Destination(t.Context(), asked); !errors.Is(err, want) {
			t.Errorf("Destination(%q) error = %v, want %v", asked, err, want)
		}
	}
}

func TestSFTPCopiesAndReplaces(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	from := write(t, filepath.Join(directory, "from"), "over the wire")
	to := filepath.Join(directory, "to")
	for _, replaces := range []bool{false, true} {
		plan, err := transfer.Open(t.Context(),
			transfer.Request{Direction: transfer.Upload, LocalPath: from, RemotePath: to}, localDisk(), remote)
		must(t, err)
		if plan.Destination.Exists() != replaces {
			t.Errorf("Exists() = %t, want %t", plan.Destination.Exists(), replaces)
		}
		written, err := plan.Run(t.Context())
		must(t, errors.Join(err, plan.Close()))
		if written != 13 || content(t, to) != "over the wire" {
			t.Errorf("Run() = %d, content %q", written, content(t, to))
		}
	}
	if left := names(t, directory); len(left) != 2 {
		t.Errorf("files = %q, want no part left", left)
	}
}

func TestSFTPDoesNotReplaceAFileThatAppeared(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	path := filepath.Join(directory, "to")
	destination, err := remote.Destination(t.Context(), path)
	must(t, err)
	must(t, destination.Prepare(0o644))
	_, err = io.WriteString(destination, "mine")
	must(t, err)
	write(t, path, "theirs")
	if err := destination.Commit(); err == nil || content(t, path) != "theirs" {
		t.Errorf("Commit() = %v, content %q; want it refused", err, content(t, path))
	}
	must(t, destination.Close())
	if left := names(t, directory); len(left) != 1 {
		t.Errorf("files = %q, want no part left", left)
	}
}

// cancellingSource cancels the transfer at its first read, as the panic button
// or a client that leaves does.
type cancellingSource struct {
	transfer.Source
	cancel context.CancelFunc
}

func (s cancellingSource) Read(buffer []byte) (int, error) {
	defer s.cancel()
	return s.Source.Read(buffer[:1])
}

func TestACancelledCopyLeavesNoPart(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	from := write(t, filepath.Join(directory, "from"), "some content")
	for _, direction := range []transfer.Direction{transfer.Upload, transfer.Download} {
		request := transfer.Request{Direction: direction, LocalPath: from, RemotePath: filepath.Join(directory, "to")}
		if direction == transfer.Download {
			request.LocalPath, request.RemotePath = request.RemotePath, request.LocalPath
		}
		plan, err := transfer.Open(t.Context(), request, localDisk(), remote)
		must(t, err)
		ctx, cancel := context.WithCancel(t.Context())
		plan.Source = cancellingSource{Source: plan.Source, cancel: cancel}
		if _, err := plan.Run(ctx); !errors.Is(err, context.Canceled) {
			t.Errorf("%s: Run() error = %v, want cancelled", direction, err)
		}
		must(t, plan.Close())
		if left := names(t, directory); len(left) != 1 {
			t.Errorf("%s: files = %q, want the source only", direction, left)
		}
	}
}

func TestSFTPNoticesASourceThatChanged(t *testing.T) {
	remote := serveSFTP(t)
	path := write(t, filepath.Join(temporary(t), "a"), "abc")
	source, err := remote.Source(t.Context(), path)
	must(t, err)
	defer func() { _ = source.Close() }()
	write(t, path, "longer than before")
	if err := source.Verify(); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Verify() = %v, want ErrChanged", err)
	}
}
