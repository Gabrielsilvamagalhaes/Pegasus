package transfer

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// maxPathBytes is what Linux takes as a path.
const maxPathBytes = 4096

// pseudoFileSystems hold devices, processes and the sockets of running
// programs, not files of the user.
var pseudoFileSystems = []string{"/proc", "/sys", "/dev", "/run"}

// hiddenInHome are kept by identity too: any of them can be a link to a
// directory or file whose own path does not look hidden.
var hiddenInHome = []string{
	".ssh", ".aws", ".gnupg", ".config", ".claude", ".claude.json", ".local", ".kube", ".docker",
	".bashrc", ".bash_profile", ".profile", ".zshrc", ".zshenv", ".zprofile", ".netrc", ".git-credentials",
}

// credentialPatterns match names of keys and credential stores wherever they are.
var credentialPatterns = []string{
	"id_rsa*", "id_dsa*", "id_ecdsa*", "id_ed25519*", "*_rsa", "*_ecdsa", "*_ed25519",
	"*.pem*", "*.key", "*.p8", "*.ppk", "*.p12", "*.pfx", "*.jks", "*.keystore", "*.kdbx", "*.ovpn", "*.gpg", "*.asc",
	"authorized_keys", "credentials", "credentials.json", "kubeconfig", "token", "secrets.yaml", "secrets.yml",
	"terraform.tfstate", "service-account*.json",
}

// PathRules says which paths of this computer no agent may read or write:
// everything hidden, which covers keys, shell startup files, autostart and the
// settings of programs, then credentials by name, and what Pegasus keeps.
//
//	rules := transfer.NewPathRules(home, filepath.Dir(sqlitedb.DefaultPath()))
type PathRules struct {
	protected []string
	// isUsersChoice allows any path that is plain.
	isUsersChoice bool
}

// NewPathRules returns the rules that also keep the directories in protected.
// home may be empty.
//
//	rules := transfer.NewPathRules(home, dataDirectory, socketDirectory)
func NewPathRules(home string, protected ...string) PathRules {
	kept := slices.Clone(protected)
	if home != "" {
		for _, name := range hiddenInHome {
			kept = append(kept, filepath.Join(home, name))
		}
	}
	return PathRules{protected: kept}
}

// ChosenByUser returns the rules for paths that the user picked in a dialog of the
// system. They keep nothing back, so no path of an agent may be checked with them.
//
//	local := transfer.NewLocalDisk(transfer.ChosenByUser())
func ChosenByUser() PathRules { return PathRules{isUsersChoice: true} }

// Check fails with ErrInvalidPath or ErrProtected. It only reads the path: give
// it what was asked for, and again where the file that was opened is.
//
//	err := rules.Check("/home/u/.ssh/id_ed25519") // ErrProtected
func (r PathRules) Check(path string) error {
	if err := checkPlain(path); err != nil {
		return err
	}
	if r.isUsersChoice {
		return nil
	}
	if hasHiddenElement(path) || IsCredentialName(filepath.Base(path)) || r.isKept(path) {
		return fmt.Errorf("%w: %q", ErrProtected, path)
	}
	return nil
}

// checkPlain also refuses line breaks, which could fake a line of what the user
// reads before approving.
func checkPlain(path string) error {
	isPlain := filepath.IsAbs(path) && filepath.Clean(path) == path && len(path) <= maxPathBytes &&
		!strings.ContainsAny(path, "\x00\n\r")
	if !isPlain {
		return fmt.Errorf("%w: %q: expected an absolute path without . or .. elements or line breaks", ErrInvalidPath, path)
	}
	return nil
}

func hasHiddenElement(path string) bool {
	return strings.Contains(path, string(filepath.Separator)+".")
}

// IsCredentialName tells whether a file of this name, without folders, looks like a key
// or a store of credentials.
//
//	transfer.IsCredentialName("id_ed25519") // true
func IsCredentialName(name string) bool {
	lower := strings.ToLower(name)
	return slices.ContainsFunc(credentialPatterns, func(pattern string) bool {
		matched, _ := filepath.Match(pattern, lower)
		return matched
	})
}

// isKept compares where the kept paths lead now, as they may not exist yet.
func (r PathRules) isKept(path string) bool {
	if isWithinAny(path, pseudoFileSystems) {
		return true
	}
	return slices.ContainsFunc(r.protected, func(kept string) bool {
		if isWithin(path, kept) {
			return true
		}
		real, err := filepath.EvalSymlinks(kept)
		return err == nil && (isWithin(path, real) || isSameFile(path, real))
	})
}

func isWithinAny(path string, directories []string) bool {
	return slices.ContainsFunc(directories, func(directory string) bool { return isWithin(path, directory) })
}

func isWithin(path, directory string) bool {
	return path == directory || strings.HasPrefix(path, directory+string(filepath.Separator))
}

func isSameFile(first, second string) bool {
	one, oneErr := os.Stat(first)
	other, otherErr := os.Stat(second)
	return oneErr == nil && otherErr == nil && os.SameFile(one, other)
}
