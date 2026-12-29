package files

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// maxNameBytes is what the file systems of servers take as a name.
const maxNameBytes = 255

// maxLinkHops is where Linux gives up on a chain of links.
const maxLinkHops = 40

// isName tells whether a file can have the name. Text that is not UTF-8 would not come
// back from the interface as the same name.
func isName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\x00") &&
		utf8.ValidString(name) && len(name) <= maxNameBytes
}

func checkName(name string) error {
	if !isName(name) {
		return failed("invalid_name", name, fmt.Errorf("%w: %q: expected 1-255 bytes without /", ErrInvalidName, name))
	}
	return nil
}

// checkNames accepts a name, or several with a slash between them.
func checkNames(names string) error {
	for _, name := range strings.Split(names, "/") {
		if !isName(name) {
			return failed("invalid_name", names, fmt.Errorf(
				"%w: %q: expected names of 1-255 bytes with one / between them", ErrInvalidName, names))
		}
	}
	return nil
}

// checkPath accepts the paths that this package builds from names.
func checkPath(target string) error {
	if !path.IsAbs(target) || path.Clean(target) != target || strings.Contains(target, "\x00") {
		return failed("invalid_name", target, fmt.Errorf("%w: %q: expected a clean absolute path", ErrInvalidName, target))
	}
	return nil
}

// follow returns the file that target leads to and what it is. info is nil when there is
// nothing, and a link that leads nowhere is not taken for a free name. The hops are not
// cleaned: only the server knows where .. leads from a folder that is a link.
func follow(server *sftpchannel.Client, target string) (string, fs.FileInfo, error) {
	for hop := range maxLinkHops {
		info, err := server.Lstat(target)
		if errors.Is(err, fs.ErrNotExist) && hop == 0 {
			return target, nil, nil
		}
		if err != nil || info.Mode()&fs.ModeSymlink == 0 {
			return target, info, err
		}
		next, err := server.ReadLink(target)
		if err != nil {
			return target, nil, err
		}
		if !path.IsAbs(next) {
			next = path.Dir(target) + "/" + next
		}
		target = next
	}
	return target, nil, fmt.Errorf("%w: more than %d links in a row", fs.ErrNotExist, maxLinkHops)
}

// checkFree fails when something has the path.
func checkFree(server *sftpchannel.Client, target string) error {
	_, err := server.Lstat(target)
	if err == nil {
		return failed("exists", target, ErrExists)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
