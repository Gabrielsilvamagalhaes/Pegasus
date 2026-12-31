// Package transfertest holds the named fakes of package transfer, for tests of
// the packages that use it. None of them touches a disk or a network.
package transfertest

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"maps"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// FakeFiles is one side of a transfer in memory. It also stands for the remote
// of a session.
//
//	local := transfertest.NewFakeFiles(map[string]string{"/tmp/a": "abc"})
type FakeFiles struct {
	// SourceErr and DestinationErr fail the calls of the same name.
	SourceErr, DestinationErr error
	// PrepareErr, WriteErr, CommitErr and CloseErr fail a destination, and
	// VerifyErr a source, at the step of the same name.
	PrepareErr, WriteErr, CommitErr, CloseErr, VerifyErr error
	// LeadsTo is where paths really are, for those that are links.
	LeadsTo map[string]string
	// Grows is appended to a source after its size was taken.
	Grows string
	// Unreadable has the snapshots of destinations tell no content.
	Unreadable bool
	// OnRead, when set, runs before every read of a source, which it can hold.
	// The first read is number 1 and takes the whole content.
	OnRead func(number int)

	// Refuses are the errors of Allows, by path.
	Refuses map[string]error
	// Names are listed in every folder besides the files that are there.
	Names []string
	// FolderErr and CreateFolderErr fail the calls of the same name.
	FolderErr, CreateFolderErr error

	mutex   sync.Mutex
	content map[string]string
	created map[string]bool
}

// NewFakeFiles returns a side that holds content, by path.
//
//	files := transfertest.NewFakeFiles(nil)
func NewFakeFiles(content map[string]string) *FakeFiles {
	return &FakeFiles{content: maps.Clone(content)}
}

// Content returns what the file at path holds now.
//
//	written, exists := files.Content("/tmp/b")
func (f *FakeFiles) Content(path string) (string, bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	content, exists := f.content[path]
	return content, exists
}

// Put changes the file at path, as somebody else on that side would.
//
//	files.Put("/tmp/b", "changed meanwhile")
func (f *FakeFiles) Put(path, content string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.content == nil {
		f.content = map[string]string{}
	}
	f.content[path] = content
}

// Source implements transfer.Files.
func (f *FakeFiles) Source(_ context.Context, path string) (transfer.Source, error) {
	if f.SourceErr != nil {
		return nil, f.SourceErr
	}
	content, exists := f.Content(path)
	if !exists {
		return nil, f.refuseFolder(path)
	}
	reader := io.Reader(bytes.NewBufferString(content + f.Grows))
	return &fakeSource{files: f, content: content, reader: reader, path: f.real(path), size: int64(len(content))}, nil
}

// Destination implements transfer.Files.
func (f *FakeFiles) Destination(_ context.Context, path string) (transfer.Destination, error) {
	if f.DestinationErr != nil {
		return nil, f.DestinationErr
	}
	_, exists := f.Content(path)
	return &fakeDestination{files: f, path: f.real(path), exists: exists}, nil
}

func (f *FakeFiles) real(path string) string {
	if real, isLink := f.LeadsTo[path]; isLink {
		return real
	}
	return path
}

// Close implements transfer.RemoteFiles.
func (f *FakeFiles) Close() error { return nil }

type fakeSource struct {
	files   *FakeFiles
	content string
	reader  io.Reader
	path    string
	size    int64
	reads   int
}

// Snapshot is not a read of OnRead.
func (s *fakeSource) Snapshot(_ context.Context, limit int64) (transfer.Snapshot, error) {
	return snapshotOf(s.content, limit), nil
}

func snapshotOf(content string, limit int64) transfer.Snapshot {
	seen := transfer.Snapshot{Exists: true, Size: int64(len(content)), Mode: 0o644}
	if seen.Size <= limit {
		seen.Content = []byte(content)
	}
	return seen
}

func (s *fakeSource) Read(buffer []byte) (int, error) {
	s.reads++
	if s.files.OnRead != nil {
		s.files.OnRead(s.reads)
	}
	return s.reader.Read(buffer)
}

func (s *fakeSource) Path() string      { return s.path }
func (s *fakeSource) Size() int64       { return s.size }
func (s *fakeSource) Mode() fs.FileMode { return 0o644 }
func (s *fakeSource) Verify() error     { return s.files.VerifyErr }
func (s *fakeSource) Close() error      { return nil }

type fakeDestination struct {
	bytes.Buffer
	files  *FakeFiles
	path   string
	exists bool
}

func (d *fakeDestination) Path() string              { return d.path }
func (d *fakeDestination) Exists() bool              { return d.exists }
func (d *fakeDestination) Prepare(fs.FileMode) error { return d.files.PrepareErr }
func (d *fakeDestination) Close() error              { return d.files.CloseErr }

func (d *fakeDestination) Snapshot(_ context.Context, limit int64) (transfer.Snapshot, error) {
	content, exists := d.files.Content(d.path)
	if !exists {
		return transfer.Snapshot{}, nil
	}
	if d.files.Unreadable {
		return transfer.Snapshot{Exists: true, Size: int64(len(content)), IsUnreadable: true}, nil
	}
	return snapshotOf(content, limit), nil
}

func (d *fakeDestination) Written() (transfer.Snapshot, error) {
	return transfer.Snapshot{Exists: true, Size: int64(d.Len()), Mode: 0o644}, nil
}

func (d *fakeDestination) Write(data []byte) (int, error) {
	if d.files.WriteErr != nil {
		return 0, d.files.WriteErr
	}
	return d.Buffer.Write(data)
}

func (d *fakeDestination) Commit() error {
	if d.files.CommitErr != nil {
		return d.files.CommitErr
	}
	d.files.Put(d.path, d.String())
	return nil
}

// FakeRemotes hands out Files as the remote of every session, or fails with Err.
//
//	remotes := &transfertest.FakeRemotes{Files: transfertest.NewFakeFiles(nil)}
type FakeRemotes struct {
	Files *FakeFiles
	Err   error
	// Stuck has Open wait for the end of its context, as a server that never
	// answers does.
	Stuck bool

	mutex sync.Mutex
	ended <-chan struct{}
}

// Open implements the remotes of the transfer gate.
//
//	remote, err := remotes.Open(ctx, id)
func (f *FakeRemotes) Open(ctx context.Context, _ session.ID) (transfer.RemoteFiles, error) {
	f.mutex.Lock()
	f.ended = ctx.Done()
	f.mutex.Unlock()
	if f.Stuck {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if f.Err != nil {
		return nil, f.Err
	}
	return f.Files, nil
}

// Ended is closed when the context of the last Open ends.
//
//	<-remotes.Ended()
func (f *FakeRemotes) Ended() <-chan struct{} {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.ended
}
