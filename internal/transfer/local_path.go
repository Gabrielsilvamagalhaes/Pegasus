package transfer

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// openPlain opens path unless any part of it is a symbolic link. The kernel
// looks and opens in one step, so a directory that is swapped for a link at the
// right moment gains nothing (issue #24).
func openPlain(path string, flags int) (*os.File, error) {
	how := unix.OpenHow{Flags: uint64(flags | unix.O_CLOEXEC), Resolve: unix.RESOLVE_NO_SYMLINKS}
	descriptor, err := unix.Openat2(unix.AT_FDCWD, path, &how)
	for errors.Is(err, unix.EINTR) {
		descriptor, err = unix.Openat2(unix.AT_FDCWD, path, &how)
	}
	if errors.Is(err, unix.ELOOP) {
		return nil, fmt.Errorf("%w: %q: expected the path it leads to", ErrSymlink, path)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: open %q: %w", ErrUnusable, path, err)
	}
	return os.NewFile(uintptr(descriptor), path), nil
}

// pathOf asks the kernel where an open file is now, whatever it was opened as.
func pathOf(file *os.File) (string, error) {
	path, err := os.Readlink(fmt.Sprintf("/proc/self/fd/%d", file.Fd()))
	if err != nil {
		return "", fmt.Errorf("%w: find where %q is: %w", ErrUnusable, file.Name(), err)
	}
	return path, nil
}

// checkStillAt fails when an open file was moved or removed, so that what was
// shown to the user as path is not what is there any more.
func checkStillAt(file *os.File, path string) error {
	real, err := pathOf(file)
	if err != nil {
		return err
	}
	if real != path {
		return fmt.Errorf("%w: %q: expected it to be where it was", ErrChanged, path)
	}
	return nil
}
