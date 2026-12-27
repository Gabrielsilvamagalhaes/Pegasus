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

// NotRestorableError is a replacement refused because the entry could not be
// added again if registering failed. Nothing was removed.
//
//	err := &claudecode.NotRestorableError{ReplaceBy: "claude mcp remove ... && claude mcp add ..."}
type NotRestorableError struct {
	// ReplaceBy replaces the entry from a terminal.
	ReplaceBy string
}

// Error says why nothing was removed.
//
//	err.Error()
func (e *NotRestorableError) Error() string {
	return fmt.Sprintf("replace %s: its entry cannot be rebuilt exactly; expected one without arguments, "+
		"variables, headers, masked values or other settings", serverName)
}

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.not_restorable"
func (e *NotRestorableError) FailureCode() string { return "claudecode.not_restorable" }

// FailureParams returns the command that replaces the entry by hand.
//
//	err.FailureParams()["replaceBy"]
func (e *NotRestorableError) FailureParams() map[string]string {
	return map[string]string{"replaceBy": e.ReplaceBy}
}

// RestoredError is a replacement that failed and left the previous entry in
// place.
//
//	err := &claudecode.RestoredError{Err: failedAdd}
type RestoredError struct{ Err error }

// Error says what failed and that the entry is back.
//
//	err.Error()
func (e *RestoredError) Error() string {
	return fmt.Sprintf("replace %s, previous entry restored: %v", serverName, e.Err)
}

// Unwrap returns the failure that stopped the replacement.
//
//	errors.Is(err, context.DeadlineExceeded)
func (e *RestoredError) Unwrap() error { return e.Err }

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.restored"
func (e *RestoredError) FailureCode() string { return "claudecode.restored" }

// FailureParams returns the command that failed and its output.
//
//	err.FailureParams()["output"]
func (e *RestoredError) FailureParams() map[string]string { return commandParams(e.Err) }

// RestoreFailedError is a replacement that failed and may have left the user
// without the previous entry.
//
//	err := &claudecode.RestoreFailedError{Restore: "claude mcp add ...", Err: failedAdd}
type RestoreFailedError struct {
	// Restore adds the previous entry again from a terminal.
	Restore string
	// Check shows the entry from a terminal. It is set only when a command
	// that registers passed its deadline and `claude` then did not answer, so
	// what is registered now cannot be told.
	Check string
	Err   error
}

// Error says what failed. It leaves out Restore, which may hold a URL with a
// token.
//
//	err.Error()
func (e *RestoreFailedError) Error() string {
	return fmt.Sprintf("replace %s, previous entry not restored: %v", serverName, e.Err)
}

// Unwrap returns the failure that stopped the replacement.
//
//	errors.Is(err, context.DeadlineExceeded)
func (e *RestoreFailedError) Unwrap() error { return e.Err }

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.restore_failed"
func (e *RestoreFailedError) FailureCode() string {
	if e.Check != "" {
		return "claudecode.restore_unverified"
	}
	return "claudecode.restore_failed"
}

// FailureParams returns the failed command, its output and how to restore.
//
//	err.FailureParams()["restore"]
func (e *RestoreFailedError) FailureParams() map[string]string {
	params := commandParams(e.Err)
	params["restore"] = e.Restore
	if e.Check != "" {
		params["check"] = e.Check
	}
	return params
}

// StateUnknownError is a replacement that failed and after which Claude Code
// did not say what it has: the previous entry may or may not be there.
//
//	err := &claudecode.StateUnknownError{Check: "claude mcp get pegasus", Err: failedRemove}
type StateUnknownError struct {
	// Check shows the entry from a terminal.
	Check string
	// Restore adds the previous entry again, if Check shows it is gone.
	Restore string
	Err     error
}

// Error says what failed. It leaves out Restore, which may hold a URL.
//
//	err.Error()
func (e *StateUnknownError) Error() string {
	return fmt.Sprintf("replace %s, state of the registration unknown: %v", serverName, e.Err)
}

// Unwrap returns the failure that stopped the replacement.
//
//	errors.Is(err, context.DeadlineExceeded)
func (e *StateUnknownError) Unwrap() error { return e.Err }

// FailureCode names the failure for the interface.
//
//	err.FailureCode() // "claudecode.state_unknown"
func (e *StateUnknownError) FailureCode() string { return "claudecode.state_unknown" }

// FailureParams returns the failed command, its output, how to check and how
// to restore.
//
//	err.FailureParams()["check"]
func (e *StateUnknownError) FailureParams() map[string]string {
	params := commandParams(e.Err)
	params["check"], params["restore"] = e.Check, e.Restore
	return params
}

// commandParams are those of the CommandError in err, if there is one.
func commandParams(err error) map[string]string {
	var failed *CommandError
	if errors.As(err, &failed) {
		return failed.FailureParams()
	}
	return map[string]string{}
}
