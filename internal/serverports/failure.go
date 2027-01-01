package serverports

import (
	"fmt"
	"strconv"
)

// FailureKind is why a port was not shown or opened.
//
//	if failure.Kind == serverports.NoAnswer { offerToTryAgain() }
type FailureKind string

// The kinds of failure.
const (
	// Unreadable means that the server does not tell which ports listen.
	Unreadable FailureKind = "unreadable"
	// InvalidPort means that the number is no port. Nothing was opened.
	InvalidPort FailureKind = "invalid_port"
	// NoAnswer means that nothing listens there.
	NoAnswer FailureKind = "no_answer"
	// Forbidden means that the SSH server allows no tunnels.
	Forbidden FailureKind = "forbidden"
	// NoFreePort means that this computer had no number to give.
	NoFreePort FailureKind = "no_free_port"
	// NoSession means that no session to the server is open.
	NoSession FailureKind = "session_ended"
)

// Failure is an error that the user can act on.
//
//	var failure *serverports.Failure
//	if errors.As(err, &failure) { show(failure.Kind, failure.Port) }
type Failure struct {
	Kind FailureKind
	// Port is the one on the server, or 0.
	Port  int
	cause error
}

// Error names the kind and the port.
//
//	message := failure.Error() // `port 3000 of the server: no_answer: ...`
func (f *Failure) Error() string {
	return fmt.Sprintf("port %d of the server: %s: %v", f.Port, f.Kind, f.cause)
}

// Unwrap returns what was behind the failure, or nil.
//
//	errors.Is(failure, ssh.ErrTunnelForbidden)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode is the kind as a key of the interface, such as "serverports.no_answer".
//
//	failure.FailureCode()
func (f *Failure) FailureCode() string { return "serverports." + string(f.Kind) }

// FailureParams returns the values of the translation.
//
//	failure.FailureParams()["port"]
func (f *Failure) FailureParams() map[string]string {
	return map[string]string{"port": strconv.Itoa(f.Port)}
}
