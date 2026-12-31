package host

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
)

const (
	selectAuthentication = `SELECT auth_method, key_path, agent_key, agent_key_name FROM hosts WHERE id = ?`
	updateAuthentication = `UPDATE hosts SET auth_method = ?, key_path = ?, agent_key = ?, agent_key_name = ? WHERE id = ?`
)

// AuthMethod is how a host authenticates.
//
//	method := host.KeyAuth
type AuthMethod string

// The ways a host can authenticate.
const (
	PasswordAuth AuthMethod = "password"
	KeyAuth      AuthMethod = "key"
	// UserAgentAuth is ssh-agent, which is not the agent that works on hosts.
	UserAgentAuth AuthMethod = "ssh-agent"
)

// ErrInvalidAuthentication means the method or key path cannot be saved.
var ErrInvalidAuthentication = errors.New("invalid authentication")

// Authentication is the method of a host and, for KeyAuth, where its private
// key file is or, for UserAgentAuth, which key it offers. It holds no secret.
//
//	authentication := host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/id_ed25519"}
type Authentication struct {
	Method  AuthMethod `json:"method"`
	KeyPath string     `json:"keyPath"`
	// AgentKey is the fingerprint of a key in ssh-agent. Empty offers all of them.
	AgentKey string `json:"agentKey"`
	// AgentKeyName is what the user calls that key, for when it is gone.
	AgentKeyName string `json:"agentKeyName"`
}

// normalized trims the path and drops what belongs to another method.
func (a Authentication) normalized() Authentication {
	switch a.Method {
	case PasswordAuth:
		return Authentication{Method: a.Method}
	case KeyAuth:
		return Authentication{Method: a.Method, KeyPath: strings.TrimSpace(a.KeyPath)}
	case UserAgentAuth:
		a.KeyPath = ""
	}
	return a
}

// saved is the authentication in the order of updateAuthentication.
func (a Authentication) saved(id ID) []any {
	return []any{a.Method, a.KeyPath, a.AgentKey, a.AgentKeyName, id}
}

func (a Authentication) validateAgentKey() error {
	if a.AgentKey == "" || strings.HasPrefix(a.AgentKey, "SHA256:") {
		return nil
	}
	return &AuthenticationError{"keyauth.invalid_agent_key", a.AgentKey, "a fingerprint that starts with SHA256:"}
}

// Validate reports why the authentication cannot be saved, as an
// *AuthenticationError. Whether the file exists is only checked on connecting.
//
//	err := host.Authentication{Method: host.KeyAuth}.Validate() // keyauth.path_required
func (a Authentication) Validate() error {
	switch {
	case a.Method == PasswordAuth:
		return nil
	case a.Method == UserAgentAuth:
		return a.validateAgentKey()
	case a.Method != KeyAuth:
		return &AuthenticationError{"keyauth.invalid_method", string(a.Method), `"password", "key" or "ssh-agent"`}
	case a.KeyPath == "":
		return &AuthenticationError{"keyauth.path_required", a.KeyPath, "the path of a private key file"}
	case !filepath.IsAbs(a.KeyPath) && !strings.HasPrefix(a.KeyPath, "~/"):
		return &AuthenticationError{"keyauth.path_relative", a.KeyPath, "an absolute path or one starting with ~/"}
	}
	return nil
}

// AuthenticationError is an Authentication that cannot be saved.
//
//	var failure *host.AuthenticationError
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type AuthenticationError struct {
	code     string
	value    string
	expected string
}

// Error names the received value and the expected format.
//
//	message := failure.Error()
func (e *AuthenticationError) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", ErrInvalidAuthentication, e.value, e.expected)
}

// Unwrap returns ErrInvalidAuthentication.
//
//	errors.Is(failure, host.ErrInvalidAuthentication)
func (e *AuthenticationError) Unwrap() error { return ErrInvalidAuthentication }

// FailureCode returns "keyauth.<code>".
//
//	failure.FailureCode() // "keyauth.path_required"
func (e *AuthenticationError) FailureCode() string { return e.code }

// FailureParams returns the received value for the translation.
//
//	failure.FailureParams() // {"value": "id_ed25519"}
func (e *AuthenticationError) FailureParams() map[string]string {
	return map[string]string{"value": e.value}
}

// Authentication returns how the host authenticates. It fails with ErrNotFound
// when the host is gone.
//
//	authentication, err := hosts.Authentication(ctx, saved.ID)
func (r *Repository) Authentication(ctx context.Context, id ID) (Authentication, error) {
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return Authentication{}, err
	}
	var read Authentication
	err = handle.QueryRowContext(ctx, selectAuthentication, id).Scan(
		&read.Method, &read.KeyPath, &read.AgentKey, &read.AgentKeyName)
	if errors.Is(err, sql.ErrNoRows) {
		return Authentication{}, notFound(id)
	}
	if err != nil {
		return Authentication{}, fmt.Errorf("read the authentication of host %q: %w", id, err)
	}
	return read, nil
}

// SetAuthentication saves how the host authenticates. It fails with
// ErrInvalidAuthentication or ErrNotFound.
//
//	err := hosts.SetAuthentication(ctx, saved.ID, host.Authentication{Method: host.PasswordAuth})
func (r *Repository) SetAuthentication(ctx context.Context, id ID, authentication Authentication) error {
	authentication = authentication.normalized()
	if err := authentication.Validate(); err != nil {
		return err
	}
	handle, err := r.database.Handle(ctx)
	if err != nil {
		return err
	}
	result, err := handle.ExecContext(ctx, updateAuthentication, authentication.saved(id)...)
	if err != nil {
		return fmt.Errorf("save the authentication of host %q: %w", id, err)
	}
	return requireChange(result, id)
}
