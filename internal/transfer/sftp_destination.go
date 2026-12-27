package transfer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/pkg/sftp"
)

// A new file on the server is never writable by others than its owner.
const uploadedLimits fs.FileMode = 0o755

type sftpDestination struct {
	client   *sftp.Client
	path     string
	replaced os.FileInfo
	part     *sftp.File
	partPath string
	// mode is what the file gets once it is complete.
	mode fs.FileMode
}

// Destination implements Files. The directory must exist, and the path may not
// be a symbolic link: replacing it would not write the file it points to.
//
//	destination, err := remote.Destination(ctx, "/home/deploy/app.conf")
func (s *SFTP) Destination(_ context.Context, remotePath string) (Destination, error) {
	if err := checkRemote(remotePath); err != nil {
		return nil, err
	}
	parent, err := s.client.RealPath(parentOf(remotePath))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if err := checkRemote(parent); err != nil {
		return nil, err
	}
	if info, err := s.client.Stat(parent); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: %q: expected a file in an existing directory", ErrUnusable, remotePath)
	}
	destination := &sftpDestination{client: s.client, path: remotePath}
	destination.replaced, err = destination.present()
	return destination, err
}

func (d *sftpDestination) present() (os.FileInfo, error) {
	info, err := d.client.Lstat(d.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	return info, checkKind(info.Mode())
}

func (d *sftpDestination) Path() string { return d.path }
func (d *sftpDestination) Exists() bool { return d.replaced != nil }

// Prepare creates the part file, closed to others while it is written. It gets
// its final mode in Commit.
func (d *sftpDestination) Prepare(sourceMode fs.FileMode) error {
	name := parentOf(d.path) + "/.pegasus-" + rand.Text() + ".part"
	part, err := d.client.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return fmt.Errorf("create a file beside %q: %w", d.path, err)
	}
	d.part, d.partPath = part, name
	d.mode = sourceMode.Perm() & uploadedLimits
	if d.replaced != nil {
		d.mode = d.replaced.Mode().Perm()
	}
	return part.Chmod(0o600)
}

func (d *sftpDestination) Write(data []byte) (int, error) { return d.part.Write(data) }

// Commit renames over a file only when the question said that one would be
// replaced: the plain rename of SFTP fails when something is there.
func (d *sftpDestination) Commit() error {
	if err := errors.Join(d.part.Chmod(d.mode), d.part.Close()); err != nil {
		return err
	}
	rename := d.client.Rename
	if d.replaced != nil {
		if found, err := d.present(); err != nil || found == nil {
			return fmt.Errorf("%w: %q: expected the file that was there", ErrChanged, d.path)
		}
		rename = d.client.PosixRename
	}
	if err := rename(d.partPath, d.path); err != nil {
		return err
	}
	d.partPath = ""
	return nil
}

// Close removes what was not committed. Calling it again does nothing.
func (d *sftpDestination) Close() error {
	if d.partPath == "" {
		return nil
	}
	_ = d.part.Close()
	err := d.client.Remove(d.partPath)
	d.partPath = ""
	if err != nil {
		return fmt.Errorf("remove the partial file beside %q: %w", d.path, err)
	}
	return nil
}
