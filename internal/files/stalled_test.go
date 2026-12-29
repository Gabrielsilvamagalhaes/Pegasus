package files_test

import (
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

// holdUp has the server stop answering at the first request of a kind, until released.
func holdUp(held sftpchanneltest.Request) (hook requestHook, release func()) {
	released := make(chan struct{})
	return func(kind sftpchanneltest.Request, _ string) error {
		if kind == held {
			<-released
		}
		return nil
	}, func() { close(released) }
}

func TestAServerThatStopsAnsweringHoldsNobodyUp(t *testing.T) {
	folder := t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		hook, release := holdUp(sftpchanneltest.OpenDir)
		defer release()
		browser := browse(t, hook)
		start := time.Now()
		_, err := browser.List(t.Context(), sessionID, folder)
		expectCode(t, err, "no_answer")
		if took := time.Since(start); took > time.Minute {
			t.Errorf("List() took %v, want an end within a minute", took)
		}
	})
}

func TestACopyWithoutAByteForAWhileEnds(t *testing.T) {
	remote, local := t.TempDir(), t.TempDir()
	source := write(t, filepath.Join(remote, "a"), "abc")
	synctest.Test(t, func(t *testing.T) {
		hook, release := holdUp(sftpchanneltest.Read)
		defer release()
		copies, record := startCopies(t, hook)
		_, err := copies.Download(sessionID, source, filepath.Join(local, "a"))
		must(t, err)
		end := <-record.ended
		if end.State != files.CopyFailed {
			t.Fatalf("the end = %+v, want it failed", end)
		}
		expectCode(t, end.Failure, "no_answer")
	})
	expectNames(t, local)
}
