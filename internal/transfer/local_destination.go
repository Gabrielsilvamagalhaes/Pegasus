package transfer

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// A downloaded file is readable and writable by its owner, never executable.
const (
	newLocalMode   fs.FileMode = 0o600
	replacedLimits fs.FileMode = 0o666
)

// localDestination writes through an open directory, so that a link planted
// after the question cannot send the file elsewhere.
type localDestination struct {
	directory *os.Root
	path      string
	// replaced is the file that was there when the question was asked, or nil.
	replaced fs.FileInfo
	part     *os.File
	partName string
}

// Destination implements Files. The directory must exist, and the path may not
// be a symbolic link.
//
//	destination, err := local.Destination(ctx, "/home/u/Downloads/report.txt")
func (d LocalDisk) Destination(_ context.Context, path string) (Destination, error) {
	if err := d.rules.Check(path); err != nil {
		return nil, err
	}
	parent, err := d.resolve(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	target := filepath.Join(parent, filepath.Base(path))
	if err := d.rules.Check(target); err != nil {
		return nil, fmt.Errorf("%w: it leads where no agent may", ErrUnusable)
	}
	directory, err := os.OpenRoot(parent)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	destination := &localDestination{directory: directory, path: target}
	if destination.replaced, err = destination.present(); err != nil {
		return nil, errors.Join(err, directory.Close())
	}
	return destination, nil
}

// present returns the regular file at the destination, or nil when there is none.
func (d *localDestination) present() (fs.FileInfo, error) {
	info, err := d.directory.Lstat(filepath.Base(d.path))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	return info, checkKind(info.Mode())
}

func (d *localDestination) Path() string { return d.path }
func (d *localDestination) Exists() bool { return d.replaced != nil }

func (d *localDestination) Prepare(fs.FileMode) error {
	if err := d.checkUnmoved(); err != nil {
		return err
	}
	name := ".pegasus-" + rand.Text() + ".part"
	part, err := d.directory.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, newLocalMode)
	if err != nil {
		return fmt.Errorf("create a file beside %q: %w", d.path, err)
	}
	d.part, d.partName = part, name
	mode := newLocalMode
	if d.replaced != nil {
		mode = d.replaced.Mode().Perm() & replacedLimits
	}
	return part.Chmod(mode)
}

// checkUnmoved fails when the directory that was opened is not at its path any
// more: it may have been moved to where files run by themselves.
func (d *localDestination) checkUnmoved() error {
	parent := filepath.Dir(d.path)
	real, err := filepath.EvalSymlinks(parent)
	if err != nil || real != parent {
		return fmt.Errorf("%w: %q: expected the directory to be where it was", ErrChanged, parent)
	}
	opened, openErr := d.directory.Stat(".")
	found, foundErr := os.Stat(parent)
	if openErr != nil || foundErr != nil || !os.SameFile(opened, found) {
		return fmt.Errorf("%w: %q: expected the directory to be the same", ErrChanged, parent)
	}
	return nil
}

func (d *localDestination) Write(data []byte) (int, error) { return d.part.Write(data) }

func (d *localDestination) Commit() error {
	if err := errors.Join(d.part.Sync(), d.part.Close(), d.checkUnmoved()); err != nil {
		return err
	}
	name := filepath.Base(d.path)
	if err := d.claim(name); err != nil {
		return err
	}
	if err := d.directory.Rename(d.partName, name); err != nil {
		if d.replaced == nil {
			err = errors.Join(err, d.directory.Remove(name))
		}
		return err
	}
	d.partName = ""
	return nil
}

// claim fails unless the destination is as the question said: still the same
// file, or still free, which creating it exclusively both tests and takes.
func (d *localDestination) claim(name string) error {
	if d.replaced == nil {
		claimed, err := d.directory.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, newLocalMode)
		if err != nil {
			return fmt.Errorf("%w: %q: expected no file there: %w", ErrChanged, d.path, err)
		}
		return claimed.Close()
	}
	found, err := d.present()
	if err != nil || found == nil || !os.SameFile(found, d.replaced) {
		return fmt.Errorf("%w: %q: expected the file that was there", ErrChanged, d.path)
	}
	return nil
}

// Close removes what was not committed. Calling it again does nothing.
func (d *localDestination) Close() error {
	if d.directory == nil {
		return nil
	}
	var failure error
	if d.partName != "" {
		_ = d.part.Close()
		failure = d.directory.Remove(d.partName)
	}
	failure = errors.Join(failure, d.directory.Close())
	d.directory = nil
	return failure
}
