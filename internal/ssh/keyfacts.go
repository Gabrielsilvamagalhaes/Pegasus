package ssh

import (
	"errors"

	gossh "golang.org/x/crypto/ssh"
)

// ErrPublicKey means the content is the public half of a key, which proves nothing
// to a server.
var ErrPublicKey = errors.New("a public key: expected the private key file beside it")

// KeyFacts is what the content of a private key file tells without its passphrase.
// It holds nothing of the key.
//
//	KeyFacts{Algorithm: "ssh-ed25519", HasPassphrase: true}
type KeyFacts struct {
	// Algorithm is empty when an encrypted file does not say it.
	Algorithm     string `json:"algorithm"`
	HasPassphrase bool   `json:"hasPassphrase"`
}

// ReadKeyFacts looks at the content of a key file before anybody connects with it.
// It fails as ParsePrivateKey does, and with ErrPublicKey.
//
//	facts, err := ssh.ReadKeyFacts(content)
func ReadKeyFacts(content []byte) (KeyFacts, error) {
	key, err := ParsePrivateKey(content, nil)
	switch {
	case err == nil:
		return KeyFacts{Algorithm: key.signer.PublicKey().Type()}, nil
	case errors.Is(err, ErrPassphraseRequired):
		return KeyFacts{Algorithm: encryptedAlgorithm(content), HasPassphrase: true}, nil
	case isPublicKey(content):
		return KeyFacts{}, ErrPublicKey
	default:
		return KeyFacts{}, err
	}
}

// encryptedAlgorithm reads the public key that the OpenSSH format keeps in the clear.
func encryptedAlgorithm(content []byte) string {
	_, err := gossh.ParsePrivateKey(content)
	var missing *gossh.PassphraseMissingError
	if errors.As(err, &missing) && missing.PublicKey != nil {
		return missing.PublicKey.Type()
	}
	return ""
}

func isPublicKey(content []byte) bool {
	// known_hosts and authorized_keys have options or names before the key, or many lines.
	_, _, options, rest, err := gossh.ParseAuthorizedKey(content)
	return err == nil && len(options) == 0 && len(rest) == 0
}
