package agentsmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Hosts lists the saved hosts, whose names the folders have. *host.Repository
// implements it.
//
//	var hosts agentsmd.Hosts = host.NewRepository(database)
type Hosts interface {
	List(ctx context.Context) ([]host.Host, error)
}

// Store reads and writes the files. The user can change them with any other program at
// any time, so nothing is kept in memory.
//
//	store := agentsmd.NewStore("/home/me/.local/share/pegasus/servers", hosts)
type Store struct {
	root  string
	hosts Hosts
	// mutex keeps two calls from renaming or writing the same file.
	mutex sync.Mutex
}

// NewStore returns the store over the folder root, which is created with the first file.
//
//	store := agentsmd.NewStore(filepath.Join(dataFolder, "servers"), hosts)
func NewStore(root string, hosts Hosts) *Store { return &Store{root: root, hosts: hosts} }

// Read returns the file of a saved host. A host without one is no error. A file that is
// there and cannot be given to an agent is.
//
//	file, err := store.Read(ctx, saved.ID)
func (s *Store) Read(ctx context.Context, id host.ID) (File, error) {
	named, err := s.find(ctx, id)
	if err != nil {
		return File{}, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.read(named)
}

func (s *Store) find(ctx context.Context, id host.ID) (host.Host, error) {
	saved, err := s.hosts.List(ctx)
	if err != nil {
		return host.Host{}, err
	}
	at := slices.IndexFunc(saved, func(each host.Host) bool { return each.ID == id })
	if at < 0 {
		return host.Host{}, fmt.Errorf("%w: %q: expected the ID of a saved host", host.ErrNotFound, id)
	}
	return saved[at], nil
}

func (s *Store) read(named host.Host) (File, error) {
	folder, err := s.folderOf(named)
	if err != nil {
		return File{}, err
	}
	file := File{HostID: named.ID, HostName: named.Name, Path: filepath.Join(folder, FileName)}
	text, err := readBounded(file.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return file, nil
	}
	if err != nil {
		return File{}, fmt.Errorf("read AGENTS.md of host %q: %w", named.ID, err)
	}
	if err := checkText(text); err != nil {
		return File{}, err
	}
	file.Text, file.Version = text, versionOf(text)
	return file, nil
}

// readBounded reads one byte more than a file may have, so that checkText sees that it is
// too long. What is no regular file could hold up every call of the agent.
func readBounded(path string) (text string, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%w: %s is a %s: expected a regular file", ErrNotText, FileName, info.Mode().Type())
	}
	opened, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() { err = errors.Join(err, opened.Close()) }()
	content, err := io.ReadAll(io.LimitReader(opened, MaxBytes+1))
	return string(content), err
}

// Path returns where the file of a saved host is, or would be. It also works for a file
// that Read cannot give.
//
//	path, err := store.Path(ctx, saved.ID)
func (s *Store) Path(ctx context.Context, id host.ID) (string, error) {
	named, err := s.find(ctx, id)
	if err != nil {
		return "", err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	folder, err := s.folderOf(named)
	return filepath.Join(folder, FileName), err
}

// Save replaces the file of a host and returns it as stored. seen is the version that the
// text was made from: with another one in the folder it fails with ErrChanged and writes
// nothing. A blank text removes the file.
//
//	saved, err := store.Save(ctx, file.HostID, "- Do not restart the database.", file.Version)
func (s *Store) Save(ctx context.Context, id host.ID, text string, seen Version) (File, error) {
	if err := checkText(text); err != nil {
		return File{}, err
	}
	named, err := s.find(ctx, id)
	if err != nil {
		return File{}, err
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	current, err := s.read(named)
	if err != nil {
		return File{}, err
	}
	if current.Version != seen {
		return File{}, fmt.Errorf("%w: host %q", ErrChanged, id)
	}
	if err := replace(current.Path, text); err != nil {
		return File{}, fmt.Errorf("save AGENTS.md of host %q: %w", id, err)
	}
	return s.read(named)
}

func replace(path, text string) error {
	if strings.TrimSpace(text) == "" {
		return removeFile(path)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// The user may keep the file elsewhere, with a link to it here.
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target
	}
	return writeWhole(path, text)
}

// writeWhole leaves the old file or the new one, and never a part: an agent can read it
// at any moment.
func writeWhole(path, text string) error {
	draft, err := os.CreateTemp(filepath.Dir(path), ".AGENTS.md-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(draft.Name()) }()
	_, err = draft.WriteString(text)
	if err := errors.Join(err, draft.Close()); err != nil {
		return err
	}
	return os.Rename(draft.Name(), path)
}

// Forget removes the file of a host that is about to be deleted. What else the user put
// in the folder stays.
//
//	err := store.Forget(ctx, saved.ID)
func (s *Store) Forget(_ context.Context, id host.ID) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	folder, err := s.existingFolder(id)
	if err != nil || folder == "" {
		return err
	}
	if err := removeFile(filepath.Join(folder, FileName)); err != nil {
		return fmt.Errorf("remove AGENTS.md of host %q: %w", id, err)
	}
	return nil
}

// removeFile also removes the folder when nothing else is in it.
func removeFile(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_ = os.Remove(filepath.Dir(path))
	return nil
}
