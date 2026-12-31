package transfer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// maxFolderListBytes bounds what a server sends about one folder.
const maxFolderListBytes = 32 << 20

// Allows implements FolderFiles.
func (s *SFTP) Allows(remotePath string) error { return checkRemote(remotePath) }

// Folder implements FolderFiles. The path is the one that the server resolves remotePath
// to: the folder itself can be a link, such as the current release of a site.
//
//	real, exists, err := remote.Folder(ctx, "/srv/app/current")
func (s *SFTP) Folder(_ context.Context, remotePath string) (real string, exists bool, err error) {
	if err := checkRemote(remotePath); err != nil {
		return "", false, err
	}
	// Lstat, so that a link that leads nowhere is not taken for a free name.
	if _, err := s.client.Lstat(remotePath); errors.Is(err, fs.ErrNotExist) {
		return s.newFolder(remotePath)
	}
	real, err = s.resolve(remotePath)
	if err != nil {
		return "", false, err
	}
	return real, true, s.checkFolder(real)
}

// newFolder is where a folder would be that does not exist.
func (s *SFTP) newFolder(remotePath string) (real string, exists bool, err error) {
	parent, err := s.resolve(parentOf(remotePath))
	if err != nil {
		return "", false, err
	}
	return path.Join(parent, path.Base(remotePath)), false, s.checkFolder(parent)
}

func (s *SFTP) checkFolder(real string) error {
	info, err := s.client.Lstat(real)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%w: %q", ErrNotDirectory, real)
	}
	return nil
}

// List implements FolderFiles.
//
//	entries, err := remote.List(ctx, "/srv/app/public", 2000)
func (s *SFTP) List(ctx context.Context, real string, limit int) ([]FolderEntry, error) {
	found, err := s.client.ReadDirUpTo(ctx, real, maxFolderListBytes)
	isCut := errors.Is(err, sftpchannel.ErrTooLong) || len(found) > limit
	if err != nil && !isCut {
		return nil, fmt.Errorf("%w: list %q: %w", ErrUnusable, real, err)
	}
	entries := make([]FolderEntry, 0, len(found))
	for _, info := range found[:min(len(found), limit)] {
		entries = append(entries, entryOf(info.Name(), info))
	}
	if isCut {
		return entries, fmt.Errorf("%w: %q: expected at most %d", ErrTooManyEntries, real, limit)
	}
	return entries, nil
}

// Stamp implements FolderFiles. It opens the file, to find out whether the login may read
// it, and does not read the content: that would be the copy itself.
//
//	stamp, err := remote.Stamp(ctx, "/var/log/app/today.log")
func (s *SFTP) Stamp(_ context.Context, remotePath string) (Stamp, error) {
	// First, because opening a FIFO blocks the server.
	if err := s.checkFile(remotePath); err != nil {
		return Stamp{}, err
	}
	file, err := s.client.Open(remotePath)
	if err != nil {
		return Stamp{}, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	source := &sftpSource{file: file, path: remotePath}
	if err := source.inspect(); err != nil {
		return Stamp{}, errors.Join(err, file.Close())
	}
	return source.Stamp(), file.Close()
}

// CreateFolder implements FolderFiles. The server gives it the usual mode of the login.
//
//	err := remote.CreateFolder(ctx, "/srv/app/public/assets")
func (s *SFTP) CreateFolder(_ context.Context, real string) error {
	if err := checkRemote(real); err != nil {
		return err
	}
	if err := s.checkLeadsTo(parentOf(real), parentOf(real)); err != nil {
		return err
	}
	failure := s.client.Mkdir(real)
	if failure != nil && s.checkFolder(real) != nil {
		return fmt.Errorf("create a folder: %w", failure)
	}
	return nil
}

// Stamp tells which version of the file is open.
func (s *sftpSource) Stamp() Stamp { return stampOf(s.opened) }

// Replaced tells which version of the file would be replaced.
func (d *sftpDestination) Replaced() Stamp { return replacedStamp(d.replaced) }
