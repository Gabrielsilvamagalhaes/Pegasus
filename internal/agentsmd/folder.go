package agentsmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

const (
	// suffixLength is how much of the ID of a host ends the name of its folder. Two
	// hosts can have the same name.
	suffixLength = 8
	// maxFolderName leaves room for the suffix in the 255 bytes of a file name.
	maxFolderName = 100
)

// folderName is the name of the host as far as a folder can have it, for the user who
// looks for the file, and the part of its ID by which Pegasus finds the folder.
func folderName(named host.Host) string {
	readable := strings.Map(func(char rune) rune {
		if unicode.IsLetter(char) || unicode.IsDigit(char) || strings.ContainsRune("._-", char) {
			return char
		}
		return '-'
	}, named.Name)
	if len(readable) > maxFolderName {
		readable = strings.ToValidUTF8(readable[:maxFolderName], "")
	}
	return strings.TrimLeft(readable, ".") + suffixOf(named.ID)
}

func suffixOf(id host.ID) string {
	return "-" + strings.ToLower(string(id[:min(len(id), suffixLength)]))
}

// folderOf returns the folder of a host, which need not exist. One from before the host
// got its present name is renamed.
func (s *Store) folderOf(named host.Host) (string, error) {
	wanted := filepath.Join(s.root, folderName(named))
	found, err := s.existingFolder(named.ID)
	if err != nil || found == "" || found == wanted {
		return wanted, err
	}
	if err := os.Rename(found, wanted); err != nil {
		return "", fmt.Errorf("rename the folder of host %q: %w", named.ID, err)
	}
	return wanted, nil
}

// existingFolder returns an empty path when the host has no folder.
func (s *Store) existingFolder(id host.ID) (string, error) {
	entries, err := os.ReadDir(s.root)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("look for the folder of host %q: %w", id, err)
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), suffixOf(id)) {
			return filepath.Join(s.root, entry.Name()), nil
		}
	}
	return "", nil
}
