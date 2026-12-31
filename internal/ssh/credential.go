package ssh

import (
	"errors"
	"log/slog"

	gossh "golang.org/x/crypto/ssh"
)

const redactedSecret = "[redacted]"

var errUnsupportedChallenge = errors.New("server asked for more than a password: expected a single hidden prompt")

// Credential is what one connection attempt authenticates with. The method is
// unexported so x/crypto stays inside this package: a new kind of credential
// is a new file here.
//
//	var credential ssh.Credential = ssh.Password(typed)
type Credential interface {
	// authMethods is called once per handshake. A method that waits for the user
	// clears the deadline meanwhile.
	authMethods(deadline handshakeDeadline) ([]gossh.AuthMethod, error)
}

// Password authenticates with a login password. It prints, logs and encodes as
// "[redacted]", also inside another struct, so none of those can leak it.
// Decoding JSON into one keeps the real value: that is how the frontend sends it.
//
//	connection, err := dialer.Dial(ctx, target, ssh.Password(typed))
type Password string

// String hides the password from fmt verbs.
//
//	fmt.Sprint(ssh.Password("s3cret")) // "[redacted]"
func (p Password) String() string { return redactedSecret }

// GoString hides the password from the %#v verb.
//
//	fmt.Sprintf("%#v", ssh.Password("s3cret")) // "[redacted]"
func (p Password) GoString() string { return redactedSecret }

// LogValue hides the password from slog.
//
//	slog.Info("event", "password", password) // password=[redacted]
func (p Password) LogValue() slog.Value { return slog.StringValue(redactedSecret) }

// MarshalText hides the password from encoding/json, and so from slog when a
// logged struct holds one.
//
//	json.Marshal(ssh.Password("s3cret")) // "[redacted]"
func (p Password) MarshalText() ([]byte, error) { return []byte(redactedSecret), nil }

// authMethods offers keyboard-interactive too, because servers that log in
// through PAM often disable the plain password method. The error is always nil
// here, but reading a key can fail.
//
//nolint:unparam // the signature belongs to Credential
func (p Password) authMethods(handshakeDeadline) ([]gossh.AuthMethod, error) {
	offer := &passwordOffer{password: p}
	return []gossh.AuthMethod{
		gossh.PasswordCallback(offer.sendAsPassword),
		gossh.KeyboardInteractive(offer.answerChallenge),
	}, nil
}

// passwordOffer sends the password at most once per connection attempt. A
// server that asks again wants something else, such as a one-time code.
type passwordOffer struct {
	password Password
	sent     bool
}

func (o *passwordOffer) sendAsPassword() (string, error) {
	o.sent = true
	return string(o.password), nil
}

// answerChallenge answers a lone hidden prompt. It cannot tell what the prompt
// asks for, so a server that asks for a code before any password gets the
// password.
func (o *passwordOffer) answerChallenge(_, _ string, questions []string, echos []bool) ([]string, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	if o.sent || len(questions) != 1 || echos[0] {
		return nil, errUnsupportedChallenge
	}
	o.sent = true
	return []string{string(o.password)}, nil
}
