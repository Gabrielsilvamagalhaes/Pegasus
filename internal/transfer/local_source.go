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
	"path/filepath"
	"syscall"
)

// LocalDisk opens files of this computer, within its PathRules.
//
//	local := transfer.NewLocalDisk(rules)
type LocalDisk struct {
	rules PathRules
}

// NewLocalDisk returns the files of this computer that rules allow.
//
//	local := transfer.NewLocalDisk(transfer.NewPathRules(home))
func NewLocalDisk(rules PathRules) LocalDisk { return LocalDisk{rules: rules} }

type localSource struct {
	file   *os.File
	path   string
	info   fs.FileInfo
	digest []byte
	read   hash.Hash
}

// Source implements Files. The digest of the content is taken now, so that
// Verify can tell whether what was copied is what was there when asked about.
//
//	source, err := local.Source(ctx, "/home/u/report.txt")
func (d LocalDisk) Source(_ context.Context, path string) (Source, error) {
	real, err := d.resolve(path)
	if err != nil {
		return nil, err
	}
	// O_NONBLOCK keeps a FIFO from blocking before it is refused.
	file, err := os.OpenFile(real, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	source := &localSource{file: file, path: real, read: sha256.New()}
	if err := source.inspect(); err != nil {
		return nil, errors.Join(err, file.Close())
	}
	return source, nil
}

// resolve follows every link and applies the rules to where the path leads.
func (d LocalDisk) resolve(path string) (string, error) {
	if err := d.rules.Check(path); err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if err := d.rules.Check(real); err != nil {
		// Not ErrProtected: that would tell the agent where a link leads.
		return "", fmt.Errorf("%w: it leads where no agent may", ErrUnusable)
	}
	return real, nil
}

// inspect looks at the open file, not at the path.
func (s *localSource) inspect() error {
	info, err := s.file.Stat()
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	s.info = info
	// A directory on the way may have become a link between resolving and opening.
	if !isStillAt(s.path, info) {
		return fmt.Errorf("%w: %q: expected the file that was opened", ErrChanged, s.path)
	}
	if err := checkKind(info.Mode()); err != nil {
		return err
	}
	// A second name could be the one of a key, which the path would not show.
	if status, ok := info.Sys().(*syscall.Stat_t); ok && status.Nlink > 1 {
		return fmt.Errorf("%w: %d hard links: expected a file with one name", ErrUnusable, status.Nlink)
	}
	if err := checkSize(info.Size()); err != nil {
		return err
	}
	return s.takeDigest()
}

// isStillAt tells whether path, without following any link, is the opened file.
func isStillAt(path string, opened fs.FileInfo) bool {
	real, err := filepath.EvalSymlinks(path)
	if err != nil || real != path {
		return false
	}
	found, err := os.Stat(path)
	return err == nil && os.SameFile(found, opened)
}

func (s *localSource) takeDigest() error {
	digest := sha256.New()
	if _, err := io.Copy(digest, io.LimitReader(s.file, MaxFileBytes+1)); err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	s.digest = digest.Sum(nil)
	_, err := s.file.Seek(0, io.SeekStart)
	return err
}

func (s *localSource) Read(buffer []byte) (int, error) {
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
