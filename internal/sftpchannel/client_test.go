package sftpchannel_test

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

func TestAFileIsPrivateUnlessItIsToGetTheModeOfTheServer(t *testing.T) {
	client := (&sftpchanneltest.FakeSFTPServer{}).Connect(t)
	directory := t.TempDir()
	private, open := filepath.Join(directory, "private"), filepath.Join(directory, "open")
	file, err := client.OpenFile(private, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		t.Fatal(err)
	}
	_ = file.Close()
	if err := client.CreateEmpty(open); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(private); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the part file = %v, %v; want mode 0600", info.Mode(), err)
	}
	if info, err := os.Stat(open); err != nil || info.Mode().Perm()&0o444 != 0o444 {
		t.Errorf("the new file = %v, %v; want a mode others can read with", info.Mode(), err)
	}
	if err := client.CreateEmpty(open); err == nil {
		t.Error("CreateEmpty() over a file succeeded, want an error")
	}
}

func TestCuttingTheChannelReleasesACallTheServerDoesNotAnswer(t *testing.T) {
	asked, release := make(chan struct{}, 1), make(chan struct{})
	client := (&sftpchanneltest.FakeSFTPServer{OnRequest: func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Lstat {
			asked <- struct{}{}
			<-release
		}
		return nil
	}}).Connect(t)
	t.Cleanup(func() { close(release) })
	failed := make(chan error)
	go func() {
		_, err := client.Lstat("/")
		failed <- err
	}()
	<-asked
	client.Cut()
	if err := <-failed; err == nil {
		t.Error("Lstat() succeeded, want an error")
	}
	<-client.Over()
	if !client.IsOver() {
		t.Error("IsOver() = false after the channel was cut")
	}
}

// silentStream takes what is written and never answers, not even that it closed.
type silentStream struct{ forever chan struct{} }

func (s silentStream) Read([]byte) (int, error)       { <-s.forever; return 0, io.EOF }
func (s silentStream) Write(data []byte) (int, error) { return len(data), nil }
func (silentStream) Close() error                     { return nil }

func TestStartEndsWithItsContextWhateverTheServerDoes(t *testing.T) {
	stream := silentStream{forever: make(chan struct{})}
	defer close(stream.forever)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := sftpchannel.Start(ctx, stream); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Start() error = %v, want the end of the context", err)
	}
}

func TestGuardCutsOnlyWorkThatDoesNotEnd(t *testing.T) {
	for name, isDone := range map[string]bool{"work that ends": true, "work that hangs": false} {
		synctest.Test(t, func(t *testing.T) {
			client, end := startInBubble(t)
			ctx, cancel := context.WithCancel(t.Context())
			done := client.Guard(ctx)
			cancel()
			if isDone {
				done()
			}
			time.Sleep(time.Minute)
			if client.IsOver() == isDone {
				t.Errorf("%s: over = %t, want %t", name, client.IsOver(), !isDone)
			}
			end()
		})
	}
}

// startInBubble answers the handshake and nothing else.
func startInBubble(t *testing.T) (*sftpchannel.Client, func()) {
	t.Helper()
	near, far := net.Pipe()
	go func() {
		hello := make([]byte, 9)
		_, _ = io.ReadFull(far, hello)
		_, _ = far.Write([]byte("\x00\x00\x00\x05\x02\x00\x00\x00\x03"))
		_, _ = io.Copy(io.Discard, far)
	}()
	client, err := sftpchannel.Start(t.Context(), near)
	if err != nil {
		t.Fatal(err)
	}
	return client, func() { client.Cut(); _ = client.Wait(); _ = near.Close(); _ = far.Close() }
}

func TestReadDirUpToStopsAtAFolderThatIsTooLong(t *testing.T) {
	client := (&sftpchanneltest.FakeSFTPServer{}).Connect(t)
	directory := t.TempDir()
	for _, name := range []string{"a", "b", "c"} {
		if err := os.WriteFile(filepath.Join(directory, name+strings.Repeat("x", 200)), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if entries, err := client.ReadDirUpTo(t.Context(), directory, 1<<20); err != nil || len(entries) != 3 {
		t.Errorf("ReadDirUpTo() = %d entries, %v; want 3", len(entries), err)
	}
	if _, err := client.ReadDirUpTo(t.Context(), directory, 100); !errors.Is(err, sftpchannel.ErrTooLong) {
		t.Errorf("ReadDirUpTo() error = %v, want ErrTooLong", err)
	}
	if _, err := client.ReadDirUpTo(t.Context(), directory+"/none", 1<<20); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadDirUpTo() error = %v, want fs.ErrNotExist", err)
	}
}

func TestPartNamesAreHiddenAndNew(t *testing.T) {
	first, second := sftpchannel.PartName(), sftpchannel.PartName()
	if first == second || !strings.HasPrefix(first, ".pegasus-") || !strings.HasSuffix(first, ".part") {
		t.Errorf("PartName() = %q and %q, want two hidden names", first, second)
	}
}
