package ssh

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// maxKnownHostsSize is far above any known_hosts file and stops a wrong one from
// filling memory.
const maxKnownHostsSize = 16 << 20

// UserHostKeys is what the known_hosts file of the user says about one endpoint.
//
//	if len(listed.Trusted) == 0 { /* ask the user */ }
type UserHostKeys struct {
	// Trusted holds every key the endpoint may present, in the order of the file.
	Trusted []HostKey
	// Revoked holds the keys that nobody may present for the endpoint.
	Revoked []HostKey
}

// UserKnownHosts is where the user already confirmed host keys with OpenSSH.
// *UserKnownHostsFile implements it.
//
//	var confirmed ssh.UserKnownHosts = ssh.NewUserKnownHostsFile("/home/ana/.ssh/known_hosts")
type UserKnownHosts interface {
	// KeysOf returns what is listed for endpoint, which is nothing without a file.
	KeysOf(ctx context.Context, endpoint Endpoint) (UserHostKeys, error)
}

// UserKnownHostsFile reads a known_hosts file of OpenSSH each time it is asked,
// so a key confirmed with ssh a moment ago counts. It never writes to it.
//
//	confirmed := ssh.NewUserKnownHostsFile("/home/ana/.ssh/known_hosts")
type UserKnownHostsFile struct {
	path string
}

// NewUserKnownHostsFile returns the keys of the file at path, which may not exist.
//
//	verifier.AlsoTrusting(ssh.NewUserKnownHostsFile("/home/ana/.ssh/known_hosts"))
func NewUserKnownHostsFile(path string) *UserKnownHostsFile {
	return &UserKnownHostsFile{path: path}
}

// KeysOf implements UserKnownHosts. Host certificate authorities are left out,
// because Pegasus accepts no host certificates.
//
//	listed, err := confirmed.KeysOf(ctx, endpoint)
func (f *UserKnownHostsFile) KeysOf(_ context.Context, endpoint Endpoint) (UserHostKeys, error) {
	info, err := os.Stat(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return UserHostKeys{}, nil
	}
	if err != nil {
		return UserHostKeys{}, fmt.Errorf("read known hosts: %w", err)
	}
	// A pipe or a device would block or never end.
	if !info.Mode().IsRegular() || info.Size() > maxKnownHostsSize {
		return UserHostKeys{}, fmt.Errorf("read known hosts %q: expected a regular file of at most 16 MiB", f.path)
	}
	content, err := os.ReadFile(f.path)
	if err != nil {
		return UserHostKeys{}, fmt.Errorf("read known hosts: %w", err)
	}
	return parseKnownHosts(content, endpoint), nil
}

// parseKnownHosts reads each line on its own, because OpenSSH also skips the
// ones it does not understand and goes on.
func parseKnownHosts(content []byte, endpoint Endpoint) UserHostKeys {
	var listed UserHostKeys
	name := knownHostsName(endpoint)
	for line := range bytes.Lines(content) {
		marker, patterns, key, _, _, err := gossh.ParseKnownHosts(line)
		if err != nil || !listsHost(patterns, name) {
			continue
		}
		switch marker {
		case "":
			listed.Trusted = append(listed.Trusted, newHostKey(key))
		case "revoked":
			listed.Revoked = append(listed.Revoked, newHostKey(key))
		}
	}
	return listed
}

// knownHostsName is how OpenSSH writes an endpoint: the name alone for port 22.
func knownHostsName(endpoint Endpoint) string {
	address := canonicalAddress(endpoint)
	if endpoint.Port == 22 {
		return address
	}
	return fmt.Sprintf("[%s]:%d", address, endpoint.Port)
}

// listsHost reports whether the patterns of a line are about name. One that is
// excluded with "!" is not, whatever the others say.
func listsHost(patterns []string, name string) bool {
	listed := false
	for _, pattern := range patterns {
		pattern, excluded := strings.CutPrefix(pattern, "!")
		if !matchesKnownHost(pattern, name) {
			continue
		}
		if excluded {
			return false
		}
		listed = true
	}
	return listed
}

func matchesKnownHost(pattern, name string) bool {
	if strings.HasPrefix(pattern, "|") {
		return matchesHashedHost(pattern, name)
	}
	return MatchesHostPattern(strings.ToLower(pattern), name)
}

// MatchesHostPattern compares as OpenSSH does: "*" stands for any text, "?" for
// one character, and everything else, brackets included, for itself.
//
//	ssh.MatchesHostPattern("web-?.example.com", "web-1.example.com") // true
func MatchesHostPattern(pattern, name string) bool {
	literal := strings.NewReplacer(`\`, `\\`, `[`, `\[`, `/`, `\/`).Replace(pattern)
	// path.Match stops "*" at a slash, which no host name has.
	matched, err := path.Match(literal, name)
	return err == nil && matched
}

// matchesHashedHost compares with "|1|salt|hash", the form of HashKnownHosts.
// OpenSSH fixed SHA-1 there. It hides the names and no trust rests on it.
func matchesHashedHost(pattern, name string) bool {
	parts := strings.Split(pattern, "|")
	if len(parts) != 4 || parts[1] != "1" {
		return false
	}
	salt, saltErr := base64.StdEncoding.DecodeString(parts[2])
	hash, hashErr := base64.StdEncoding.DecodeString(parts[3])
	if saltErr != nil || hashErr != nil {
		return false
	}
	mac := hmac.New(sha1.New, salt)
	mac.Write([]byte(name))
	return hmac.Equal(mac.Sum(nil), hash)
}
