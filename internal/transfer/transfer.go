// Package transfer copies single files between this computer and the server of
// a session. Both ends are opened before anything is copied, so that what the
// user is asked about is what gets copied: the source is read from the file
// that was opened, and the destination is replaced only if it was said to be.
package transfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
)

// MaxFileBytes is the largest file that is copied.
const MaxFileBytes = 100 << 20

// copyBuffer is large enough for SFTP to send several requests at once, and is
// all the memory a copy needs, whatever the size of the file.
const copyBuffer = 256 << 10

// Reasons a transfer is refused or fails that callers branch on with errors.Is.
var (
	// ErrInvalidPath means that the path is not absolute and plain.
	ErrInvalidPath = errors.New("invalid path")
	// ErrProtected means that no agent may read or write the local path.
	ErrProtected = errors.New("path is off limits to an agent")
	// ErrUnusable means that the path names nothing that can be copied.
	ErrUnusable = errors.New("path cannot be used")
	// ErrDirectory means that the path is a directory.
	ErrDirectory = errors.New("path is a directory: only single files are supported")
	// ErrTooLarge means that the file is larger than MaxFileBytes.
	ErrTooLarge = errors.New("file is too large")
	// ErrChanged means that a file is not what it was when it was opened.
	ErrChanged = errors.New("file changed since it was opened")
	// ErrCommit means that putting the written file in place failed, which over
	// a lost connection may have happened all the same.
	ErrCommit = errors.New("could not put the file in place")
)

// PathError says on which side Open failed.
//
//	var failed *transfer.PathError
//	if errors.As(err, &failed) && failed.Local { explainLocalPath() }
type PathError struct {
	Local bool
	Err   error
}

// Error implements error.
func (e *PathError) Error() string {
	side := "remote"
	if e.Local {
		side = "local"
	}
	return fmt.Sprintf("open the %s end: %v", side, e.Err)
}

// Unwrap returns the reason.
func (e *PathError) Unwrap() error { return e.Err }

// Direction is which way a file goes.
//
//	request := transfer.Request{Direction: transfer.Upload}
type Direction string

// The directions.
const (
	Upload   Direction = "upload"
	Download Direction = "download"
)

// Source is a file that is open for reading.
//
//	source, err := files.Source(ctx, "/tmp/report.txt")
type Source interface {
	io.Reader
	// Path is where the file really is, as the user should read it.
	Path() string
	Size() int64
	Mode() fs.FileMode
	// Verify fails with ErrChanged when what was read is not the file that was
	// opened. Call it after reading everything.
	Verify() error
	Close() error
}

// Destination is where a file is to be written. Nothing is created before
// Prepare, and Close removes what Commit did not put in place.
//
//	destination, err := files.Destination(ctx, "/tmp/report.txt")
type Destination interface {
	io.Writer
	Path() string
	// Exists tells whether there is a file that would be replaced.
	Exists() bool
	// Prepare creates the file that is written to, beside the destination. mode
	// is the one of the source.
	Prepare(mode fs.FileMode) error
	// Commit puts the written file in place. It replaces a file only when Exists.
	Commit() error
	Close() error
}

// Files opens files on one side of a transfer. NewLocalDisk and NewSFTP return
// the two.
//
//	var files transfer.Files = transfer.NewLocalDisk(rules)
type Files interface {
	Source(ctx context.Context, path string) (Source, error)
	Destination(ctx context.Context, path string) (Destination, error)
}

// Request is what an agent asks to copy.
//
//	transfer.Request{Direction: transfer.Upload, LocalPath: "/tmp/a", RemotePath: "/tmp/b"}
type Request struct {
	Direction  Direction
	LocalPath  string
	RemotePath string
}

// Plan is a transfer with both ends open, ready to be asked about and run.
//
//	plan, err := transfer.Open(ctx, request, local, remote)
//	defer plan.Close()
type Plan struct {
	Request
	Source      Source
	Destination Destination
}

// Open opens the source of request and looks at its destination. The local
// side is opened first when it is the source, and nothing is written.
//
//	plan, err := transfer.Open(ctx, request, local, remote)
func Open(ctx context.Context, request Request, local, remote Files) (*Plan, error) {
	from, fromPath, to, toPath := local, request.LocalPath, remote, request.RemotePath
	if request.Direction == Download {
		from, fromPath, to, toPath = remote, request.RemotePath, local, request.LocalPath
	}
	source, err := from.Source(ctx, fromPath)
	if err != nil {
		return nil, &PathError{Local: request.Direction == Upload, Err: err}
	}
	destination, err := to.Destination(ctx, toPath)
	if err != nil {
		_ = source.Close()
		return nil, &PathError{Local: request.Direction == Download, Err: err}
	}
	return &Plan{Request: request, Source: source, Destination: destination}, nil
}

// Run copies the file and returns how many bytes it has. On any failure,
// including the end of ctx, the destination stays as it was.
//
//	written, err := plan.Run(ctx)
func (p *Plan) Run(ctx context.Context) (int64, error) {
	if err := p.Destination.Prepare(p.Source.Mode()); err != nil {
		return 0, fmt.Errorf("prepare the destination: %w", err)
	}
	written, err := p.copy(ctx)
	if err != nil {
		return 0, errors.Join(err, p.Destination.Close())
	}
	if err := p.Destination.Commit(); err != nil {
		return 0, errors.Join(fmt.Errorf("%w: %w", ErrCommit, err), p.Destination.Close())
	}
	return written, nil
}

// copy reads one byte more than the approved size, to see a file that grew.
func (p *Plan) copy(ctx context.Context) (int64, error) {
	reader := io.LimitReader(contextReader{ctx: ctx, source: p.Source}, p.Source.Size()+1)
	// The struct hides ReadFrom, which would bypass the buffer and its bound.
	writer := struct{ io.Writer }{p.Destination}
	written, err := io.CopyBuffer(writer, reader, make([]byte, copyBuffer))
	if err != nil {
		return 0, fmt.Errorf("copy the file: %w", err)
	}
	if written != p.Source.Size() {
		return 0, fmt.Errorf("%w: copied %d bytes: expected %d", ErrChanged, written, p.Source.Size())
	}
	if err := p.Source.Verify(); err != nil {
		return 0, err
	}
	return written, ctx.Err()
}

// Close releases both ends and removes what was not committed.
//
//	defer plan.Close()
func (p *Plan) Close() error {
	return errors.Join(p.Destination.Close(), p.Source.Close())
}

type contextReader struct {
	ctx    context.Context
	source io.Reader
}

func (r contextReader) Read(buffer []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.source.Read(buffer)
}

// checkSize is for both sides, before anything is read.
func checkSize(size int64) error {
	if size > MaxFileBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrTooLarge, size, MaxFileBytes)
	}
	return nil
}

// checkKind accepts regular files only.
func checkKind(mode fs.FileMode) error {
	if mode.IsDir() {
		return ErrDirectory
	}
	if !mode.IsRegular() {
		return fmt.Errorf("%w: %v: expected a regular file", ErrUnusable, mode.Type())
	}
	return nil
}
