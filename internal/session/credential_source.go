package session

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// ErrNoMoreCredentials is what a CredentialSource returns when the server
// rejected everything it had to offer. Open then reports the rejection itself.
//
//	return nil, session.ErrNoMoreCredentials
var ErrNoMoreCredentials = errors.New("no more credentials to try")

// CredentialRequest asks a CredentialSource for the credential of one
// connection attempt.
//
//	request := session.CredentialRequest{Target: target, Attempt: 1}
type CredentialRequest struct {
	Target ssh.Target
	// Attempt counts from 1.
	Attempt int
	// Rejection is why the server refused the previous credential, and nil on
	// the first attempt.
	Rejection error
}

// CredentialSource is where a connection's authentication comes from: a form,
// the keyring, a key file. Open asks again after each rejection, so a source
// can fall back to another credential or prompt the user. It gives up by
// returning ErrNoMoreCredentials; any other error aborts Open as is.
//
//	id, err := sessions.Open(ctx, session.OpenRequest{Credentials: source, Target: target, Size: size})
type CredentialSource interface {
	Credential(ctx context.Context, request CredentialRequest) (ssh.Credential, error)
}

// TypedPassword is the CredentialSource of a password the user just typed. It
// is offered once: after a rejection the user has to type another.
//
//	source := session.TypedPassword{Password: ssh.Password(typed)}
type TypedPassword struct {
	Password ssh.Password
}

// Credential returns the password on the first attempt only.
//
//	credential, err := source.Credential(ctx, session.CredentialRequest{Attempt: 1})
func (t TypedPassword) Credential(_ context.Context, request CredentialRequest) (ssh.Credential, error) {
	if request.Rejection != nil {
		return nil, ErrNoMoreCredentials
	}
	return t.Password, nil
}
