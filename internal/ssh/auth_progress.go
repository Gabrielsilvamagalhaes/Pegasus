package ssh

import (
	"fmt"
	"slices"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// authProgress watches one handshake to tell a rejected credential from every
// other failure, for which x/crypto exports no error.
type authProgress struct {
	passwordRejected bool
}

// observe is a gossh.ClientConfig.AuthCallback, called between two methods.
// Returning nothing leaves the choice of the next method to x/crypto.
func (p *authProgress) observe(attempt *gossh.ClientAuthContext) (gossh.AuthMethod, error) {
	p.passwordRejected = slices.Contains(attempt.TriedMethods, "password")
	return nil, nil
}

// classify marks err with ErrAuthRejected when the server refused the
// credential. Message 51 is SSH_MSG_USERAUTH_FAILURE: x/crypto calls it
// unexpected when a server refuses keyboard-interactive without a prompt, as
// OpenSSH without PAM does.
func (p *authProgress) classify(err error) error {
	reason := err.Error()
	if p.passwordRejected || strings.Contains(reason, "unable to authenticate") ||
		strings.Contains(reason, "unexpected message type 51") {
		return fmt.Errorf("%w: %w", ErrAuthRejected, err)
	}
	return err
}
