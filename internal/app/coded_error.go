package app

import "errors"

// ErrorCode names a failure the interface explains in the user's language, as
// "<feature>.<code>". The feature that owns the code translates it under
// errors.<code> in locales/en/<feature>.json.
//
//	const codeAuthRejected ErrorCode = "terminal.auth_rejected"
type ErrorCode string

// CodedError is the error a service returns to the frontend, which receives it
// as the cause of the rejected call. Neither Detail nor Params may hold a
// secret.
//
//	return &CodedError{Code: "terminal.auth_rejected", Detail: err.Error()}
type CodedError struct {
	Code ErrorCode `json:"code"`
	// Detail is diagnostic text for a failure without a translation.
	Detail string `json:"detail"`
	// Params fill the placeholders of the translation.
	Params map[string]string `json:"params,omitempty"`
}

// Error returns the code and the detail.
//
//	(&CodedError{Code: "terminal.unknown", Detail: "boom"}).Error() // "terminal.unknown: boom"
func (e *CodedError) Error() string {
	return string(e.Code) + ": " + e.Detail
}

// codedFailure is an error that already knows its code. Core errors implement
// it without importing this package, so the feature that adds one needs no
// change in the service it travels through.
type codedFailure interface {
	error
	// FailureCode returns an ErrorCode, "<feature>.<code>".
	FailureCode() string
	// FailureParams returns the CodedError.Params, or nil.
	FailureParams() map[string]string
}

// codeError prepares err for the frontend. A code found anywhere in the chain
// of err wins; fallback chooses one for errors that carry none.
func codeError(err error, fallback func(error) ErrorCode) *CodedError {
	var coded *CodedError
	if errors.As(err, &coded) {
		return coded
	}
	var failure codedFailure
	if errors.As(err, &failure) {
		return &CodedError{
			Code: ErrorCode(failure.FailureCode()), Detail: err.Error(), Params: failure.FailureParams(),
		}
	}
	return &CodedError{Code: fallback(err), Detail: err.Error()}
}
