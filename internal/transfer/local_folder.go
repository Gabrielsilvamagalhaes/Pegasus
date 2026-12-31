package transfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// newFolderMode keeps a downloaded folder to its owner, like the files in it.
const newFolderMode fs.FileMode = 0o700

// Allows implements FolderFiles.
func (d LocalDisk) Allows(path string) error { return d.rules.Check(path) }

// Folder implements FolderFiles. No part of the path may be a symbolic link.
//
//	real, exists, err := local.Folder(ctx, "/home/u/site/dist")
func (d LocalDisk) Folder(_ context.Context, path string) (real string, exists bool, err error) {
	if err := d.rules.Check(path); err != nil {
		return "", false, err
	}
	folder, real, err := d.openFolder(path)
	if errors.Is(err, fs.ErrNotExist) {
		return d.newFolder(path)
	}
	if err != nil {
		return "", false, err
	}
	return real, true, folder.Close()
}

// newFolder is where a folder would be that does not exist.
func (d LocalDisk) newFolder(path string) (real string, exists bool, err error) {
	parent, above, err := d.openFolder(filepath.Dir(path))
	if err != nil {
		return "", false, err
	}
	real = filepath.Join(above, filepath.Base(path))
	return real, false, errors.Join(d.checkReal(real), parent.Close())
}

// openFolder applies the rules to where the folder is.
func (d LocalDisk) openFolder(path string) (*os.File, string, error) {
	folder, real, err := d.open(path, os.O_RDONLY|syscall.O_DIRECTORY)
	if errors.Is(err, syscall.ENOTDIR) {
		return nil, "", fmt.Errorf("%w: %w", ErrNotDirectory, err)
	}
	if err != nil {
		return nil, "", err
	}
	if err := d.checkReal(real); err != nil {
		return nil, "", errors.Join(err, folder.Close())
	}
	return folder, real, nil
}

// List implements FolderFiles.
//
//	entries, err := local.List(ctx, "/home/u/site/dist", 2000)
func (d LocalDisk) List(ctx context.Context, path string, limit int) ([]FolderEntry, error) {
	folder, _, err := d.openFolder(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = folder.Close() }()
	entries, err := localEntries(ctx, folder, limit)
	if err != nil && !errors.Is(err, ErrTooManyEntries) {
		return nil, fmt.Errorf("%w: list %q: %w", ErrUnusable, path, err)
	}
	return entries, err
}

// localEntries looks at the names through the descriptor: the path may lead elsewhere by
// now.
func localEntries(ctx context.Context, folder *os.File, limit int) ([]FolderEntry, error) {
	root, err := os.OpenRoot(fmt.Sprintf("/proc/self/fd/%d", folder.Fd()))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	names, err := folder.Readdirnames(limit + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	entries, err := entriesNamed(ctx, root, names[:min(len(names), limit)])
	if err == nil && len(names) > limit {
		err = fmt.Errorf("%w: expected at most %d", ErrTooManyEntries, limit)
	}
	return entries, err
}

func entriesNamed(ctx context.Context, root *os.Root, names []string) ([]FolderEntry, error) {
	entries := make([]FolderEntry, 0, len(names))
	for _, name := range names {
		if ctx.Err() != nil {
			return nil, context.Cause(ctx)
		}
		info, err := root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		entries = append(entries, entryOf(name, info))
	}
	return entries, nil
}

func entryOf(name string, info fs.FileInfo) FolderEntry {
	return FolderEntry{Name: name, Kind: entryKindOf(info.Mode()), Stamp: stampOf(info)}
}

func stampOf(info fs.FileInfo) Stamp { return Stamp{Size: info.Size(), ModifiedAt: info.ModTime()} }

func entryKindOf(mode fs.FileMode) EntryKind {
	switch {
	case mode.IsDir():
		return FolderInside
	case mode&fs.ModeSymlink != 0:
		return LinkInside
	case mode.IsRegular():
		return FileInside
	default:
		return SpecialInside
	}
}

// Stamp implements FolderFiles. It reads the whole file, so that the copy can tell whether
// it is still the same.
//
//	stamp, err := local.Stamp(ctx, "/home/u/site/dist/index.html")
func (d LocalDisk) Stamp(ctx context.Context, path string) (Stamp, error) {
	source, err := d.Source(ctx, path)
	if err != nil {
		return Stamp{}, err
	}
	return source.(*localSource).Stamp(), source.Close()
}

// CreateFolder implements FolderFiles.
//
//	err := local.CreateFolder(ctx, "/home/u/Downloads/logs")
func (d LocalDisk) CreateFolder(_ context.Context, path string) error {
	if err := d.rules.Check(path); err != nil {
		return err
	}
	parent, _, err := d.openFolder(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	err = syscall.Mkdirat(int(parent.Fd()), filepath.Base(path), uint32(newFolderMode))
	if errors.Is(err, fs.ErrExist) {
		return d.checkFolderThere(path)
	}
	return err
}

func (d LocalDisk) checkFolderThere(path string) error {
	folder, _, err := d.openFolder(path)
	if err != nil {
		return err
	}
	return folder.Close()
}

// Stamp tells which version of the file is open.
func (s *localSource) Stamp() Stamp {
	stamp := stampOf(s.info)
	stamp.Digest = string(s.digest)
	return stamp
}

// Replaced tells which version of the file would be replaced.
func (d *localDestination) Replaced() Stamp { return replacedStamp(d.replaced) }

func replacedStamp(replaced fs.FileInfo) Stamp {
	if replaced == nil {
		return Stamp{}
	}
	return stampOf(replaced)
}
