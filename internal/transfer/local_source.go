package transfer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"syscall"
)

// LocalDisk opens files of this computer, within its PathRules. It follows no
// symbolic link, and the paths it tells come from what it opened.
//
//	local := transfer.NewLocalDisk(rules)
type LocalDisk struct {
	rules PathRules
	// opened runs between opening a path and asking where it is. Tests swap
	// directories there.
	opened func()
}

// NewLocalDisk returns the files of this computer that rules allow.
//
//	local := transfer.NewLocalDisk(transfer.NewPathRules(home))
func NewLocalDisk(rules PathRules) LocalDisk { return LocalDisk{rules: rules, opened: func() {}} }

// open returns what is at path and where the kernel says that is.
func (d LocalDisk) open(path string, flags int) (*os.File, string, error) {
	file, err := openPlain(path, flags)
	if err != nil {
		return nil, "", err
	}
	d.opened()
	real, err := pathOf(file)
	if err != nil {
		return nil, "", errors.Join(err, file.Close())
	}
	return file, real, nil
}

// checkReal applies the rules to where an open file is. The agent is not told
// where that is, so the error is not ErrProtected.
func (d LocalDisk) checkReal(path string) error {
	if d.rules.Check(path) != nil {
		return fmt.Errorf("%w: it leads where no agent may", ErrUnusable)
	}
	return nil
}

type localSource struct {
	file      *os.File
	path      string
	info      fs.FileInfo
	digest    []byte
	read      hash.Hash
	isStarted bool
}

// Source implements Files. The digest of the content is taken now, so that
// Verify can tell whether what was copied is what was there when asked about.
//
//	source, err := local.Source(ctx, "/home/u/report.txt")
func (d LocalDisk) Source(ctx context.Context, path string) (Source, error) {
	if err := d.rules.Check(path); err != nil {
		return nil, err
	}
	// O_NONBLOCK keeps a FIFO from blocking before it is refused.
	file, real, err := d.open(path, os.O_RDONLY|syscall.O_NONBLOCK)
	if err != nil {
		return nil, err
	}
	source := &localSource{file: file, path: real, read: sha256.New()}
	if err = d.checkReal(real); err == nil {
		err = source.inspect(ctx)
	}
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return source, nil
}

// inspect looks at the open file, not at the path.
func (s *localSource) inspect(ctx context.Context) error {
	info, err := s.file.Stat()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	s.info = info
	if err := checkKind(info.Mode()); err != nil {
		return err
	}
	// A second name could be the one of a key, which the path would not show.
	if status, ok := info.Sys().(*syscall.Stat_t); ok && status.Nlink > 1 {
		return fmt.Errorf("%w: %w: %d hard links: expected one", ErrUnusable, ErrHardLinks, status.Nlink)
	}
	if err := checkSize(info.Size()); err != nil {
		return err
	}
	return s.takeDigest(ctx)
}

func (s *localSource) takeDigest(ctx context.Context) error {
	digest := sha256.New()
	reader := io.LimitReader(&contextReader{ctx: ctx, source: s.file}, MaxFileBytes+1)
	if _, err := io.Copy(digest, reader); err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	s.digest = digest.Sum(nil)
	_, err := s.file.Seek(0, io.SeekStart)
	return err
}

// Read gives nothing away when the file was moved since the user was asked: a
// hidden directory that was renamed for a moment is hidden again by then.
func (s *localSource) Read(buffer []byte) (int, error) {
	if !s.isStarted {
		if err := checkStillAt(s.file, s.path); err != nil {
			return 0, err
		}
		s.isStarted = true
	}
	count, err := s.file.Read(buffer)
	s.read.Write(buffer[:count])
	return count, err
}

func (s *localSource) Verify() error {
	if !bytes.Equal(s.read.Sum(nil), s.digest) {
		return fmt.Errorf("%w: %q: expected the content it had when opened", ErrChanged, s.path)
	}
	return nil
}

func (s *localSource) Path() string      { return s.path }
func (s *localSource) Size() int64       { return s.info.Size() }
func (s *localSource) Mode() fs.FileMode { return s.info.Mode() }
func (s *localSource) Close() error      { return s.file.Close() }
