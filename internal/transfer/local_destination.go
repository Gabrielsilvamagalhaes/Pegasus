package transfer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

// A downloaded file is readable and writable by its owner, never executable.
const (
	newLocalMode   fs.FileMode = 0o600
	replacedLimits fs.FileMode = 0o666
)

// localDestination writes relative to a directory that was opened before the
// question, never by path, so that nothing swapped later sends the file
// elsewhere.
type localDestination struct {
	// directory and root are the same open directory: root for what the standard
	// library does relative to one, directory for the rest.
	directory *os.File
	root      *os.Root
	parent    string
	name      string
	// replaced is the file that was there when the question was asked, or nil.
	replaced fs.FileInfo
	part     *os.File
	partName string
}

// Destination implements Files. The directory must exist, and no part of the
// path may be a symbolic link.
//
//	destination, err := local.Destination(ctx, "/home/u/Downloads/report.txt")
func (d LocalDisk) Destination(_ context.Context, path string) (Destination, error) {
	if err := d.rules.Check(path); err != nil {
		return nil, err
	}
	directory, parent, err := d.open(filepath.Dir(path), os.O_RDONLY|syscall.O_DIRECTORY)
	if err != nil {
		return nil, err
	}
	destination := &localDestination{directory: directory, parent: parent, name: filepath.Base(path)}
	if err = d.checkReal(destination.Path()); err == nil {
		err = destination.inspect()
	}
	if err != nil {
		return nil, errors.Join(err, destination.Close())
	}
	return destination, nil
}

// inspect opens the root through the descriptor: its path may lead elsewhere.
func (d *localDestination) inspect() error {
	root, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", d.directory.Fd()))
	if err != nil {
		return fmt.Errorf("%w: open the directory of %q: %w", ErrUnusable, d.Path(), err)
	}
	d.root = root
	d.replaced, err = d.present()
	return err
}

// present returns the regular file at the destination, or nil when there is none.
func (d *localDestination) present() (fs.FileInfo, error) {
	info, err := d.root.Lstat(d.name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	return info, checkKind(info.Mode())
}

func (d *localDestination) Path() string { return filepath.Join(d.parent, d.name) }
func (d *localDestination) Exists() bool { return d.replaced != nil }

func (d *localDestination) Prepare(fs.FileMode) error {
	if err := checkStillAt(d.directory, d.parent); err != nil {
		return err
	}
	name := ".pegasus-" + rand.Text() + ".part"
	part, err := d.root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, newLocalMode)
	if err != nil {
		return fmt.Errorf("create a file beside %q: %w", d.Path(), err)
	}
	d.part, d.partName = part, name
	mode := newLocalMode
	if d.replaced != nil {
		mode = d.replaced.Mode().Perm() & replacedLimits
	}
	return part.Chmod(mode)
}

func (d *localDestination) Write(data []byte) (int, error) { return d.part.Write(data) }

// Commit looks at the directory again: it may have been moved to where files
// run by themselves.
func (d *localDestination) Commit() error {
	err := errors.Join(d.part.Sync(), d.part.Close(), checkStillAt(d.directory, d.parent))
	if err != nil {
		return err
	}
	if err := d.place(); err != nil {
		return err
	}
	d.partName = ""
	return nil
}

// place fails unless the destination is as the question said: still the same
// file, or still free.
func (d *localDestination) place() error {
	if d.replaced == nil {
		return d.placeNew()
	}
	found, err := d.present()
	if err != nil || found == nil || !os.SameFile(found, d.replaced) {
		return fmt.Errorf("%w: %q: expected the file that was there", ErrChanged, d.Path())
	}
	return d.root.Rename(d.partName, d.name)
}

// placeNew has the kernel refuse when something is there by now.
func (d *localDestination) placeNew() error {
	directory := int(d.directory.Fd())
	err := unix.Renameat2(directory, d.partName, directory, d.name, unix.RENAME_NOREPLACE)
	if errors.Is(err, unix.EINVAL) {
		err = d.linkNew()
	}
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%w: %q: expected no file there: %w", ErrChanged, d.Path(), err)
	}
	return err
}

// linkNew is for file systems without RENAME_NOREPLACE, such as NFS. A link
// never replaces a file either.
func (d *localDestination) linkNew() error {
	if err := d.root.Link(d.partName, d.name); err != nil {
		return err
	}
	return d.root.Remove(d.partName)
}

// Close removes what was not committed. Calling it again does nothing.
func (d *localDestination) Close() error {
	if d.directory == nil {
		return nil
	}
	var failure error
	if d.partName != "" {
		_ = d.part.Close()
		failure = d.root.Remove(d.partName)
	}
	if d.root != nil {
		failure = errors.Join(failure, d.root.Close())
	}
	failure = errors.Join(failure, d.directory.Close())
	d.directory = nil
	return failure
}
