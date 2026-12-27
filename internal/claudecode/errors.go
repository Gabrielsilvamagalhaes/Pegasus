package claudecode

import (
	"context"
	"errors"
	"fmt"
)

// CommandError is a `claude` command that failed or did not end in time.
//
//	var failed *claudecode.CommandError
//	if errors.As(err, &failed) { show(failed.Output) }
type CommandError struct {
	Command string
	// Output is what the command printed, cut to a readable size.
	Output string
	Err    error
}

// Error names the command and why it failed.
//
//	err.Error() // "run claude mcp get pegasus: exit status 1"
func (e *CommandError) Error() string { return fmt.Sprintf("run %s: %v", e.Command, e.Err) }

// Unwrap returns the cause.
//
//	errors.Is(err, context.DeadlineExceeded)
func (e *CommandError) Unwrap() error { return e.Err }

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.command_failed"
func (e *CommandError) FailureCode() string {
	if errors.Is(e.Err, context.DeadlineExceeded) {
		return "claudecode.timed_out"
	}
	return "claudecode.command_failed"
}

// FailureParams returns the command and its output.
//
//	err.FailureParams()["output"]
func (e *CommandError) FailureParams() map[string]string {
	return map[string]string{"command": e.Command, "output": e.Output}
}

// RelayMissingError is a relay that is neither beside the application nor in
// PATH.
//
//	err := &claudecode.RelayMissingError{Searched: "/usr/bin/pegasus-mcp, PATH"}
type RelayMissingError struct{ Searched string }

// Error says where the relay was searched.
//
//	err.Error()
func (e *RelayMissingError) Error() string {
	return fmt.Sprintf("find %s: not in %s; expected an executable there", relayName, e.Searched)
}

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.relay_missing"
func (e *RelayMissingError) FailureCode() string { return "claudecode.relay_missing" }

// FailureParams returns where the relay was searched.
//
//	err.FailureParams()["searched"]
func (e *RelayMissingError) FailureParams() map[string]string {
	return map[string]string{"searched": e.Searched}
}

// ChangedError is a removal refused because the entry is not the one the user
// was shown.
//
//	err := &claudecode.ChangedError{State: claudecode.StateOtherScope}
type ChangedError struct{ State State }

// Error says what is there now.
//
//	err.Error()
func (e *ChangedError) Error() string {
	return fmt.Sprintf("remove %s: its state is now %s; expected the entry that was shown", serverName, e.State)
}

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.changed"
func (e *ChangedError) FailureCode() string { return "claudecode.changed" }

// FailureParams returns nil: the message needs none.
//
//	err.FailureParams()
func (e *ChangedError) FailureParams() map[string]string { return nil }

// CLIMissingError is a system without the `claude` command in PATH.
//
//	err := &claudecode.CLIMissingError{Err: exec.ErrNotFound}
type CLIMissingError struct{ Err error }

// Error says what was searched.
//
//	err.Error()
func (e *CLIMissingError) Error() string {
	return fmt.Sprintf("find the %s command in PATH: %v", cliName, e.Err)
}

// Unwrap returns the cause.
//
//	errors.Is(err, exec.ErrNotFound)
func (e *CLIMissingError) Unwrap() error { return e.Err }

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.cli_missing"
func (e *CLIMissingError) FailureCode() string { return "claudecode.cli_missing" }

// FailureParams returns nil: the message needs none.
//
//	err.FailureParams()
func (e *CLIMissingError) FailureParams() map[string]string { return nil }
