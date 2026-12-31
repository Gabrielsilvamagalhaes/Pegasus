package transfer

import (
	"cmp"
	"fmt"
	"io/fs"
	"path"
	"sync"
)

// checkRemote applies to what the agent sent and to where the server says that
// leads.
func checkRemote(remotePath string) error {
	if err := checkPlain(remotePath); err != nil {
		return err
	}
	if isWithinAny(remotePath, pseudoFileSystems) {
		return fmt.Errorf("%w: %q: expected a file, not a device or a process", ErrUnusable, remotePath)
	}
	return nil
}

// resolve returns where the server says that remotePath leads: that is what the
// user is shown and what is used from then on (issue #24).
func (s *SFTP) resolve(remotePath string) (string, error) {
	if err := checkRemote(remotePath); err != nil {
		return "", err
	}
	real, err := s.client.RealPath(remotePath)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if err := checkRemote(real); err != nil {
		return "", err
	}
	return real, s.checkNoLinks(real)
}

// checkNoLinks is for servers that answer RealPath without following links. The requests
// go out together: a folder of many files would wait for a round trip each (issue #36).
func (s *SFTP) checkNoLinks(real string) error {
	parts := []string{}
	for part := real; part != "/"; part = path.Dir(part) {
		parts = append(parts, part)
	}
	failures := make([]error, len(parts))
	var asking sync.WaitGroup
	for index, part := range parts {
		asking.Go(func() { failures[index] = s.checkNoLink(part) })
	}
	asking.Wait()
	return cmp.Or(failures...)
}

func (s *SFTP) checkNoLink(part string) error {
	info, err := s.client.Lstat(part)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrUnusable, err)
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		return fmt.Errorf("%w: %q: expected the path it leads to", ErrSymlink, part)
	}
	return nil
}

// checkLeadsTo fails when remotePath does not lead to real any more.
func (s *SFTP) checkLeadsTo(remotePath, real string) error {
	found, err := s.resolve(remotePath)
	if err != nil {
		return fmt.Errorf("%w: %q: expected it to lead to %q: %w", ErrChanged, remotePath, real, err)
	}
	if found != real {
		return fmt.Errorf("%w: %q leads to %q: expected %q", ErrChanged, remotePath, found, real)
	}
	return nil
}

// parentOf is apart because remote paths are always slash separated.
func parentOf(remotePath string) string { return path.Dir(remotePath) }
