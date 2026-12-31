package ssh

import (
	"crypto"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"fmt"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// KeyKind is a kind of key that Pegasus makes.
//
//	kind := ssh.ED25519Key
type KeyKind string

// The kinds of key to make.
const (
	ED25519Key KeyKind = "ed25519"
	// RSAKey is for servers too old for ED25519.
	RSAKey KeyKind = "rsa"
)

const rsaKeyBits = 4096

// NewKey is a key pair that was just made.
//
//	made, err := ssh.GenerateKey(ssh.ED25519Key, "ana@laptop", passphrase)
type NewKey struct {
	// File is the content of the private key file, in the format of OpenSSH.
	// It prints, logs and encodes as "[redacted]".
	File KeyFileContent
	// Public is the public half, safe to show.
	Public PublicLine
}

// PublicLine is the public half of a key, as authorized_keys and .pub files have it.
//
//	PublicLine{Line: "ssh-ed25519 AAAA… ana@laptop", Fingerprint: "SHA256:…"}
type PublicLine struct {
	Line        string `json:"line"`
	Fingerprint string `json:"fingerprint"`
	// Algorithm is as SSH names it, such as "ssh-ed25519".
	Algorithm string `json:"algorithm"`
}

// GenerateKey makes a key pair. An empty passphrase leaves the file unprotected.
//
//	made, err := ssh.GenerateKey(ssh.RSAKey, "ana@laptop", nil)
func GenerateKey(kind KeyKind, comment string, passphrase []byte) (NewKey, error) {
	private, err := newPrivateKey(kind)
	if err != nil {
		return NewKey{}, err
	}
	block, err := marshalPrivate(private, comment, passphrase)
	if err != nil {
		return NewKey{}, fmt.Errorf("encode the new %s key: %w", kind, err)
	}
	signer, err := gossh.NewSignerFromKey(private)
	if err != nil {
		return NewKey{}, fmt.Errorf("read the new %s key: %w", kind, err)
	}
	return NewKey{File: pem.EncodeToMemory(block), Public: publicLine(signer.PublicKey(), comment)}, nil
}

func newPrivateKey(kind KeyKind) (crypto.PrivateKey, error) {
	switch kind {
	case ED25519Key:
		_, private, err := ed25519.GenerateKey(rand.Reader)
		return private, err
	case RSAKey:
		return rsa.GenerateKey(rand.Reader, rsaKeyBits)
	default:
		return nil, fmt.Errorf("invalid kind of key %q: expected %q or %q", kind, ED25519Key, RSAKey)
	}
}

func marshalPrivate(private crypto.PrivateKey, comment string, passphrase []byte) (*pem.Block, error) {
	if len(passphrase) == 0 {
		return gossh.MarshalPrivateKey(private, comment)
	}
	return gossh.MarshalPrivateKeyWithPassphrase(private, comment, passphrase)
}

func publicLine(key gossh.PublicKey, comment string) PublicLine {
	line := strings.TrimSpace(string(gossh.MarshalAuthorizedKey(key)))
	return PublicLine{
		Line: strings.TrimSpace(line + " " + comment), Fingerprint: gossh.FingerprintSHA256(key), Algorithm: key.Type(),
	}
}

// KeyFileContent is a private key file in memory. It prints, logs and encodes as
// "[redacted]".
//
//	err := os.WriteFile(path, made.File, 0o600)
type KeyFileContent []byte

// String hides the key from fmt verbs.
//
//	fmt.Sprint(made.File) // "[redacted]"
func (k KeyFileContent) String() string { return redactedSecret }

// GoString hides the key from the %#v verb.
//
//	fmt.Sprintf("%#v", made.File) // "[redacted]"
func (k KeyFileContent) GoString() string { return redactedSecret }

// MarshalText hides the key from encoding/json and slog.
//
//	json.Marshal(made.File) // "[redacted]"
func (k KeyFileContent) MarshalText() ([]byte, error) { return []byte(redactedSecret), nil }
