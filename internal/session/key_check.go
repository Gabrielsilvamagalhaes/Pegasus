package session

import (
	"errors"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// publicKeySuffix is what ssh-keygen adds to the name of the public half.
const publicKeySuffix = ".pub"

// PublicKeyError is a key path that leads to the public half of a key.
//
//	var failure *session.PublicKeyError
//	if errors.As(err, &failure) { private := failure.FailureParams()["private"] }
type PublicKeyError struct {
	path string
	// private is the file of the private half, empty when it is not beside it.
	private string
}

// Error names the path and what was expected.
//
//	message := failure.Error()
func (e *PublicKeyError) Error() string {
	return "key file \"" + e.path + "\": " + ssh.ErrPublicKey.Error()
}

// Unwrap returns ssh.ErrPublicKey.
//
//	errors.Is(failure, ssh.ErrPublicKey)
func (e *PublicKeyError) Unwrap() error { return ssh.ErrPublicKey }

// FailureCode tells whether the private half is known.
//
//	failure.FailureCode() // "keyauth.public_half"
func (e *PublicKeyError) FailureCode() string {
	if e.private == "" {
		return "keyauth.public_alone"
	}
	return "keyauth.public_half"
}

// FailureParams returns both paths for the interface.
//
//	failure.FailureParams() // {"path": "/keys/id.pub", "private": "/keys/id"}
func (e *PublicKeyError) FailureParams() map[string]string {
	return map[string]string{"path": e.path, "private": e.private}
}

// CheckKeyFile looks whether the file at path is a private key that Pegasus can use,
// before a host is saved with it. It keeps nothing of the file. It fails with an
// *host.AuthenticationError, a *KeyError or a *PublicKeyError.
//
//	facts, err := session.CheckKeyFile(session.NewDiskKeyFiles(), "~/.ssh/id_ed25519")
func CheckKeyFile(files KeyFiles, path string) (ssh.KeyFacts, error) {
	path = strings.TrimSpace(path)
	if err := (host.Authentication{Method: host.KeyAuth, KeyPath: path}).Validate(); err != nil {
		return ssh.KeyFacts{}, err
	}
	content, err := files.ReadKey(path)
	if err != nil {
		return ssh.KeyFacts{}, readFailure(path, err)
	}
	facts, err := ssh.ReadKeyFacts(content)
	if errors.Is(err, ssh.ErrPublicKey) {
		return ssh.KeyFacts{}, &PublicKeyError{path: path, private: privateHalf(files, path)}
	}
	if err != nil {
		return ssh.KeyFacts{}, parseFailure(path, err)
	}
	return facts, nil
}

func privateHalf(files KeyFiles, path string) string {
	private, isNamed := strings.CutSuffix(path, publicKeySuffix)
	if !isNamed {
		return ""
	}
	content, err := files.ReadKey(private)
	if err != nil {
		return ""
	}
	if _, err := ssh.ReadKeyFacts(content); err != nil {
		return ""
	}
	return private
}
