package vault

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Conditions callers branch on with errors.Is.
var (
	// ErrNotFound means nothing is saved under the reference.
	ErrNotFound = errors.New("secret not found in the OS keyring")
	// ErrUnavailable means no keyring service answered.
	ErrUnavailable error = &Failure{code: "credentials.keyring_unavailable", problem: "no OS keyring available"}
	// ErrLocked means the keyring exists and was not unlocked.
	ErrLocked error = &Failure{code: "credentials.keyring_locked", problem: "the OS keyring is locked"}
	// ErrRefused means the keyring reported success but did not make the change,
	// as when the user dismisses its confirmation dialog.
	ErrRefused error = &Failure{code: "credentials.keyring_refused", problem: "the OS keyring did not make the change"}
	// ErrNotForgotten means a secret could not be removed from the keyring.
	ErrNotForgotten error = &Failure{code: "credentials.not_forgotten", problem: "secret still in the OS keyring"}
	// ErrOrphaned means an entry stayed in the keyring that no host refers to.
	ErrOrphaned error = &Failure{code: "credentials.orphaned", problem: "unused entry left in the OS keyring"}
)

// Failure is a keyring problem the user can act on. It carries a code the
// interface translates, and never a secret.
//
//	var failure *vault.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code    string
	problem string
}

// Error names the problem.
//
//	vault.ErrLocked.Error() // "the OS keyring is locked"
func (f *Failure) Error() string { return f.problem }

// FailureCode returns "credentials.<code>".
//
//	failure.FailureCode() // "credentials.keyring_locked"
func (f *Failure) FailureCode() string { return f.code }

// FailureParams returns nil: the messages have no placeholders of their own.
//
//	failure.FailureParams() // nil
func (f *Failure) FailureParams() map[string]string { return nil }

// SecretStore keeps secrets out of the application's own files. Keyring
// implements it over the OS keyring; there is no plain-file implementation.
//
//	var store vault.SecretStore = vault.NewKeyring()
type SecretStore interface {
	// Save replaces what is saved under ref. When it fails, nothing was saved.
	Save(ctx context.Context, ref host.SecretRef, secret Secret) error
	// Read fails with ErrNotFound when nothing is saved under ref.
	Read(ctx context.Context, ref host.SecretRef) (Secret, error)
	// Delete fails with ErrNotFound when nothing is saved under ref.
	Delete(ctx context.Context, ref host.SecretRef) error
}
