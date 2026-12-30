package mysql

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"strconv"

	driverlib "github.com/go-sql-driver/mysql"
)

// FailureKind is why something did not work.
//
//	if failure.Kind == mysql.LoginRefused { askForPassword() }
type FailureKind string

// The kinds of failure.
const (
	// Unreachable means that nothing answers at the address.
	Unreachable FailureKind = "unreachable"
	// LoginRefused means that the user or the password is wrong.
	LoginRefused FailureKind = "login_refused"
	// NotEncrypted means that TLS did not come about, or not with a certificate to trust.
	NotEncrypted FailureKind = "not_encrypted"
	// ConnectionLost means that the connection ended while it was in use.
	ConnectionLost FailureKind = "connection_lost"
	// Refused means that MySQL said no, for the reason in the message.
	Refused FailureKind = "refused"
	// TooSlow means that the time for an answer was over.
	TooSlow FailureKind = "too_slow"
	// Stopped means that the user stopped it.
	Stopped FailureKind = "stopped"
	// ReadOnly means that the connection is read only. Nothing was sent.
	ReadOnly FailureKind = "read_only"
	// EveryRow means that a query reaches every row of a table, and nobody confirmed it.
	EveryRow FailureKind = "every_row"
	// EmptyQuery means that there is no statement in the text.
	EmptyQuery FailureKind = "empty_query"
	// Busy means that the tab still runs a query.
	Busy FailureKind = "busy"
	// RowChanged means that a row is not as the user saw it. Nothing was applied.
	RowChanged FailureKind = "row_changed"
	// NoKey means that the table has no primary key to find a row by.
	NoKey FailureKind = "no_key"
	// NoTable means that the table is gone.
	NoTable FailureKind = "no_table"
	// UnknownOutcome means that the connection ended while the changes were being kept.
	UnknownOutcome FailureKind = "unknown_outcome"
)

// The errors of MySQL that mean more than what they say.
const (
	errorLogin         = 1045
	errorLoginPlugin   = 1698
	errorStopped       = 1317
	errorShutdown      = 1053
	errorReadOnly      = 1792
	errorExecutionTime = 3024
	errorKilled        = 1927
)

// The names of the Params that more than one kind has.
const (
	paramMessage = "message"
	paramTable   = "table"
)

// Failure is what this package fails with. It never holds a password.
//
//	var failure *mysql.Failure
//	if errors.As(err, &failure) { show(failure.Kind, failure.Params) }
type Failure struct {
	Kind FailureKind
	// Params say more, for the text that the user reads. "code" and "message" are those of MySQL.
	Params map[string]string
	cause  error
}

// Error names the kind and what is known.
//
//	message := failure.Error()
func (f *Failure) Error() string {
	if f.cause != nil {
		return fmt.Sprintf("mysql %s: %v", f.Kind, f.cause)
	}
	return fmt.Sprintf("mysql %s: %v", f.Kind, f.Params)
}

// Unwrap returns what the connection or the driver said, or nil.
//
//	errors.Is(failure, context.Canceled)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode is the kind as a key of the interface, such as "database.login_refused".
//
//	failure.FailureCode()
func (f *Failure) FailureCode() string { return "database." + string(f.Kind) }

// FailureParams returns Params.
//
//	failure.FailureParams()["message"]
func (f *Failure) FailureParams() map[string]string { return f.Params }

// with adds a parameter to a failure, and leaves any other error alone.
func with(err error, name, value string) error {
	var failure *Failure
	if !errors.As(err, &failure) {
		return err
	}
	params := map[string]string{name: value}
	maps.Copy(params, failure.Params)
	return &Failure{Kind: failure.Kind, Params: params, cause: failure.cause}
}

// dialError marks what happened before MySQL said anything.
type dialError struct{ cause error }

func (d *dialError) Error() string { return "reach the database: " + d.cause.Error() }
func (d *dialError) Unwrap() error { return d.cause }

// failureOf explains an error of a connection in use. It is nil for nil.
func failureOf(err error) error {
	var known *Failure
	var said *driverlib.MySQLError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &known):
		return err
	case errors.As(err, &said):
		return &Failure{Kind: kindOf(said), Params: paramsOf(said), cause: err}
	case errors.Is(err, context.DeadlineExceeded):
		return &Failure{Kind: TooSlow, cause: err}
	case errors.Is(err, context.Canceled):
		return &Failure{Kind: Stopped, cause: err}
	case isLost(err):
		return &Failure{Kind: ConnectionLost, cause: err}
	}
	return err
}

// openingFailure explains why no connection came about.
func openingFailure(err error, address string) error {
	var dial *dialError
	switch {
	case isAboutTLS(err):
		return &Failure{Kind: NotEncrypted, Params: map[string]string{paramMessage: err.Error()}, cause: err}
	case errors.As(err, &dial), isLost(err), errors.Is(err, context.DeadlineExceeded):
		return &Failure{Kind: Unreachable, Params: map[string]string{"address": address}, cause: err}
	}
	return failureOf(err)
}

func kindOf(said *driverlib.MySQLError) FailureKind {
	switch said.Number {
	case errorLogin, errorLoginPlugin:
		return LoginRefused
	case errorStopped:
		return Stopped
	case errorReadOnly:
		return ReadOnly
	case errorExecutionTime:
		return TooSlow
	case errorShutdown, errorKilled:
		return ConnectionLost
	}
	return Refused
}

func paramsOf(said *driverlib.MySQLError) map[string]string {
	return map[string]string{"code": strconv.Itoa(int(said.Number)), paramMessage: said.Message}
}

func isLost(err error) bool {
	var network net.Error
	return errors.Is(err, driver.ErrBadConn) || errors.Is(err, driverlib.ErrInvalidConn) ||
		errors.Is(err, sql.ErrConnDone) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, net.ErrClosed) || errors.Is(err, io.ErrClosedPipe) || errors.As(err, &network) ||
		errors.As(err, new(*dialError))
}

func isAboutTLS(err error) bool {
	return errors.Is(err, driverlib.ErrNoTLS) || errors.As(err, new(*tls.CertificateVerificationError)) ||
		errors.As(err, new(x509.UnknownAuthorityError)) || errors.As(err, new(x509.HostnameError)) ||
		errors.As(err, new(tls.AlertError)) || errors.As(err, new(tls.RecordHeaderError))
}
