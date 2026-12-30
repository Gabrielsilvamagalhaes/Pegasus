package speechmodel

import (
	"errors"
	"fmt"
	"strconv"
)

var (
	// ErrUnknownModel means that the catalog has no such model.
	ErrUnknownModel = errors.New("unknown speech model")
	// ErrNotDownloaded means that the model is not on this computer.
	ErrNotDownloaded = errors.New("the speech model is not downloaded")
	// ErrBusy means that the model is being downloaded or measured.
	ErrBusy = errors.New("the speech model is being prepared")
	// ErrMismatch means that the file is not the published one.
	ErrMismatch = errors.New("the file is not the published model")
	// ErrStalled means that a server stopped sending.
	ErrStalled = errors.New("no data arrived for a while")
	// ErrRefused means that a server answered with something else than the model.
	ErrRefused = errors.New("the server did not send the model")

	errCanceled = errors.New("the user canceled the download")
)

// DroppedError tells that a download ended before its time. What arrived is kept, and
// the next download goes on from there.
//
//	return &DroppedError{Received: 212_000_000, Reason: err}
type DroppedError struct {
	Received int64
	Reason   error
}

func (e *DroppedError) Error() string {
	return fmt.Sprintf("the download stopped after %d bytes: %v", e.Received, e.Reason)
}

func (e *DroppedError) Unwrap() error { return e.Reason }

// FailureCode returns the code that the interface explains.
//
//	code := failure.FailureCode() // "dictation.dropped"
func (e *DroppedError) FailureCode() string { return "dictation.dropped" }

// FailureParams returns how much arrived, in megabytes.
//
//	params := failure.FailureParams() // {"received": "212"}
func (e *DroppedError) FailureParams() map[string]string {
	return map[string]string{"received": megabytes(e.Received)}
}

// NoSpaceError tells that the disk cannot take the rest of the model.
//
//	return &NoSpaceError{Needed: 574_000_000, Free: 310_000_000}
type NoSpaceError struct{ Needed, Free int64 }

func (e *NoSpaceError) Error() string {
	return fmt.Sprintf("the disk has %d bytes free, expected at least %d", e.Free, e.Needed)
}

// FailureCode returns the code that the interface explains.
//
//	code := failure.FailureCode() // "dictation.no_space"
func (e *NoSpaceError) FailureCode() string { return "dictation.no_space" }

// FailureParams returns both sizes, in megabytes.
//
//	params := failure.FailureParams() // {"needed": "574", "free": "310"}
func (e *NoSpaceError) FailureParams() map[string]string {
	return map[string]string{"needed": megabytes(e.Needed), "free": megabytes(e.Free)}
}

func megabytes(size int64) string { return strconv.FormatInt(size/1_000_000, 10) }
