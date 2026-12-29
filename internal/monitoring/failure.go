package monitoring

import "fmt"

// FailureKind is why a server cannot be monitored.
//
//	if failure.Kind == monitoring.NotLinux { explainSystem(failure.Said) }
type FailureKind string

// The kinds of failure.
const (
	// NotLinux means that the server runs the system in Said, which has no /proc to read.
	NotLinux FailureKind = "not_linux"
	// Unreadable means that a part, named by Said, was not there or not as Linux writes it.
	Unreadable FailureKind = "unreadable"
)

// Failure is what Read fails with, unless the connection does.
//
//	var failure *monitoring.Failure
//	if errors.As(err, &failure) { show(failure.Kind, failure.Said) }
type Failure struct {
	Kind FailureKind
	Said string
}

// Error names the kind and what is behind it.
//
//	message := failure.Error()
func (f *Failure) Error() string { return fmt.Sprintf("monitoring %s: %q", f.Kind, f.Said) }

// FailureCode is the kind as a key of the interface, such as "monitoring.not_linux".
//
//	failure.FailureCode()
func (f *Failure) FailureCode() string { return "monitoring." + string(f.Kind) }

// FailureParams returns the system, or the part that could not be read.
//
//	failure.FailureParams()["said"]
func (f *Failure) FailureParams() map[string]string { return map[string]string{"said": f.Said} }
