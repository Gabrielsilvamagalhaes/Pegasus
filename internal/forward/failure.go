package forward

import (
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const maxLabelLength = 100

// Conditions callers branch on with errors.Is.
var (
	// ErrInvalidForward means a field cannot be saved as typed.
	ErrInvalidForward = errors.New("invalid forward")
	// ErrNotFound means no saved forward has the ID.
	ErrNotFound = errors.New("forward not found")
	// ErrNoSession means the host has no live session to carry a forward.
	ErrNoSession = errors.New("no connected session")
	// ErrPortInUse means another program already listens on the local port.
	ErrPortInUse = errors.New("local port already in use")
	// ErrClosed means the Runner was closed.
	ErrClosed = errors.New("forward runner is closed")
)

// Failure is an error the user can act on, with the code the interface
// translates and the values of its message.
//
//	var failure *forward.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code   string
	params map[string]string
	cause  error
}

// Error names the received values and what went wrong.
//
//	message := failure.Error() // `local port already in use: map[port:8080]`
func (f *Failure) Error() string { return fmt.Sprintf("%v: %v", f.cause, f.params) }

// Unwrap returns the condition behind the failure.
//
//	errors.Is(failure, forward.ErrPortInUse)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "forward.<code>".
//
//	failure.FailureCode() // "forward.port_in_use"
func (f *Failure) FailureCode() string { return f.code }

// FailureParams returns the values of the translation.
//
//	failure.FailureParams() // {"port": "8080"}
func (f *Failure) FailureParams() map[string]string { return f.params }

func invalid(field, value, expected string) error {
	cause := fmt.Errorf("%w: %s %q: expected %s", ErrInvalidForward, field, value, expected)
	return &Failure{code: "forward.invalid_" + field, params: map[string]string{"value": value}, cause: cause}
}

func notFound(id ID) error {
	return &Failure{code: "forward.not_found", params: map[string]string{"value": string(id)}, cause: ErrNotFound}
}

// Validate reports the first field that cannot be saved, as a *Failure.
//
//	if err := details.Validate(); err != nil { return err }
func (d Details) Validate() error {
	if d.Label == "" || utf8.RuneCountInString(d.Label) > maxLabelLength {
		return invalid("label", d.Label, "1-100 characters")
	}
	if !validPort(d.LocalPort) {
		return invalid("local_port", strconv.Itoa(d.LocalPort), "1-65535")
	}
	if !validPort(d.RemotePort) {
		return invalid("remote_port", strconv.Itoa(d.RemotePort), "1-65535")
	}
	// Package ssh decides what a host name is; port and user are valid probes.
	probe := ssh.Target{Endpoint: ssh.Endpoint{Address: d.RemoteHost, Port: 1}, User: "probe"}
	if probe.Validate() != nil {
		return invalid("remote_host", d.RemoteHost, "a host name or IP alone, without port or brackets")
	}
	return nil
}

func validPort(port int) bool { return port >= 1 && port <= 65535 }
