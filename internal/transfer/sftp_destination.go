package transfer

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// A new file on the server is never writable by others than its owner.
const uploadedLimits fs.FileMode = 0o755

// sftpDestination uses the path that the server resolved, not the one that was
// asked for, and checks that the latter still leads there.
type sftpDestination struct {
	remote *SFTP
	client *sftpchannel.Client
	// askedParent is the directory as the agent sent it, and parent where that
	// led when the question was asked.
	askedParent string
	parent      string
	path        string
	replaced    os.FileInfo
	part        *sftpchannel.File
	partPath    string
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
	parent, err := s.resolve(parentOf(remotePath))
	if err != nil {
		return nil, err
	}
	if info, err := s.client.Lstat(parent); err != nil || !info.IsDir() {
		return nil, fmt.Errorf("%w: %q: expected a file in an existing directory", ErrUnusable, remotePath)
	}
	destination := &sftpDestination{
		remote: s, client: s.client, askedParent: parentOf(remotePath), parent: parent,
		path: path.Join(parent, path.Base(remotePath)),
	}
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

// Prepare creates the part file, closed to others from the start, unless the
// directory leads elsewhere since the question. The file gets its final mode in
// Commit.
func (d *sftpDestination) Prepare(sourceMode fs.FileMode) error {
	if err := d.remote.checkLeadsTo(d.askedParent, d.parent); err != nil {
		return err
	}
	name := path.Join(d.parent, sftpchannel.PartName())
	// The mode is set on the way out, see sftpchannel.
	part, err := d.client.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL)
	if err != nil {
		return fmt.Errorf("create a file beside %q: %w", d.path, err)
	}
	d.part, d.partPath = part, name
	d.mode = sourceMode.Perm() & uploadedLimits
	if d.replaced != nil {
		d.mode = d.replaced.Mode().Perm()
	}
	return nil
}

func (d *sftpDestination) Write(data []byte) (int, error) { return d.part.Write(data) }

// Commit puts the file in place when everything still is as the question said.
// It renames over a file only when the question said that one would be replaced:
// the plain rename of SFTP fails when something is there.
func (d *sftpDestination) Commit() error {
	// The owner first: changing that clears some bits of the mode.
	if err := errors.Join(d.keepOwner(), d.part.Chmod(d.mode), d.part.Close(), d.checkUnchanged()); err != nil {
		return err
	}
	rename := d.client.Rename
	if d.replaced != nil {
		rename = d.client.PosixRename
	}
	if err := rename(d.partPath, d.path); err != nil {
		return err
	}
	d.partPath = ""
	return nil
}

func (d *sftpDestination) keepOwner() error {
	if d.replaced == nil {
		return nil
	}
	if err := sftpchannel.KeepOwner(d.part, d.replaced); err != nil {
		return fmt.Errorf("%w: %q: %w", ErrOwner, d.path, err)
	}
	return nil
}

// checkUnchanged also looks for a file that appeared, because not every server
// refuses to rename over one.
func (d *sftpDestination) checkUnchanged() error {
	if err := d.remote.checkLeadsTo(d.askedParent, d.parent); err != nil {
		return err
	}
	found, err := d.present()
	if err != nil {
		return fmt.Errorf("%w: %q: %w", ErrChanged, d.path, err)
	}
	if (found != nil) != d.Exists() {
		return fmt.Errorf("%w: %q: file there = %t: expected %t", ErrChanged, d.path, found != nil, d.Exists())
	}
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
