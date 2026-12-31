package session

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// UserAgent offers keys that stay in ssh-agent. *ssh.UserAgent implements it. It is
// not the agent that works on hosts.
//
//	var held session.UserAgent = ssh.NewUserAgent(&net.Dialer{}, os.Getenv("SSH_AUTH_SOCK"), watcher)
type UserAgent interface {
	// Credential offers the key with that fingerprint, or all of them for an empty one.
	Credential(ctx context.Context, fingerprint string) (ssh.HeldKeys, error)
}

// UserAgentError is why ssh-agent did not open a host. It names keys by their public
// comment.
//
//	var failure *session.UserAgentError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type UserAgentError struct {
	code string
	// name is the comment of the chosen key, empty for any.
	name string
	// count is how many keys the server refused.
	count int
	cause error
}

// Error names the key and the problem.
//
//	message := failure.Error()
func (e *UserAgentError) Error() string {
	return fmt.Sprintf("key %q of ssh-agent: %v", e.name, e.cause)
}

// Unwrap returns the underlying problem.
//
//	errors.Is(failure, ssh.ErrNoUserAgent)
func (e *UserAgentError) Unwrap() error { return e.cause }

// FailureCode returns "keyauth.<code>".
//
//	failure.FailureCode() // "keyauth.agent_missing"
func (e *UserAgentError) FailureCode() string { return e.code }

// FailureParams returns the key and the number of keys for the translation.
//
//	failure.FailureParams() // {"name": "ana@laptop", "count": "1"}
func (e *UserAgentError) FailureParams() map[string]string {
	return map[string]string{"name": e.name, "count": strconv.Itoa(e.count)}
}

// heldKeysOf asks held for what the host logs in with.
func heldKeysOf(ctx context.Context, held UserAgent, login host.Authentication) (ssh.HeldKeys, error) {
	keys, err := held.Credential(ctx, login.AgentKey)
	if err == nil {
		return keys, nil
	}
	code := "keyauth.agent_missing"
	if errors.Is(err, ssh.ErrNoHeldKey) {
		code = "keyauth.agent_empty"
		if login.AgentKey != "" {
			code = "keyauth.agent_key_gone"
		}
	}
	return ssh.HeldKeys{}, &UserAgentError{code: code, name: agentKeyName(login), cause: err}
}

// heldKeysRefused says that the server took none of the keys.
func heldKeysRefused(login host.Authentication, offered ssh.HeldKeys, rejection error) error {
	code := "keyauth.agent_rejected"
	if login.AgentKey != "" {
		code = "keyauth.agent_key_rejected"
	}
	return &UserAgentError{code: code, name: agentKeyName(login), count: offered.Count(), cause: rejection}
}

// agentKeyName falls back to the fingerprint, because a comment may be empty.
func agentKeyName(login host.Authentication) string {
	if login.AgentKeyName == "" {
		return login.AgentKey
	}
	return login.AgentKeyName
}
