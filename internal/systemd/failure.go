package systemd

import (
	"fmt"
	"strings"
)

// FailureKind is why systemd did not do what was asked.
//
//	if failure.Kind == systemd.NeedsPassword { askForIt() }
type FailureKind string

// The kinds of failure.
const (
	// NotSystemd means that something else starts the services of the server.
	NotSystemd FailureKind = "not_systemd"
	// NeedsPassword means that sudo wants the password of the user. Nothing changed.
	NeedsPassword FailureKind = "needs_password"
	// WrongPassword means that sudo refused the password. Nothing changed.
	WrongPassword FailureKind = "wrong_password"
	// NoSudo means that the user may not become root. Nothing changed.
	NoSudo FailureKind = "no_sudo"
	// Refused means that systemd said no, for the reason in Message.
	Refused FailureKind = "refused"
	// Unreadable means that the answer was cut or was not what Pegasus knows.
	Unreadable FailureKind = "unreadable"
	// InvalidUnit means that a service was not named as systemd names one. Nothing ran.
	InvalidUnit FailureKind = "invalid_unit"
)

// Failure is what every function of this package fails with, unless the connection does.
//
//	var failure *systemd.Failure
//	if errors.As(err, &failure) { show(failure.Kind, failure.Message) }
type Failure struct {
	Kind FailureKind
	// Message is what systemd said, or the value that was refused.
	Message string
}

// Error names the kind and what systemd said.
//
//	message := failure.Error()
func (f *Failure) Error() string { return fmt.Sprintf("systemd %s: %q", f.Kind, f.Message) }

// FailureCode is the kind as a key of the interface, such as "systemd.refused".
//
//	failure.FailureCode()
func (f *Failure) FailureCode() string { return "systemd." + string(f.Kind) }

// FailureParams returns what systemd said.
//
//	failure.FailureParams()["message"]
func (f *Failure) FailureParams() map[string]string { return map[string]string{"message": f.Message} }

// sudoRefusals are what sudo prints, in the order to look for them: after a wrong password
// it also says that it got none. The second of each pair is sudo-rs, the one of Ubuntu
// since 25.10.
var sudoRefusals = []struct {
	kind FailureKind
	said []string
}{
	{WrongPassword, []string{"sorry, try again", "authentication failed", "incorrect password attempt", "incorrect authentication attempt"}},
	{NoSudo, []string{"not in the sudoers file", "i'm afraid i can't do that", "is not allowed to execute", "may not run sudo", "sudo: not found", "sudo: command not found"}},
	{NeedsPassword, []string{"a password is required", "authentication is required", "no password was provided"}},
}

// failureOf is for an action that did not work.
func failureOf(output string) error {
	said := strings.ToLower(output)
	for _, refusal := range sudoRefusals {
		for _, words := range refusal.said {
			if strings.Contains(said, words) {
				return &Failure{Kind: refusal.kind}
			}
		}
	}
	return &Failure{Kind: Refused, Message: reasonIn(output)}
}

// reasonIn finds the line with the reason: the first time it is used, sudo prints a
// lecture before it, and systemctl ends with commands to type.
func reasonIn(output string) string {
	last := ""
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Failed to ") || strings.HasPrefix(line, "Job for ") {
			return line
		}
		if line != "" {
			last = line
		}
	}
	return last
}
