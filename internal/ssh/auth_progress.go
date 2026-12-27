package ssh

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	gossh "golang.org/x/crypto/ssh"
)

// authProgress watches one handshake to tell a rejected credential from every
// other failure, for which x/crypto exports no error.
type authProgress struct {
	// passwordFailed also covers a connection that broke while the password
	// was being checked, so it proves nothing without a later answer.
	passwordFailed bool
}

// observe is a gossh.ClientConfig.AuthCallback, called between two methods.
// Returning nothing leaves the choice of the next method to x/crypto.
func (p *authProgress) observe(attempt *gossh.ClientAuthContext) (gossh.AuthMethod, error) {
	p.passwordFailed = slices.Contains(attempt.TriedMethods, "password")
	return nil, nil
}

// classify marks err with ErrAuthRejected when the server refused the
// credential, and leaves timeouts and dropped connections as they are.
func (p *authProgress) classify(err error) error {
	// A prompt that arrives after the password failed shows the connection
	// was alive, so the failure was the server's answer.
	askedAgain := p.passwordFailed && errors.Is(err, errUnsupportedChallenge)
	if askedAgain || isAuthFailureAnswer(err) {
		return fmt.Errorf("%w: %w", ErrAuthRejected, err)
	}
	return err
}

// isAuthFailureAnswer reports whether err comes from the server's answer to
// the last method. x/crypto says "unable to authenticate" only then: when the
// last method ended in a network error it returns that error. Message 51 is
// SSH_MSG_USERAUTH_FAILURE, which x/crypto calls unexpected when a server
// refuses keyboard-interactive without a prompt, as OpenSSH without PAM does.
func isAuthFailureAnswer(err error) bool {
	reason := err.Error()
	return strings.Contains(reason, "unable to authenticate") ||
		strings.Contains(reason, "unexpected message type 51") ||
		isTooManyFailures(reason)
}

// isTooManyFailures recognizes a server that refuses a credential by hanging
// up, as OpenSSH does when the refusal reaches MaxAuthTries (issue #5). It says
// so in the disconnect message, which a timeout or a dropped connection lacks.
// OpenSSH writes the sentence with a capital letter, x/crypto without.
func isTooManyFailures(reason string) bool {
	return strings.Contains(reason, "ssh: disconnect, reason 2:") &&
		strings.Contains(strings.ToLower(reason), "too many authentication failures")
}
