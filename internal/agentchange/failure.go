package agentchange

import "errors"

// Conditions that callers branch on with errors.Is.
var (
	// ErrUnknownChange means that the change expired or was deleted.
	ErrUnknownChange = errors.New("the change is not kept anymore")
	// ErrNotKept means that the version to go back to was not kept.
	ErrNotKept = errors.New("the version is not kept")
)

// Failure is an error the user can act on, with the code the interface translates.
//
//	var failure *agentchange.Failure
//	if errors.As(err, &failure) { code := failure.FailureCode() }
type Failure struct {
	code  string
	cause error
}

func failed(code string, cause error) *Failure {
	return &Failure{code: "agentchanges." + code, cause: cause}
}

// Error names what went wrong. It quotes no content.
//
//	message := failure.Error()
func (f *Failure) Error() string { return f.cause.Error() }

// Unwrap returns the condition behind the failure.
//
//	errors.Is(failure, agentchange.ErrUnknownChange)
func (f *Failure) Unwrap() error { return f.cause }

// FailureCode returns "agentchanges.<code>".
//
//	failure.FailureCode() // "agentchanges.expired"
func (f *Failure) FailureCode() string { return f.code }

// FailureParams returns nil: the messages have no placeholders.
//
//	failure.FailureParams() // nil
func (f *Failure) FailureParams() map[string]string { return nil }
