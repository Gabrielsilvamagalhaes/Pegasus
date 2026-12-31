package ssh

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"log/slog"
	"slices"
	"strings"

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
	// ErrKeyUnsupported means the file holds a private key x/crypto cannot
	// read: its format or cipher, or damage.
	ErrKeyUnsupported = errors.New("unsupported private key format or cipher: " +
		"expected an unencrypted PKCS#8, or a PEM or OpenSSH key with AES-CTR or AES-CBC")
)

const (
	encryptedPKCS8 = "ENCRYPTED PRIVATE KEY"
	opensshBlock   = "OPENSSH PRIVATE KEY"
	opensshMagic   = "openssh-key-v1\x00"
)

// opensshCiphers are the ones x/crypto decrypts, and "none".
var opensshCiphers = []string{"none", "aes256-ctr", "aes256-cbc"}

// PrivateKey authenticates with a parsed private key. It prints, logs and
// encodes as "[redacted]".
//
//	key, err := ssh.ParsePrivateKey(content, nil)
//	connection, err := dialer.Dial(ctx, target, key)
type PrivateKey struct {
	signer gossh.Signer
}

// ParsePrivateKey opens the content of a key file. An empty passphrase means
// none. It fails with ErrPassphraseRequired, ErrWrongPassphrase, ErrKeyFormat
// or ErrKeyUnsupported, before anything is sent to a server.
//
//	key, err := ssh.ParsePrivateKey(content, []byte(typed))
func ParsePrivateKey(content, passphrase []byte) (PrivateKey, error) {
	block, _ := pem.Decode(content)
	// Told apart before parsing, so nobody is asked for a passphrase in vain.
	if block != nil && undecryptable(block) {
		return PrivateKey{}, ErrKeyUnsupported
	}
	signer, err := parseSigner(content, passphrase)
	if err != nil {
		return PrivateKey{}, keyFailure(block, err)
	}
	return PrivateKey{signer: signer}, nil
}

func parseSigner(content, passphrase []byte) (gossh.Signer, error) {
	if len(passphrase) == 0 {
		return gossh.ParsePrivateKey(content)
	}
	return gossh.ParsePrivateKeyWithPassphrase(content, passphrase)
}

// oldPEMCiphers are the DEK-Info names crypto/x509 decrypts.
var oldPEMCiphers = []string{"DES-CBC", "DES-EDE3-CBC", "AES-128-CBC", "AES-192-CBC", "AES-256-CBC"}

// undecryptable reports an encryption x/crypto has no code for.
func undecryptable(block *pem.Block) bool {
	if block.Type == encryptedPKCS8 {
		return true
	}
	if block.Type != opensshBlock {
		return unknownOldPEMCipher(block)
	}
	body, found := bytes.CutPrefix(block.Bytes, []byte(opensshMagic))
	if !found {
		return false
	}
	var header struct {
		CipherName string
		Rest       []byte `ssh:"rest"`
	}
	return gossh.Unmarshal(body, &header) == nil && !slices.Contains(opensshCiphers, header.CipherName)
}

// unknownOldPEMCipher reads the header of a PEM file encrypted as in RFC 1421,
// which names its cipher before anything is decrypted.
func unknownOldPEMCipher(block *pem.Block) bool {
	name, _, found := strings.Cut(block.Headers["DEK-Info"], ",")
	return found && strings.Contains(block.Headers["Proc-Type"], "ENCRYPTED") && !slices.Contains(oldPEMCiphers, name)
}

// keyFailure replaces the library's error, whose text may quote the file.
func keyFailure(block *pem.Block, err error) error {
	var missing *gossh.PassphraseMissingError
	if errors.As(err, &missing) {
		return ErrPassphraseRequired
	}
	if errors.Is(err, x509.IncorrectPasswordError) {
		return ErrWrongPassphrase
	}
	if block != nil && strings.HasSuffix(block.Type, "PRIVATE KEY") {
		return ErrKeyUnsupported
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
func (k PrivateKey) authMethods(handshakeDeadline) ([]gossh.AuthMethod, error) {
	return []gossh.AuthMethod{gossh.PublicKeys(k.signer)}, nil
}
