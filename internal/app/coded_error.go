package app

// ErrorCode names a failure the interface explains in the user's language.
// Each feature declares its own codes and translates them in
// locales/en/<feature>.json.
//
//	const codeAuthRejected ErrorCode = "auth_rejected"
type ErrorCode string

// CodedError is the error a service returns to the frontend, which receives it
// as the cause of the rejected call. Detail is diagnostic text, never a secret.
//
//	return &CodedError{Code: "auth_rejected", Detail: err.Error()}
type CodedError struct {
	Code   ErrorCode `json:"code"`
	Detail string    `json:"detail"`
}

// Error returns the code and the detail.
//
//	(&CodedError{Code: "unknown", Detail: "boom"}).Error() // "unknown: boom"
func (e *CodedError) Error() string {
	return string(e.Code) + ": " + e.Detail
}
