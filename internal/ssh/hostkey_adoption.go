package ssh

import (
	"bytes"
	"context"
	"log/slog"
	"slices"

	gossh "golang.org/x/crypto/ssh"
)

// AlsoTrusting makes the verifier accept, without a question, a new key that the
// user already confirmed with OpenSSH. The key is stored like any confirmed one,
// and from then on only the stored key counts (issue #31).
//
//	verifier := ssh.NewTrustOnFirstUse(known, confirmer).AlsoTrusting(ssh.NewUserKnownHostsFile(path))
func (t *TrustOnFirstUse) AlsoTrusting(confirmed UserKnownHosts) *TrustOnFirstUse {
	t.confirmed = confirmed
	return t
}

// adopt stores a key the user confirmed with OpenSSH. It returns
// ErrUnknownHostKey when only the user can decide. An endpoint that is listed
// with other keys is refused as ssh refuses it: a question would make a changed
// key look like a new server.
func (t *TrustOnFirstUse) adopt(ctx context.Context, endpoint Endpoint, key HostKey) error {
	listed := t.confirmedKeys(ctx, endpoint)
	isPresented := func(other HostKey) bool { return bytes.Equal(other.Marshaled, key.Marshaled) }
	switch {
	case slices.ContainsFunc(listed.Revoked, isPresented):
		slog.Warn("host_key_revoked", "endpoint", endpoint.String(), "presented", key.Fingerprint)
		return hostKeyRevoked(endpoint, key)
	case len(listed.Trusted) == 0:
		return ErrUnknownHostKey
	case slices.ContainsFunc(listed.Trusted, isPresented):
		return t.remember(ctx, endpoint, key, "known_hosts")
	default:
		slog.Warn("host_key_mismatch", "endpoint", endpoint.String(),
			"known", listed.Trusted[0].Fingerprint, "presented", key.Fingerprint)
		return userFileMismatch(endpoint, listed.Trusted[0], key)
	}
}

// confirmedKeys treats a file that cannot be read as an empty one: the user is
// then asked, as without the file.
func (t *TrustOnFirstUse) confirmedKeys(ctx context.Context, endpoint Endpoint) UserHostKeys {
	if t.confirmed == nil {
		return UserHostKeys{}
	}
	listed, err := t.confirmed.KeysOf(ctx, endpoint)
	if err != nil {
		slog.Warn("user_known_hosts_unreadable", "error", err.Error())
		return UserHostKeys{}
	}
	return listed
}

// confirmedKeyType prefers the type a new server is asked for anyway.
func (t *TrustOnFirstUse) confirmedKeyType(ctx context.Context, endpoint Endpoint) string {
	listed := t.confirmedKeys(ctx, endpoint).Trusted
	if len(listed) == 0 {
		return ""
	}
	isPreferred := func(key HostKey) bool { return key.Algorithm == gossh.KeyAlgoED25519 }
	if slices.ContainsFunc(listed, isPreferred) {
		return gossh.KeyAlgoED25519
	}
	return listed[0].Algorithm
}
