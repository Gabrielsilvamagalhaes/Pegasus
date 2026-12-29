package files

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// remoteSource reads a file of the server up to the size it had at first, so that a log
// that grows can be copied.
type remoteSource struct {
	io.Reader
	file *sftpchannel.File
	path string
	info fs.FileInfo
	size int64
}

func openRemoteSource(ctx context.Context, server *sftpchannel.Client, target string) (*remoteSource, error) {
	info, err := server.Stat(target)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, failed("not_a_file", target, ErrNotAFile)
	}
	file, err := server.Open(target)
	if err != nil {
		return nil, err
	}
	source := &remoteSource{file: file, path: target, info: info, size: max(info.Size(), 0)}
	source.Reader = io.LimitReader(file, source.size)
	if source.size == 0 {
		err = source.readUnsized(ctx)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return source, nil
}

// readUnsized is for the files of /proc, which say that they are empty and are not.
func (s *remoteSource) readUnsized(ctx context.Context) error {
	content, err := readAll(ctx, s.file, firstRead)
	if err != nil {
		return err
	}
	if len(content) > MaxTextBytes {
		return tooLarge(s.path, int64(len(content)))
	}
	s.Reader, s.size = bytes.NewReader(content), int64(len(content))
	return nil
}

func (s *remoteSource) Path() string      { return s.path }
func (s *remoteSource) Size() int64       { return s.size }
func (s *remoteSource) Mode() fs.FileMode { return s.info.Mode() }
func (s *remoteSource) Close() error      { return s.file.Close() }

// Verify takes a file that only grew for a log that was written to.
func (s *remoteSource) Verify() error {
	now, err := s.file.Stat()
	if err != nil {
		return err
	}
	if now.Size() > s.info.Size() || now.ModTime().Equal(s.info.ModTime()) {
		return nil
	}
	return fmt.Errorf("%w: %q: expected %d bytes, unmodified", transfer.ErrChanged, s.path, s.size)
}

// localSource reads a file of this computer that the user picked.
type localSource struct {
	file *os.File
	info fs.FileInfo
}

func openLocalSource(picked string) (*localSource, error) {
	// O_NONBLOCK keeps a pipe from blocking before it is refused.
	file, err := os.OpenFile(picked, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, (&localFailure{path: picked, cause: err}).explain()
	}
	info, err := file.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = ErrNotAFile
	}
	if err != nil {
		_ = file.Close()
		return nil, (&localFailure{path: picked, cause: err}).explain()
	}
	return &localSource{file: file, info: info}, nil
}

func (s *localSource) Read(buffer []byte) (int, error) {
	count, err := s.file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		err = &localFailure{path: s.Path(), cause: err}
	}
	return count, err
}

func (s *localSource) Path() string      { return s.file.Name() }
func (s *localSource) Size() int64       { return s.info.Size() }
func (s *localSource) Mode() fs.FileMode { return s.info.Mode() }
func (s *localSource) Close() error      { return s.file.Close() }

func (s *localSource) Verify() error {
	now, err := s.file.Stat()
	if err != nil {
		return &localFailure{path: s.Path(), cause: err}
	}
	if now.Size() != s.info.Size() || !now.ModTime().Equal(s.info.ModTime()) {
		return fmt.Errorf("%w: %q: expected %d bytes, unmodified", transfer.ErrChanged, s.Path(), s.info.Size())
	}
	return nil
}

// localDestination tells the errors of this computer from those of the server.
type localDestination struct{ transfer.Destination }

// openLocalDestination follows links first: transfer follows none, and here it is the
// user who chose the path.
func openLocalDestination(ctx context.Context, chosen string) (transfer.Destination, error) {
	real, err := filepath.EvalSymlinks(chosen)
	if errors.Is(err, fs.ErrNotExist) {
		real, err = filepath.EvalSymlinks(filepath.Dir(chosen))
		real = filepath.Join(real, filepath.Base(chosen))
	}
	if err != nil {
		return nil, (&localFailure{path: chosen, cause: err}).explain()
	}
	destination, err := transfer.NewLocalDisk(transfer.ChosenByUser()).Destination(ctx, real)
	if err != nil {
		return nil, (&localFailure{path: chosen, cause: err}).explain()
	}
	return localDestination{Destination: destination}, nil
}

func (l localDestination) tag(err error) error {
	if err == nil {
		return nil
	}
	return &localFailure{path: l.Path(), cause: err}
}

func (l localDestination) Prepare(mode fs.FileMode) error { return l.tag(l.Destination.Prepare(mode)) }
func (l localDestination) Commit() error                  { return l.tag(l.Destination.Commit()) }

func (l localDestination) Write(data []byte) (int, error) {
	count, err := l.Destination.Write(data)
	return count, l.tag(err)
}
