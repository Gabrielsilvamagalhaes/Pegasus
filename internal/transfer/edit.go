package transfer

import (
	"bytes"
	"context"
	"io/fs"
)

// createdMode is what a file gets that an edit creates.
const createdMode fs.FileMode = 0o644

// OpenEdit prepares to replace a file of a server with another text of it. rewrite gets
// the file as it is, with up to limit bytes of content, and returns the new content. Its
// error is returned as it is.
//
//	plan, err := transfer.OpenEdit(ctx, "/srv/app.conf", remote, 2<<20, func(before transfer.Snapshot) ([]byte, error) {
//		return bytes.ReplaceAll(before.Content, old, replacement), nil
//	})
func OpenEdit(
	ctx context.Context, remotePath string, remote Files, limit int64, rewrite func(Snapshot) ([]byte, error),
) (*Plan, error) {
	destination, err := remote.Destination(ctx, remotePath)
	if err != nil {
		return nil, &PathError{Err: err}
	}
	plan := &Plan{Request: Request{Direction: Edit, RemotePath: remotePath}, Destination: destination}
	before, err := plan.Before(ctx, limit)
	if err != nil {
		return nil, &PathError{Err: err}
	}
	content, err := rewrite(before)
	if err != nil {
		return nil, err
	}
	plan.Source = &editedContent{Reader: bytes.NewReader(content), content: content, path: destination.Path()}
	return plan, nil
}

// editedContent is the Source of an edit. It is in memory, so it cannot change.
type editedContent struct {
	*bytes.Reader
	content []byte
	path    string
}

func (e *editedContent) Path() string      { return e.path }
func (e *editedContent) Size() int64       { return int64(len(e.content)) }
func (e *editedContent) Mode() fs.FileMode { return createdMode }
func (e *editedContent) Verify() error     { return nil }
func (e *editedContent) Close() error      { return nil }

func (e *editedContent) Snapshot(_ context.Context, limit int64) (Snapshot, error) {
	seen := Snapshot{Exists: true, Size: e.Size(), Mode: createdMode}
	if seen.Size <= limit {
		seen.Content = e.content
	}
	return seen, nil
}
