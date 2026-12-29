package ssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// HostKeyAnswerLimit bounds how long one connection attempt waits for the user
// to confirm a host key, including the wait for an earlier question. It stays
// below the 120 seconds after which OpenSSH hangs up on a client that has not
// logged in (LoginGraceTime), so a key confirmed in time can still be used.
//
//	ctx, cancel := context.WithTimeout(ctx, ssh.HostKeyAnswerLimit)
const HostKeyAnswerLimit = 100 * time.Second

// Reasons a host key is refused, which callers branch on with errors.Is. The
// errors that wrap them are of type *HostKeyFailure.
var (
	// ErrHostKeyMismatch means the server presented another key than the one
	// stored for its endpoint.
	ErrHostKeyMismatch = errors.New("SSH host key changed")
	// ErrHostKeyDeclined means the user did not trust an unknown key.
	ErrHostKeyDeclined = errors.New("SSH host key declined")
	// ErrHostKeyUnanswered means nobody answered within HostKeyAnswerLimit.
	ErrHostKeyUnanswered = errors.New("SSH host key not confirmed in time")
	// ErrHostKeyStorage means the stored keys could not be read or written.
	ErrHostKeyStorage = errors.New("SSH host key storage failed")
	// ErrHostKeyUnreadable means the entry stored for the endpoint is not a
	// key. It blocks the endpoint until the user forgets the entry.
	ErrHostKeyUnreadable = errors.New("SSH host key stored but unreadable")
	// ErrHostCertificate means the server identified itself with a host
	// certificate and offered no plain key, which is all Pegasus trusts.
	ErrHostCertificate = errors.New("SSH host certificate not accepted")
	// ErrHostKeyRevoked means the known_hosts file of the user revokes the key.
	ErrHostKeyRevoked = errors.New("SSH host key revoked")
)

// ErrUnknownHostKey is what KnownHosts.Find returns for an endpoint without a
// stored key.
//
//	if errors.Is(err, ssh.ErrUnknownHostKey) { /* ask the user */ }
var ErrUnknownHostKey = errors.New("no SSH host key stored")

// HostKeyFailure is a refused host key as the user has to understand it. It
// carries a code the interface translates, without knowing the interface.
//
//	var failure *ssh.HostKeyFailure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type HostKeyFailure struct {
	code   string
	params map[string]string
	cause  error
}

// Error returns the reason and the received and expected values.
//
//	failure.Error() // `SSH host key changed: web:22 presented "SHA256:b", expected the stored "SHA256:a"`
func (f *HostKeyFailure) Error() string { return f.cause.Error() }

// Unwrap returns what wraps the reason, for example ErrHostKeyMismatch.
//
//	errors.Is(failure, ssh.ErrHostKeyMismatch)
func (f *HostKeyFailure) Unwrap() error { return f.cause }

// FailureCode returns "hostkey.<code>".
//
//	failure.FailureCode() // "hostkey.mismatch"
func (f *HostKeyFailure) FailureCode() string { return f.code }

// FailureParams returns the values the translation shows. For a mismatch they
// are endpoint, known and presented, the last two being fingerprints.
//
//	failure.FailureParams()["presented"] // "SHA256:..."
func (f *HostKeyFailure) FailureParams() map[string]string { return f.params }

func hostKeyMismatch(endpoint Endpoint, known, presented HostKey) error {
	failure := refusedHostKey("hostkey.mismatch", ErrHostKeyMismatch, endpoint, presented,
		fmt.Sprintf("the stored %q", known.Fingerprint))
	failure.params["known"] = known.Fingerprint
	return failure
}

// userFileMismatch is a mismatch that only the user can solve, in their own file.
func userFileMismatch(endpoint Endpoint, known, presented HostKey) error {
	failure := refusedHostKey("hostkey.user_file_mismatch", ErrHostKeyMismatch, endpoint, presented,
		fmt.Sprintf("%q from the known_hosts file", known.Fingerprint))
	failure.params["known"] = known.Fingerprint
	failure.params["entry"] = knownHostsName(endpoint)
	return failure
}

func hostKeyRevoked(endpoint Endpoint, presented HostKey) error {
	return refusedHostKey("hostkey.revoked", ErrHostKeyRevoked, endpoint, presented,
		"a key that the known_hosts file does not revoke")
}

func hostKeyDeclined(endpoint Endpoint, presented HostKey) error {
	return refusedHostKey("hostkey.declined", ErrHostKeyDeclined, endpoint, presented, "the user to trust it")
}

func hostKeyUnanswered(endpoint Endpoint, presented HostKey) error {
	return refusedHostKey("hostkey.unanswered", ErrHostKeyUnanswered, endpoint, presented,
		fmt.Sprintf("an answer within %s", HostKeyAnswerLimit))
}

func endpointParam(endpoint Endpoint) map[string]string {
	return map[string]string{"endpoint": endpoint.String()}
}

func hostCertificateOnly(endpoint Endpoint, offered ...string) error {
	return &HostKeyFailure{
		code:   "hostkey.certificate",
		params: endpointParam(endpoint),
		cause:  fmt.Errorf("%w: %s offered %q, expected a plain host key", ErrHostCertificate, endpoint, offered),
	}
}

func refusedHostKey(code string, reason error, endpoint Endpoint, presented HostKey, expected string) *HostKeyFailure {
	return &HostKeyFailure{
		code:   code,
		params: map[string]string{"endpoint": endpoint.String(), "presented": presented.Fingerprint},
		cause:  fmt.Errorf("%w: %s presented %q, expected %s", reason, endpoint, presented.Fingerprint, expected),
	}
}

// KnownHosts keeps the confirmed key of each endpoint. *KnownHostStore
// implements it.
//
//	var known ssh.KnownHosts = ssh.NewKnownHostStore(database)
type KnownHosts interface {
	// Find returns the stored key, ErrUnknownHostKey when there is none, or
	// ErrHostKeyUnreadable when what is stored is not a key.
	Find(ctx context.Context, endpoint Endpoint) (HostKey, error)
	// AddIfUnknown stores key unless the endpoint already has one, which it
	// leaves as it is.
	AddIfUnknown(ctx context.Context, endpoint Endpoint, key HostKey) error
}

// HostKeyConfirmer asks the user whether to trust the key of an endpoint that
// has none stored. TrustOnFirstUse asks one question at a time. A confirmer
// returns when ctx ends, and only an explicit yes from the user is true.
//
//	trusted, err := confirmer.ConfirmHostKey(ctx, endpoint, key)
type HostKeyConfirmer interface {
	ConfirmHostKey(ctx context.Context, endpoint Endpoint, key HostKey) (bool, error)
}

// TrustOnFirstUse is the HostKeyVerifier of the application. It accepts the
// stored key silently, refuses any other with ErrHostKeyMismatch, and asks the
// user about an endpoint it does not know, unless AlsoTrusting names where the
// user already confirmed it. It is safe for concurrent use.
//
//	dialer := ssh.NewDialer(network, ssh.NewTrustOnFirstUse(known, confirmer))
type TrustOnFirstUse struct {
	known     KnownHosts
	confirmer HostKeyConfirmer
	// confirmed is nil when only the user can vouch for a new key.
	confirmed UserKnownHosts
	// asking holds a token while a question is open.
	asking chan struct{}
}

// NewTrustOnFirstUse returns a verifier that compares with the keys in known
// and asks confirmer about new ones.
//
//	verifier := ssh.NewTrustOnFirstUse(ssh.NewKnownHostStore(database), confirmer)
func NewTrustOnFirstUse(known KnownHosts, confirmer HostKeyConfirmer) *TrustOnFirstUse {
	return &TrustOnFirstUse{known: known, confirmer: confirmer, asking: make(chan struct{}, 1)}
}

// VerifyHostKey returns nil only for the key stored for the endpoint, which may
// be stored during the call because the user confirmed it. It waits for the
// user for at most HostKeyAnswerLimit.
//
//	err := verifier.VerifyHostKey(ctx, endpoint, key)
func (t *TrustOnFirstUse) VerifyHostKey(ctx context.Context, endpoint Endpoint, key HostKey) error {
	err := t.compare(ctx, endpoint, key)
	if !errors.Is(err, ErrUnknownHostKey) {
		return err
	}
	if err := t.adopt(ctx, endpoint, key); !errors.Is(err, ErrUnknownHostKey) {
		return err
	}
	limited, cancel := context.WithTimeoutCause(ctx, HostKeyAnswerLimit, hostKeyUnanswered(endpoint, key))
	defer cancel()
	select {
	case t.asking <- struct{}{}:
		defer func() { <-t.asking }()
		return t.learn(limited, endpoint, key)
	case <-limited.Done():
		return context.Cause(limited)
	}
}

// KnownHostKeyType returns the type of the key stored for endpoint, or else of
// one the user confirmed with OpenSSH, or "" when there is none.
//
//	keyType, err := verifier.KnownHostKeyType(ctx, endpoint) // "ssh-ed25519"
func (t *TrustOnFirstUse) KnownHostKeyType(ctx context.Context, endpoint Endpoint) (string, error) {
	known, err := t.known.Find(ctx, endpoint)
	if errors.Is(err, ErrUnknownHostKey) {
		return t.confirmedKeyType(ctx, endpoint), nil
	}
	return known.Algorithm, err
}

// learn runs while no other question is open.
func (t *TrustOnFirstUse) learn(ctx context.Context, endpoint Endpoint, key HostKey) error {
	// The question this one waited for may have been about the same endpoint.
	if err := t.compare(ctx, endpoint, key); !errors.Is(err, ErrUnknownHostKey) {
		return err
	}
	trusted, err := t.confirmer.ConfirmHostKey(ctx, endpoint, key)
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	if err != nil {
		return fmt.Errorf("ask about the host key of %s: %w", endpoint, err)
	}
	if !trusted {
		return hostKeyDeclined(endpoint, key)
	}
	return t.remember(ctx, endpoint, key, "user")
}

// remember stores a key that source vouched for.
func (t *TrustOnFirstUse) remember(ctx context.Context, endpoint Endpoint, key HostKey, source string) error {
	if err := t.known.AddIfUnknown(ctx, endpoint, key); err != nil {
		return err
	}
	slog.Info("host_key_trusted", "endpoint", endpoint.String(), "fingerprint", key.Fingerprint, "source", source)
	// Another process may have stored a key first, and then that one counts.
	return t.compare(ctx, endpoint, key)
}

// compare returns nil for the stored key, ErrUnknownHostKey when there is none
// and ErrHostKeyMismatch for any other.
func (t *TrustOnFirstUse) compare(ctx context.Context, endpoint Endpoint, key HostKey) error {
	known, err := t.known.Find(ctx, endpoint)
	if err != nil {
		return err
	}
	if !bytes.Equal(known.Marshaled, key.Marshaled) {
		slog.Warn("host_key_mismatch", "endpoint", endpoint.String(),
			"known", known.Fingerprint, "presented", key.Fingerprint)
		return hostKeyMismatch(endpoint, known, key)
	}
	return nil
}
