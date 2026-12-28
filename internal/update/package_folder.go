package update

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	folderMode    = 0o700
	packageMode   = 0o600
	partialSuffix = ".part"
)

// ErrPackageMismatch means that the file is not the one GitHub describes.
//
//	if errors.Is(err, update.ErrPackageMismatch) { explain(err) }
var ErrPackageMismatch = errors.New("the package is not the published one")

// PackageFolder keeps downloaded packages where only the user can read them.
//
//	folder := update.NewPackageFolder(update.DefaultPackagePath())
type PackageFolder struct{ path string }

// DefaultPackagePath returns pegasus/updates in the cache directory of the user,
// or "" when there is none, which every method of PackageFolder then reports.
//
//	folder := update.NewPackageFolder(update.DefaultPackagePath())
func DefaultPackagePath() string {
	cache, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	return filepath.Join(cache, "pegasus", "updates")
}

// NewPackageFolder returns the folder at path, an absolute path. It is created
// when it is first needed.
//
//	folder := update.NewPackageFolder(update.DefaultPackagePath())
func NewPackageFolder(path string) *PackageFolder { return &PackageFolder{path: path} }

// open returns the folder as a root that no file name in it leads out of.
func (p *PackageFolder) open() (*os.Root, error) {
	if !filepath.IsAbs(p.path) {
		return nil, fmt.Errorf("invalid package folder %q: expected an absolute path", p.path)
	}
	if err := os.MkdirAll(p.path, folderMode); err != nil {
		return nil, fmt.Errorf("create the package folder: %w", err)
	}
	// An older folder may have been left open to others.
	if err := os.Chmod(p.path, folderMode); err != nil {
		return nil, fmt.Errorf("protect the package folder: %w", err)
	}
	root, err := os.OpenRoot(p.path)
	if err != nil {
		return nil, fmt.Errorf("open the package folder: %w", err)
	}
	return root, nil
}

// Save writes body as the package of release. The package has its final name only
// once its size and digest are right. onReceived hears how many bytes arrived.
//
//	err := folder.Save(release, body, func(received int64) { show(received) })
func (p *PackageFolder) Save(release Release, body io.Reader, onReceived func(received int64)) error {
	root, err := p.open()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	partial := release.FileName() + partialSuffix
	if err := root.Remove(partial); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove an older download: %w", err)
	}
	err = receive(root, partial, release, io.TeeReader(body, &receivedCounter{onReceived: onReceived}))
	if err == nil {
		err = root.Rename(partial, release.FileName())
	}
	if err != nil {
		_ = root.Remove(partial)
		return fmt.Errorf("save %s: %w", release.FileName(), err)
	}
	return nil
}

func receive(root *os.Root, name string, release Release, body io.Reader) error {
	file, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, packageMode)
	if err != nil {
		return err
	}
	err = copyChecked(file, release, body)
	if err == nil {
		err = file.Sync()
	}
	return errors.Join(err, file.Close())
}

// copyChecked reads one byte more than release has at most, which is enough to
// notice a longer body.
func copyChecked(to io.Writer, release Release, body io.Reader) error {
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(to, digest), io.LimitReader(body, release.Size+1))
	if err != nil {
		return err
	}
	if size != release.Size {
		return fmt.Errorf("%w: got %d bytes or more, expected %d", ErrPackageMismatch, size, release.Size)
	}
	if got := digest.Sum(nil); !bytes.Equal(got, release.digest[:]) {
		return fmt.Errorf("%w: got sha256 %x, expected %x", ErrPackageMismatch, got, release.digest)
	}
	return nil
}

// Verify reads the whole package of release again and returns its path. The error
// is fs.ErrNotExist when it was not downloaded.
//
//	path, err := folder.Verify(release)
func (p *PackageFolder) Verify(release Release) (string, error) {
	root, err := p.open()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	// A link would have apt open whatever it leads to by then.
	info, err := root.Lstat(release.FileName())
	if err != nil {
		return "", fmt.Errorf("find the package: %w", err)
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %s is a %s, expected a file", ErrPackageMismatch, release.FileName(), info.Mode().Type())
	}
	if err := checkFile(root, release); err != nil {
		return "", err
	}
	return filepath.Join(p.path, release.FileName()), nil
}

func checkFile(root *os.Root, release Release) error {
	file, err := root.Open(release.FileName())
	if err != nil {
		return fmt.Errorf("open the package: %w", err)
	}
	defer func() { _ = file.Close() }()
	return copyChecked(io.Discard, release, file)
}

// Prune removes the packages whose version isKept refuses, and every download
// that did not finish.
//
//	err := folder.Prune(func(version update.Version) bool { return version == wanted })
func (p *PackageFolder) Prune(isKept func(Version) bool) error {
	root, err := p.open()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list the package folder: %w", err)
	}
	var failures []error
	for _, entry := range entries {
		if isLeftover(entry.Name(), isKept) {
			failures = append(failures, root.Remove(entry.Name()))
		}
	}
	return errors.Join(failures...)
}

// isLeftover leaves files alone that Pegasus did not name.
func isLeftover(name string, isKept func(Version) bool) bool {
	complete, isPartial := strings.CutSuffix(name, partialSuffix)
	text, hasPrefix := strings.CutPrefix(complete, "pegasus_")
	text, hasSuffix := strings.CutSuffix(text, "_"+architecture+".deb")
	version, err := ParseVersion(text)
	if !hasPrefix || !hasSuffix || err != nil {
		return false
	}
	return isPartial || !isKept(version)
}

// receivedCounter tells onReceived how many bytes passed by.
type receivedCounter struct {
	received   int64
	onReceived func(received int64)
}

func (r *receivedCounter) Write(chunk []byte) (int, error) {
	r.received += int64(len(chunk))
	r.onReceived(r.received)
	return len(chunk), nil
}
