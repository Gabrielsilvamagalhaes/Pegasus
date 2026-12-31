// Package transfer copies files and folders between this computer and the server of
// a session. A folder is a list of files that are copied one by one (issue #36). Both ends are opened before anything is copied, so that what the
// user is asked about is what gets copied: the source is read from the file
// that was opened, and the destination is replaced only if it was said to be.
//
// On this computer the kernel guarantees that: no symbolic link is followed, and
// everything happens relative to what was opened. On the server SFTP only takes
// paths, and the server can lie. Its paths are resolved before the question and
// checked again right before the file is put in place, but a server, or a user
// of it, that swaps a directory in the last instant cannot be ruled out.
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

// Reasons a transfer is refused or fails that callers branch on with errors.Is.
var (
	// ErrInvalidPath means that the path is not absolute and plain.
	ErrInvalidPath = errors.New("invalid path")
	// ErrProtected means that no agent may read or write the local path.
	ErrProtected = errors.New("path is off limits to an agent")
	// ErrUnusable means that the path names nothing that can be copied.
	ErrUnusable = errors.New("path cannot be used")
	// ErrDirectory means that the path is a directory. OpenFolder copies one.
	ErrDirectory = errors.New("path is a directory")
	// ErrSymlink means that some part of the path is a symbolic link. None is
	// followed: it could lead somewhere else by the time the file is copied.
	ErrSymlink = errors.New("path goes through a symbolic link")
	// ErrTooLarge means that the file is larger than MaxFileBytes.
	ErrTooLarge = errors.New("file is too large")
	// ErrChanged means that a file is not what it was when it was opened.
	ErrChanged = errors.New("file changed since it was opened")
	// ErrOwner means that the new file would belong to someone else than the one it
	// replaces, whom that could lock out.
	ErrOwner = errors.New("the file belongs to another user or group, which cannot be kept")
	// ErrCommit means that putting the written file in place failed in a way that
	// does not tell whether it is there, as over a lost connection.
	ErrCommit = errors.New("the file may or may not be in place")
	// ErrPartLeft means that the destination was not written, and that the
	// partial file beside it could not be removed.
	ErrPartLeft = errors.New("the partial file could not be removed")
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
	// Edit writes a text of the agent, which is no file of this computer.
	Edit Direction = "edit"
)

// ToServer tells whether the file is written on the server.
//
//	if plan.Direction.ToServer() { keepTheEarlierVersion() }
func (d Direction) ToServer() bool { return d != Download }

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
	// Path is where the file really goes, as the user should read it.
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
	// Confirm, when set, is the last word before the written file is put in place. An
	// error of it removes the partial file.
	Confirm func(ctx context.Context) error
	// OnRead, when set, hears of every read of the source.
	OnRead func(bytes int)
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

// Close releases both ends and removes what was not committed.
//
//	defer plan.Close()
func (p *Plan) Close() error {
	return errors.Join(p.Destination.Close(), p.Source.Close())
}

// checkSize is for both sides, before anything is read. The size is whatever a
// server says, so it can be negative.
func checkSize(size int64) error {
	if size < 0 {
		return fmt.Errorf("%w: %d bytes: expected 0 or more", ErrUnusable, size)
	}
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
	if mode&fs.ModeSymlink != 0 {
		return ErrSymlink
	}
	if !mode.IsRegular() {
		return fmt.Errorf("%w: %v: expected a regular file", ErrUnusable, mode.Type())
	}
	return nil
}
