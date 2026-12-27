package ssh

import (
	"crypto/x509"
	"errors"
	"log/slog"

	gossh "golang.org/x/crypto/ssh"
)

// Reasons a private key file cannot be used, for errors.Is. None carries any
// of the file's content or the passphrase.
var (
	// ErrPassphraseRequired means the key is encrypted and none was given.
	ErrPassphraseRequired = errors.New("the private key is encrypted: expected its passphrase")
	// ErrWrongPassphrase means the passphrase does not open the key.
	ErrWrongPassphrase = errors.New("the passphrase does not open the private key")
	// ErrKeyFormat means the content is not a private key x/crypto reads.
	ErrKeyFormat = errors.New("not a private key: expected an OpenSSH or PEM private key file")
)

// PrivateKey authenticates with a parsed private key. It prints, logs and
// encodes as "[redacted]".
//
//	key, err := ssh.ParsePrivateKey(content, nil)
//	connection, err := dialer.Dial(ctx, target, key)
type PrivateKey struct {
	signer gossh.Signer
}

// ParsePrivateKey opens the content of a key file. An empty passphrase means
// none. It fails with ErrPassphraseRequired, ErrWrongPassphrase or
// ErrKeyFormat, before anything is sent to a server.
//
//	key, err := ssh.ParsePrivateKey(content, []byte(typed))
func ParsePrivateKey(content, passphrase []byte) (PrivateKey, error) {
	var signer gossh.Signer
	var err error
	if len(passphrase) == 0 {
		signer, err = gossh.ParsePrivateKey(content)
	} else {
		signer, err = gossh.ParsePrivateKeyWithPassphrase(content, passphrase)
	}
	if err != nil {
		return PrivateKey{}, keyFailure(err)
	}
	return PrivateKey{signer: signer}, nil
}

// keyFailure replaces the library's error, whose text may quote the file.
func keyFailure(err error) error {
	var missing *gossh.PassphraseMissingError
	if errors.As(err, &missing) {
		return ErrPassphraseRequired
	}
	if errors.Is(err, x509.IncorrectPasswordError) {
		return ErrWrongPassphrase
	}
	return ErrKeyFormat
}

// String hides the key from fmt verbs.
//
//	fmt.Sprint(key) // "[redacted]"
func (k PrivateKey) String() string { return redactedSecret }

// GoString hides the key from the %#v verb.
//
//	fmt.Sprintf("%#v", key) // "[redacted]"
func (k PrivateKey) GoString() string { return redactedSecret }

// LogValue hides the key from slog.
//
//	slog.Info("event", "key", key) // key=[redacted]
func (k PrivateKey) LogValue() slog.Value { return slog.StringValue(redactedSecret) }

// MarshalText hides the key from encoding/json.
//
//	json.Marshal(key) // "[redacted]"
func (k PrivateKey) MarshalText() ([]byte, error) { return []byte(redactedSecret), nil }

// authMethods offers the key. The error is always nil: the key was opened by
// ParsePrivateKey.
//
//nolint:unparam // the signature belongs to Credential
func (k PrivateKey) authMethods() ([]gossh.AuthMethod, error) {
	return []gossh.AuthMethod{gossh.PublicKeys(k.signer)}, nil
}
