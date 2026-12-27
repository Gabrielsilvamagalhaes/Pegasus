package ssh

import (
	"context"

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

// AcceptAnyHostKey trusts every server, which leaves connections open to
// impersonation. It exists for the spike only: issue #7 replaces it with trust
// on first use.
//
//	var verifier ssh.HostKeyVerifier = ssh.AcceptAnyHostKey{}
type AcceptAnyHostKey struct{}

// VerifyHostKey accepts the key without looking at it.
//
//	err := ssh.AcceptAnyHostKey{}.VerifyHostKey(ctx, endpoint, key) // always nil
func (AcceptAnyHostKey) VerifyHostKey(context.Context, Endpoint, HostKey) error {
	return nil
}

func newHostKey(key gossh.PublicKey) HostKey {
	return HostKey{
		Algorithm:   key.Type(),
		Fingerprint: gossh.FingerprintSHA256(key),
		Marshaled:   key.Marshal(),
	}
}
