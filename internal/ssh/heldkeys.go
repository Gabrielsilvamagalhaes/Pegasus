package ssh

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// signingTimeout is as long as OpenSSH servers wait for a login by default.
const signingTimeout = 2 * time.Minute

// ErrNotSigned means ssh-agent did not sign: the user or the agent said no, nobody
// answered, or the user gave up.
//
//	if errors.Is(err, ssh.ErrNotSigned) { /* nothing was refused by the server */ }
var ErrNotSigned = errors.New("ssh-agent did not sign: expected a signature within 2 minutes")

// HeldKeys authenticates with keys that stay in ssh-agent. It holds no secret.
//
//	credential, err := held.Credential(ctx, fingerprint)
//	connection, err := dialer.Dial(ctx, target, credential)
type HeldKeys struct {
	agent *UserAgent
	// ctx is the one of the connection attempt: x/crypto passes none when it asks
	// for a signature.
	ctx  context.Context
	keys []gossh.PublicKey
}

// Count is how many keys the server is offered.
//
//	credential.Count() // 3
func (h HeldKeys) Count() int { return len(h.keys) }

// authMethods offers every key in one method, as the server counts them.
//
//nolint:unparam // the signature belongs to Credential
func (h HeldKeys) authMethods(deadline handshakeDeadline) ([]gossh.AuthMethod, error) {
	signers := make([]gossh.Signer, 0, len(h.keys))
	for _, key := range h.keys {
		signers = append(signers, &heldSigner{HeldKeys: h, key: key, deadline: deadline})
	}
	return []gossh.AuthMethod{gossh.PublicKeys(signers...)}, nil
}

// heldSigner asks ssh-agent for the signatures of one key.
type heldSigner struct {
	HeldKeys
	key gossh.PublicKey
	// deadline stands still while the user is asked.
	deadline handshakeDeadline
}

func (h *heldSigner) PublicKey() gossh.PublicKey { return h.key }

func (h *heldSigner) Sign(random io.Reader, data []byte) (*gossh.Signature, error) {
	return h.SignWithAlgorithm(random, data, "")
}

// SignWithAlgorithm implements gossh.AlgorithmSigner, which RSA keys need for SHA-2.
func (h *heldSigner) SignWithAlgorithm(_ io.Reader, data []byte, algorithm string) (*gossh.Signature, error) {
	h.deadline.clear()
	defer h.deadline.start()
	ctx, cancel := context.WithTimeout(h.ctx, signingTimeout)
	defer cancel()
	defer h.agent.watcher.SigningStarted(cancel)()
	var signature *gossh.Signature
	err := h.agent.ask(ctx, func(asked agent.ExtendedAgent) (err error) {
		signature, err = asked.SignWithFlags(h.key, data, signatureFlags(algorithm))
		return err
	})
	if err != nil {
		slog.Warn("held_key_not_signed", "algorithm", h.key.Type(), "error", err.Error())
		return nil, fmt.Errorf("%w: %w", ErrNotSigned, err)
	}
	return signature, nil
}

func signatureFlags(algorithm string) agent.SignatureFlags {
	switch algorithm {
	case gossh.KeyAlgoRSASHA256:
		return agent.SignatureFlagRsaSha256
	case gossh.KeyAlgoRSASHA512:
		return agent.SignatureFlagRsaSha512
	default:
		return 0
	}
}
