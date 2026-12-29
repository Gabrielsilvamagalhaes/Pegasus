package files_test

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

// copyRecord keeps what copies told, and the end of the last one.
type copyRecord struct {
	mutex sync.Mutex
	all   []files.CopyStatus
	ended chan files.CopyStatus
}

func (r *copyRecord) note(status files.CopyStatus) {
	r.mutex.Lock()
	r.all = append(r.all, status)
	r.mutex.Unlock()
	if status.State != files.CopyRunning {
		r.ended <- status
	}
}

func startCopies(t *testing.T, onRequest requestHook) (*files.Copies, *copyRecord) {
	t.Helper()
	record := &copyRecord{ended: make(chan files.CopyStatus, 8)}
	copies := files.NewCopies(&FakeChannels{test: t, onRequest: onRequest}, record.note)
	t.Cleanup(copies.Close)
	return copies, record
}

func TestADownloadReplacesTheChosenFile(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	content := strings.Repeat("0123456789", 100_000)
	source := write(t, filepath.Join(remote, "log"), content)
	target := write(t, filepath.Join(local, "copy"), "old")
	must(t, os.Symlink("copy", filepath.Join(local, "link")))
	copies, record := startCopies(t, nil)
	id, err := copies.Download(sessionID, source, filepath.Join(local, "link"))
	must(t, err)
	end := <-record.ended
	if end.ID != id || end.State != files.CopyDone || end.Bytes != int64(len(content)) || end.Done != 1 {
		t.Errorf("the end = %+v, want all bytes of one file", end)
	}
	expectContent(t, target, content)
	expectNames(t, local, "copy", "link")
}

func TestAnUploadReplacesOnlyWhatTheUserAgreedTo(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	first, second := write(t, filepath.Join(local, "a"), "new a"), write(t, filepath.Join(local, "b"), "new b")
	write(t, filepath.Join(remote, "a"), "old a")
	write(t, filepath.Join(remote, "b"), "old b")
	copies, record := startCopies(t, nil)
	_, err := copies.Upload(sessionID, remote, []files.Pick{{Path: first, Replaces: true}, {Path: second}})
	must(t, err)
	end := <-record.ended
	if end.State != files.CopyFailed || end.Done != 1 || end.Total != 2 || end.Name != "b" {
		t.Errorf("the end = %+v, want the second file refused", end)
	}
	expectCode(t, end.Failure, "exists")
	expectContent(t, filepath.Join(remote, "a"), "new a")
	expectContent(t, filepath.Join(remote, "b"), "old b")
	expectNames(t, remote, "a", "b")
}

func TestACancelledCopyLeavesNothing(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	source := write(t, filepath.Join(local, "a"), strings.Repeat("x", 1<<20))
	writing, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	copies, record := startCopies(t, func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Write {
			once.Do(func() { close(writing); <-release })
		}
		return nil
	})
	id, err := copies.Upload(sessionID, remote, []files.Pick{{Path: source}})
	must(t, err)
	<-writing
	copies.Cancel(id)
	close(release)
	if end := <-record.ended; end.State != files.CopyCancelled {
		t.Errorf("the end = %+v, want it cancelled", end)
	}
	expectNames(t, remote)
}

func TestACopyThatFailsNamesTheSideThatFailed(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	source := write(t, filepath.Join(remote, "a"), "abc")
	must(t, syscall.Mkfifo(filepath.Join(local, "pipe"), 0o600))
	copies, record := startCopies(t, nil)
	_, err := copies.Download(sessionID, source, filepath.Join(local, "none", "a"))
	must(t, err)
	if params := expectCode(t, (<-record.ended).Failure, "local"); params["reason"] != "no such file or directory" {
		t.Errorf("params = %v, want the reason of the system", params)
	}
	_, err = copies.Download(sessionID, filepath.Join(remote, "none"), filepath.Join(local, "a"))
	must(t, err)
	expectCode(t, (<-record.ended).Failure, "not_found")
	_, err = copies.Upload(sessionID, remote, []files.Pick{{Path: filepath.Join(local, "pipe")}})
	must(t, err)
	expectCode(t, (<-record.ended).Failure, "local")
	expectNames(t, local, "pipe")
	_, err = copies.Download(sessionID, "relative", filepath.Join(local, "a"))
	expectCode(t, err, "invalid_name")
	_, err = copies.Upload(sessionID, "relative", nil)
	expectCode(t, err, "invalid_name")
}

func TestAFileOfProcIsDownloadedWhole(t *testing.T) {
	target := filepath.Join(t.TempDir(), "version")
	copies, record := startCopies(t, nil)
	_, err := copies.Download(sessionID, "/proc/version", target)
	must(t, err)
	if end := <-record.ended; end.State != files.CopyDone || end.Size == 0 {
		t.Errorf("the end = %+v, want the content that has no size", end)
	}
	want, err := os.ReadFile("/proc/version")
	must(t, err)
	expectContent(t, target, string(want))
}

func TestALogThatGrowsIsCopiedToWhereItWas(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	source := write(t, filepath.Join(remote, "log"), "abc")
	var once sync.Once
	copies, record := startCopies(t, func(kind sftpchanneltest.Request, _ string) error {
		if kind == sftpchanneltest.Read {
			once.Do(func() { _ = os.WriteFile(source, []byte("abcdef"), 0o600) })
		}
		return nil
	})
	_, err := copies.Download(sessionID, source, filepath.Join(local, "log"))
	must(t, err)
	if end := <-record.ended; end.State != files.CopyDone {
		t.Errorf("the end = %+v, want it done", end)
	}
	expectContent(t, filepath.Join(local, "log"), "abc")
}
