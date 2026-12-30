package speechmodel_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/dictation"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/speechmodel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

var published = bytes.Repeat([]byte("speech"), 100)

func modelOf(id speechmodel.ID) speechmodel.Model {
	return speechmodel.Model{
		ID: id, Name: string(id), Engine: dictation.TranscribeCpp, FileName: string(id) + ".bin", URL: "https://huggingface.co/" + string(id),
		Size: int64(len(published)), Digest: sha256.Sum256(published),
	}
}

// FakeSource sends Content, from the byte that was asked for unless it StartsOver, and
// then ends with Err. While Hold is open the body sends nothing more.
type FakeSource struct {
	Content    []byte
	StartsOver bool
	Err        error
	Hold       chan struct{}

	mutex sync.Mutex
	Froms []int64
}

func (f *FakeSource) Open(ctx context.Context, _ speechmodel.Model, from int64) (io.ReadCloser, int64, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.Froms = append(f.Froms, from)
	if f.StartsOver {
		from = 0
	}
	ending := &fakeEnding{ctx: ctx, hold: f.Hold, err: f.Err}
	return io.NopCloser(io.MultiReader(bytes.NewReader(f.Content[from:]), ending)), from, nil
}

// fakeEnding is what comes behind the content.
type fakeEnding struct {
	ctx  context.Context
	hold chan struct{}
	err  error
}

func (f *fakeEnding) Read([]byte) (int, error) {
	if f.hold != nil {
		select {
		case <-f.hold:
		case <-f.ctx.Done():
			return 0, f.ctx.Err()
		}
	}
	if f.err != nil {
		return 0, f.err
	}
	return 0, io.EOF
}

// FakeGauge measures Time, or fails with Err.
type FakeGauge struct {
	Time time.Duration
	Err  error
}

func (f FakeGauge) PhraseTime(context.Context, dictation.VoiceModel) (time.Duration, error) {
	return f.Time, f.Err
}

// shelf is a library with everything it stands on.
type shelf struct {
	*speechmodel.Library
	t      *testing.T
	folder *speechmodel.Folder
	source *FakeSource
	path   string
	gauge  FakeGauge
}

func newShelf(t *testing.T, source *FakeSource) *shelf {
	t.Helper()
	s := &shelf{t: t, source: source, path: t.TempDir(), gauge: FakeGauge{Time: 1900 * time.Millisecond}}
	s.folder = speechmodel.NewFolder(filepath.Join(s.path, "models"))
	s.restart()
	return s
}

// restart opens the library again, as the next start of Pegasus does.
func (s *shelf) restart() {
	s.t.Helper()
	database := sqlitedb.New(filepath.Join(s.path, "a.db"), speechmodel.Migrations())
	library := speechmodel.NewLibrary(s.t.Context(), []speechmodel.Model{modelOf("one"), modelOf("two")}, speechmodel.Parts{
		Folder: s.folder, Source: s.source, Records: speechmodel.NewRecords(database), Gauge: s.gauge,
	})
	s.t.Cleanup(func() {
		library.Close()
		_ = database.Close()
	})
	s.Library = library
}

func (s *shelf) status(id speechmodel.ID) speechmodel.Status {
	s.t.Helper()
	for _, status := range s.Statuses() {
		if status.Model.ID == id {
			return status
		}
	}
	s.t.Fatalf("no model %s", id)
	return speechmodel.Status{}
}

// await waits until the model is at phase.
func (s *shelf) await(id speechmodel.ID, phase speechmodel.Phase) speechmodel.Status {
	s.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if status := s.status(id); status.Phase == phase {
			return status
		}
		time.Sleep(time.Millisecond)
	}
	s.t.Fatalf("model %s = %+v, want phase %s", id, s.status(id), phase)
	return speechmodel.Status{}
}

func (s *shelf) download(id speechmodel.ID) {
	s.t.Helper()
	if err := s.Download(id); err != nil {
		s.t.Fatalf("Download(%s) = %v", id, err)
	}
}

var errUnplugged = errors.New("unplugged")
