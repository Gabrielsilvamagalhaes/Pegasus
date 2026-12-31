package transfer

import (
	"context"
	"errors"
	"fmt"
	"io"
)

// copyBuffer is large enough for SFTP to send several requests at once, and is
// all the memory a copy needs, whatever the size of the file.
const copyBuffer = 256 << 10

// Run copies the file and returns how many bytes left the source, also when it
// fails: only when that is 0 was nothing transferred. The destination stays as it
// was on any failure, including the end of ctx and an error of Confirm, except with
// ErrCommit, which means that nobody knows. With ErrPartLeft there is a partial file beside it.
//
//	read, err := plan.Run(ctx)
//	if errors.Is(err, transfer.ErrCommit) { askToCheck(plan.Destination.Path()) }
func (p *Plan) Run(ctx context.Context) (int64, error) {
	if err := p.Destination.Prepare(p.Source.Mode()); err != nil {
		return 0, fmt.Errorf("prepare the destination: %w", err)
	}
	reader := &contextReader{ctx: ctx, source: p.Source, heard: p.OnRead}
	if err := p.copy(ctx, reader); err != nil {
		return reader.count, p.discard(err)
	}
	if err := p.confirm(ctx); err != nil {
		return reader.count, p.discard(err)
	}
	return reader.count, p.commit()
}

func (p *Plan) confirm(ctx context.Context) error {
	if p.Confirm == nil {
		return nil
	}
	if err := p.Confirm(ctx); err != nil {
		return fmt.Errorf("confirm the copy: %w", err)
	}
	return nil
}

func (p *Plan) discard(reason error) error {
	if err := p.Destination.Close(); err != nil {
		return errors.Join(reason, ErrPartLeft, err)
	}
	return reason
}

// commit can tell that a failure changed nothing when the partial file was still
// there to be removed.
func (p *Plan) commit() error {
	failure := p.Destination.Commit()
	if failure == nil {
		return nil
	}
	if err := p.Destination.Close(); err != nil {
		return errors.Join(ErrCommit, failure, err)
	}
	return fmt.Errorf("put the file in place: %w", failure)
}

// copy reads one byte more than the approved size, to see a file that grew.
func (p *Plan) copy(ctx context.Context, source io.Reader) error {
	reader := io.LimitReader(source, p.Source.Size()+1)
	// The struct hides ReadFrom, which would bypass the buffer and its bound.
	writer := struct{ io.Writer }{p.Destination}
	written, err := io.CopyBuffer(writer, reader, make([]byte, copyBuffer))
	if err != nil {
		return fmt.Errorf("copy the file: %w", err)
	}
	if written != p.Source.Size() {
		return fmt.Errorf("%w: copied %d bytes: expected %d", ErrChanged, written, p.Source.Size())
	}
	if err := p.Source.Verify(); err != nil {
		return err
	}
	return context.Cause(ctx)
}

// contextReader stops reading when ctx ends, and counts what it read.
type contextReader struct {
	ctx    context.Context
	source io.Reader
	count  int64
	// heard is nil when nobody wants to know.
	heard func(bytes int)
}

func (r *contextReader) Read(buffer []byte) (int, error) {
	if r.ctx.Err() != nil {
		return 0, context.Cause(r.ctx)
	}
	count, err := r.source.Read(buffer)
	r.count += int64(count)
	if r.heard != nil {
		r.heard(count)
	}
	return count, err
}
