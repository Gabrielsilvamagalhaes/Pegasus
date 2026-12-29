package transfer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

// Snapshot is a file at one end of a transfer, looked at without copying it.
//
//	before, err := plan.Before(ctx, 2<<20)
//	if before.Exists && before.Content == nil { tellThatItCannotBeCompared() }
type Snapshot struct {
	Exists     bool
	Size       int64
	Mode       fs.FileMode
	ModifiedAt time.Time
	// Content is nil when the file is over the limit or IsUnreadable.
	Content []byte
	// IsUnreadable is set for a file that the login may replace and not read.
	IsUnreadable bool
}

// snapshotSource is a source on this computer, or a text of the agent.
type snapshotSource interface {
	Snapshot(ctx context.Context, limit int64) (Snapshot, error)
}

// snapshotDestination is a destination on a server.
type snapshotDestination interface {
	Snapshot(ctx context.Context, limit int64) (Snapshot, error)
	// Written describes the file that waits to be put in place, without its content.
	Written() (Snapshot, error)
}

var errNoSnapshot = errors.New("only files that go to a server can be looked at before the copy")

// Before returns the file that the plan would replace, as it is now, with up to limit
// bytes of content. It is for plans that write on a server.
//
//	before, err := plan.Before(ctx, 2<<20)
func (p *Plan) Before(ctx context.Context, limit int64) (Snapshot, error) {
	destination, isReadable := p.Destination.(snapshotDestination)
	if !isReadable {
		return Snapshot{}, errNoSnapshot
	}
	return destination.Snapshot(ctx, limit)
}

// After returns the file that the plan would write, with up to limit bytes of content. It
// fails with ErrChanged when that is not what Run copies.
//
//	after, err := plan.After(ctx, 2<<20)
func (p *Plan) After(ctx context.Context, limit int64) (Snapshot, error) {
	source, isReadable := p.Source.(snapshotSource)
	if !isReadable {
		return Snapshot{}, errNoSnapshot
	}
	return source.Snapshot(ctx, limit)
}

// Written describes the file that Confirm is about to let through: its size, time and
// final mode.
//
//	written, err := plan.Written()
func (p *Plan) Written() (Snapshot, error) {
	destination, isReadable := p.Destination.(snapshotDestination)
	if !isReadable {
		return Snapshot{}, errNoSnapshot
	}
	return destination.Written()
}

// Snapshot does not move the place that Read is at.
func (s *localSource) Snapshot(ctx context.Context, limit int64) (Snapshot, error) {
	seen := Snapshot{Exists: true, Size: s.info.Size(), Mode: s.info.Mode(), ModifiedAt: s.info.ModTime()}
	if seen.Size > limit {
		return seen, nil
	}
	if err := checkStillAt(s.file, s.path); err != nil {
		return Snapshot{}, err
	}
	content, err := readWhole(ctx, io.NewSectionReader(s.file, 0, seen.Size+1), seen.Size)
	if err != nil {
		return Snapshot{}, err
	}
	if digest := sha256.Sum256(content); !bytes.Equal(digest[:], s.digest) {
		return Snapshot{}, fmt.Errorf("%w: %q: expected the content it had when opened", ErrChanged, s.path)
	}
	seen.Content = content
	return seen, nil
}

func (d *sftpDestination) Snapshot(ctx context.Context, limit int64) (Snapshot, error) {
	info, err := d.present()
	if info == nil || err != nil {
		return Snapshot{}, err
	}
	seen := Snapshot{Exists: true, Size: info.Size(), Mode: info.Mode(), ModifiedAt: info.ModTime()}
	if seen.Size > limit {
		return seen, nil
	}
	file, err := d.client.Open(d.path)
	if errors.Is(err, fs.ErrPermission) {
		seen.IsUnreadable = true
		return seen, nil
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	defer func() { _ = file.Close() }()
	seen.Content, err = readWhole(ctx, file, seen.Size)
	return seen, err
}

func (d *sftpDestination) Written() (Snapshot, error) {
	if d.part == nil {
		return Snapshot{}, fmt.Errorf("look at the written file: %w", os.ErrInvalid)
	}
	info, err := d.part.Stat()
	if err != nil {
		return Snapshot{}, fmt.Errorf("look at the written file: %w", err)
	}
	return Snapshot{Exists: true, Size: info.Size(), Mode: d.mode, ModifiedAt: info.ModTime()}, nil
}

// readWhole reads a file of the given size at once, which over SFTP is many requests in
// flight. It fails with ErrChanged when the file has another size.
func readWhole(ctx context.Context, file io.Reader, size int64) ([]byte, error) {
	content := make([]byte, max(size, 0)+1)
	count, err := io.ReadFull(&contextReader{ctx: ctx, source: file}, content)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("read the file: %w", err)
	}
	if int64(count) != size {
		return nil, fmt.Errorf("%w: read %d bytes: expected %d", ErrChanged, count, size)
	}
	return content[:count], nil
}
