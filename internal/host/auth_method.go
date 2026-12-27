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
	selectAuthentication = `SELECT auth_method, key_path FROM hosts WHERE id = ?`
	updateAuthentication = `UPDATE hosts SET auth_method = ?, key_path = ? WHERE id = ?`
)

// AuthMethod is how a host authenticates.
//
//	method := host.KeyAuth
type AuthMethod string

// The ways a host can authenticate.
const (
	PasswordAuth AuthMethod = "password"
	KeyAuth      AuthMethod = "key"
)

// ErrInvalidAuthentication means the method or key path cannot be saved.
var ErrInvalidAuthentication = errors.New("invalid authentication")

// Authentication is the method of a host and, for KeyAuth, where its private
// key file is. It holds no secret.
//
//	authentication := host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/id_ed25519"}
type Authentication struct {
	Method  AuthMethod `json:"method"`
	KeyPath string     `json:"keyPath"`
}

// normalized trims the path and drops it when no key is used.
func (a Authentication) normalized() Authentication {
	a.KeyPath = strings.TrimSpace(a.KeyPath)
	if a.Method == PasswordAuth {
		a.KeyPath = ""
	}
	return a
}

// Validate reports why the authentication cannot be saved, as an
// *AuthenticationError. Whether the file exists is only checked on connecting.
//
//	err := host.Authentication{Method: host.KeyAuth}.Validate() // keyauth.path_required
func (a Authentication) Validate() error {
	switch {
	case a.Method == PasswordAuth:
		return nil
	case a.Method != KeyAuth:
		return &AuthenticationError{"keyauth.invalid_method", string(a.Method), `"password" or "key"`}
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
	err = handle.QueryRowContext(ctx, selectAuthentication, id).Scan(&read.Method, &read.KeyPath)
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
	result, err := handle.ExecContext(ctx, updateAuthentication, authentication.Method, authentication.KeyPath, id)
	if err != nil {
		return fmt.Errorf("save the authentication of host %q: %w", id, err)
	}
	return requireChange(result, id)
}
