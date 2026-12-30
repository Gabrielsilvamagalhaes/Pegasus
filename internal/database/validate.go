package database

import (
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const maxNameLength = 100

// Conditions callers branch on with errors.Is.
var (
	// ErrInvalid means that a field cannot be saved as typed.
	ErrInvalid = errors.New("invalid database connection")
	// ErrNotFound means that no saved connection has the ID.
	ErrNotFound = errors.New("database connection not found")
)

// Failure is an error the user can act on, with a code the interface translates.
//
//	var failure *database.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code     string
	value    string
	expected string
	cause    error
}

// Error names the received value and the expected format.
//
//	failure.Error() // `invalid database connection: "0": expected a port of 1-65535`
func (f *Failure) Error() string {
	return fmt.Sprintf("%v: %q: expected %s", f.cause, f.value, f.expected)
}

// Unwrap returns ErrInvalid or ErrNotFound.
//
//	errors.Is(failure, database.ErrInvalid)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "database.<code>".
//
//	failure.FailureCode() // "database.invalid_port"
func (f *Failure) FailureCode() string { return "database." + f.code }

// FailureParams returns the received value for the translation.
//
//	failure.FailureParams() // {"value": "0"}
func (f *Failure) FailureParams() map[string]string { return map[string]string{"value": f.value} }

func invalid(field, value, expected string) error {
	return &Failure{code: "invalid_" + field, value: value, expected: expected, cause: ErrInvalid}
}

func notFound(id ID) error {
	return &Failure{code: "not_found", value: string(id), expected: "the ID of a saved connection", cause: ErrNotFound}
}

// Validate reports the first field that cannot be used, as a *Failure.
//
//	if err := details.Validate(); err != nil { return err }
func (d Details) Validate() error {
	if d.Name == "" || utf8.RuneCountInString(d.Name) > maxNameLength {
		return invalid("name", d.Name, "a name of 1-100 characters")
	}
	if d.Engine != MySQL {
		return invalid("engine", string(d.Engine), "mysql")
	}
	if err := d.validateReach(); err != nil {
		return err
	}
	if !dialable(d.Address, 1) {
		return invalid("address", d.Address, "a host name or IP address alone, without user, port or brackets")
	}
	if !dialable("localhost", d.Port) {
		return invalid("port", strconv.Itoa(d.Port), "a port of 1-65535")
	}
	if d.User == "" {
		return invalid("user", d.User, "the name of a user of the database")
	}
	return nil
}

func (d Details) validateReach() error {
	switch {
	case d.Reach != ThroughServer && d.Reach != Directly:
		return invalid("reach", string(d.Reach), "server or direct")
	case d.Reach == ThroughServer && d.HostID == "":
		return invalid("server", "", "the ID of a saved host")
	case d.Encryption != Verified && d.Encryption != OwnCertificate && d.Encryption != Unencrypted:
		return invalid("encryption", string(d.Encryption), "verified, own_certificate or none")
	case d.Encryption == OwnCertificate && d.Certificate == "":
		return invalid("certificate", "", "the path of a PEM file")
	}
	return nil
}

// dialable asks package ssh what an address is, so there is one rule for all of them.
func dialable(address string, port int) bool {
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: address, Port: port}, User: "probe"}
	return target.Validate() == nil
}
