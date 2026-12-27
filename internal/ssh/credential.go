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
	authMethods() ([]gossh.AuthMethod, error)
}

// Password authenticates with a login password. It formats as "[redacted]"
// so that printing or logging a struct that holds one cannot leak it.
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

// authMethods offers keyboard-interactive too, because servers that log in
// through PAM often disable the plain password method. The error is always nil
// here, but reading a key can fail.
//
//nolint:unparam // the signature belongs to Credential
func (p Password) authMethods() ([]gossh.AuthMethod, error) {
	return []gossh.AuthMethod{
		gossh.Password(string(p)),
		gossh.KeyboardInteractive(p.answerChallenge),
	}, nil
}

// answerChallenge answers a lone hidden prompt only. Anything else, such as a
// one-time code, must not receive the password.
func (p Password) answerChallenge(_, _ string, questions []string, echos []bool) ([]string, error) {
	if len(questions) == 0 {
		return nil, nil
	}
	if len(questions) != 1 || echos[0] {
		return nil, errUnsupportedChallenge
	}
	return []string{string(p)}, nil
}
