package host

import (
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const (
	maxNameLength = 100
	maxTagLength  = 40
)

// Conditions callers branch on with errors.Is.
var (
	// ErrInvalidHost means a field cannot be saved as typed.
	ErrInvalidHost = errors.New("invalid host")
	// ErrNotFound means no saved host has the ID.
	ErrNotFound = errors.New("host not found")
)

// Failure is an error the user can act on. It carries a code the interface
// translates and the value that was received, without knowing the interface.
//
//	var failure *host.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code     string
	value    string
	expected string
	cause    error
}

// Error names the received value and the expected format.
//
//	message := failure.Error() // `invalid host: port "0": expected 1-65535`
func (f *Failure) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", f.cause, f.value, f.expected)
}

// Unwrap returns ErrInvalidHost or ErrNotFound.
//
//	errors.Is(failure, host.ErrInvalidHost)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "hosts.<code>".
//
//	failure.FailureCode() // "hosts.invalid_port"
func (f *Failure) FailureCode() string { return f.code }

// FailureParams returns the received value for the translation.
//
//	failure.FailureParams() // {"value": "0"}
func (f *Failure) FailureParams() map[string]string {
	return map[string]string{"value": f.value}
}

func invalid(field, value, expected string) error {
	return &Failure{code: "hosts.invalid_" + field, value: value, expected: field + " " + expected, cause: ErrInvalidHost}
}

func notFound(id ID) error {
	return &Failure{code: "hosts.not_found", value: string(id), expected: "the ID of a saved host", cause: ErrNotFound}
}

// Validate reports the first field that cannot be saved, as a *Failure.
//
//	if err := details.Validate(); err != nil { return err }
func (d Details) Validate() error {
	if d.Name == "" || utf8.RuneCountInString(d.Name) > maxNameLength {
		return invalid("name", d.Name, "of 1-100 characters")
	}
	if !dialable(d.Address, DefaultPort, "probe") {
		return invalid("address", d.Address, "as a host name or IP alone, without user, port or brackets")
	}
	if !dialable("localhost", d.Port, "probe") {
		return invalid("port", strconv.Itoa(d.Port), "1-65535")
	}
	if !dialable("localhost", DefaultPort, d.User) {
		return invalid("user", d.User, "as a login name")
	}
	for _, tag := range d.Tags {
		if utf8.RuneCountInString(string(tag)) > maxTagLength {
			return invalid("tag", string(tag), "of at most 40 characters")
		}
	}
	return nil
}

// dialable asks package ssh, so a host that saves is one that can be dialed.
// The caller probes one field at a time, with valid values in the others.
func dialable(address string, port int, user string) bool {
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: address, Port: port}, User: user}
	return target.Validate() == nil
}
