package ssh

import (
	"context"
	"fmt"
	"slices"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// HostKey is the public key a server presented during the handshake.
//
//	slog.Info("host_key_presented", "fingerprint", key.Fingerprint)
type HostKey struct {
	// Algorithm is the SSH key type, for example "ssh-ed25519".
	Algorithm string
	// Fingerprint is the form ssh-keygen prints: "SHA256:" plus base64.
	Fingerprint string
	// Marshaled is the key in SSH wire format, for exact comparison and storage.
	Marshaled []byte
}

// HostKeyVerifier decides whether the host key a server presented is accepted.
// A nil error accepts it; any other error aborts the connection before a
// credential is sent, and reaches the caller of Dial wrapped in
// ErrHostKeyRejected. The call may block on a question to the user, because the
// handshake timeout is paused meanwhile. ctx is the one given to Dial: it ends
// when the caller gives up, not when the server hangs up. A server that left
// during the question is only noticed after the call returns, so an
// implementation that waits for the user should have its own limit.
//
//	dialer := ssh.NewDialer(network, ssh.AcceptAnyHostKey{})
type HostKeyVerifier interface {
	VerifyHostKey(ctx context.Context, endpoint Endpoint, key HostKey) error
}

// KnownHostKeyTyper is implemented by a HostKeyVerifier that remembers keys.
// The dialer asks it before the handshake, so that a server with several keys
// presents the remembered one. An error stops the connection as a refused key
// does.
//
//	var typer ssh.KnownHostKeyTyper = ssh.NewTrustOnFirstUse(known, confirmer)
type KnownHostKeyTyper interface {
	// KnownHostKeyType returns the HostKey.Algorithm of the remembered key, or
	// "" when there is none.
	KnownHostKeyType(ctx context.Context, endpoint Endpoint) (string, error)
}

// AcceptAnyHostKey trusts every server, which leaves connections open to
// impersonation. It exists for tests only: the application uses
// TrustOnFirstUse.
//
//	var verifier ssh.HostKeyVerifier = ssh.AcceptAnyHostKey{}
type AcceptAnyHostKey struct{}

// VerifyHostKey accepts the key without looking at it.
//
//	err := ssh.AcceptAnyHostKey{}.VerifyHostKey(ctx, endpoint, key) // always nil
func (AcceptAnyHostKey) VerifyHostKey(context.Context, Endpoint, HostKey) error {
	return nil
}

// hostKeyAlgorithms returns what to ask endpoint for: the type of the
// remembered key first, so that a key type the server gains is not mistaken for
// a changed key. The other types follow, so that a server that no longer has
// the remembered key still presents one, and is refused with ErrHostKeyMismatch.
func (d *Dialer) hostKeyAlgorithms(ctx context.Context, endpoint Endpoint) ([]string, error) {
	// The type OpenSSH prefers, so both show the same fingerprint at first use.
	preferred := gossh.KeyAlgoED25519
	if typer, remembers := d.verifier.(KnownHostKeyTyper); remembers {
		known, err := typer.KnownHostKeyType(ctx, endpoint)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrHostKeyRejected, err)
		}
		if known != "" {
			preferred = known
		}
	}
	return preferHostKeyType(preferred), nil
}

// preferHostKeyType lists the algorithms of plain keys, those of keyType first.
// Certificates are left out: nothing here checks who signed one, and its
// fingerprint changes with every renewal while the key inside stays.
func preferHostKeyType(keyType string) []string {
	// Old servers have nothing better than ssh-rsa, which x/crypto lists apart.
	all := append(gossh.SupportedAlgorithms().HostKeys, gossh.KeyAlgoRSA)
	plain := slices.DeleteFunc(all, func(algorithm string) bool { return strings.Contains(algorithm, "-cert-") })
	slices.SortStableFunc(plain, func(a, b string) int {
		return hostKeyRank(a, keyType) - hostKeyRank(b, keyType)
	})
	return plain
}

func hostKeyRank(algorithm, keyType string) int {
	if signsWithKeyType(algorithm, keyType) {
		return 0
	}
	return 1
}

// signsWithKeyType knows that an RSA key signs with several algorithms, while
// the others are named after their key type.
func signsWithKeyType(algorithm, keyType string) bool {
	if keyType == gossh.KeyAlgoRSA {
		return algorithm == gossh.KeyAlgoRSASHA256 || algorithm == gossh.KeyAlgoRSASHA512 || algorithm == keyType
	}
	return algorithm == keyType
}

func newHostKey(key gossh.PublicKey) HostKey {
	return HostKey{
		Algorithm:   key.Type(),
		Fingerprint: gossh.FingerprintSHA256(key),
		Marshaled:   key.Marshal(),
	}
}
