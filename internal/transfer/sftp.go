package transfer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// SFTP opens files of the server over one SFTP channel.
//
//	remote := transfer.NewSFTP(ctx, client)
//	defer remote.Close()
type SFTP struct {
	client *sftpchannel.Client
	done   func()
}

// NewSFTP returns the files that client reaches, and owns client. Its requests take
// no context, so the channel is cut a grace after ctx ends.
//
//	remote := transfer.NewSFTP(ctx, client)
func NewSFTP(ctx context.Context, client *sftpchannel.Client) *SFTP {
	return &SFTP{client: client, done: client.Guard(ctx)}
}

// Close ends the channel. Call it once.
//
//	err := remote.Close()
func (s *SFTP) Close() error {
	s.done()
	return s.client.Close()
}

type sftpSource struct {
	file   *sftpchannel.File
	path   string
	opened os.FileInfo
}

// Source implements Files. The path that is shown and opened is the one the
// server resolves remotePath to, and the file is copied from the handle that was
// opened before the question.
//
//	source, err := remote.Source(ctx, "/var/log/app.log")
func (s *SFTP) Source(_ context.Context, remotePath string) (Source, error) {
	real, err := s.resolve(remotePath)
	if err != nil {
		return nil, err
	}
	if err := s.checkFile(real); err != nil {
		return nil, err
	}
	file, err := s.client.Open(real)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	source := &sftpSource{file: file, path: real}
	if err = source.inspect(); err == nil {
		err = s.checkLeadsTo(remotePath, real)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return source, nil
}

// checkFile looks before opening, because opening a FIFO blocks the server.
func (s *SFTP) checkFile(real string) error {
	info, err := s.client.Lstat(real)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	return checkKind(info.Mode())
}

// inspect looks again at the open file: what is at the path may have changed
// since checkFile.
func (s *sftpSource) inspect() error {
	info, err := s.file.Stat()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	s.opened = info
	return errors.Join(checkKind(info.Mode()), checkSize(info.Size()))
}

func (s *sftpSource) Read(buffer []byte) (int, error) { return s.file.Read(buffer) }

// Verify compares size and time, which is all SFTP tells without reading twice.
func (s *sftpSource) Verify() error {
	info, err := s.file.Stat()
	if err != nil {
		return fmt.Errorf("look at %q again: %w", s.path, err)
	}
	if info.Size() != s.opened.Size() || !info.ModTime().Equal(s.opened.ModTime()) {
		return fmt.Errorf("%w: %q: expected %d bytes, unmodified", ErrChanged, s.path, s.opened.Size())
	}
	return nil
}

func (s *sftpSource) Path() string      { return s.path }
func (s *sftpSource) Size() int64       { return s.opened.Size() }
func (s *sftpSource) Mode() fs.FileMode { return s.opened.Mode() }
func (s *sftpSource) Close() error      { return s.file.Close() }
