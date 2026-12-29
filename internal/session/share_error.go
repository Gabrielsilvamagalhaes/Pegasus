package session

import "errors"

// ShareRefusal is why a tab of the user cannot be shared with an agent. The
// interface explains each one under share.errors.
//
//	if refused.Refusal == session.ShareHostNotEnabled { offerTheSettings() }
type ShareRefusal string

// The reasons.
const (
	// ShareSessionOver means that the session ended.
	ShareSessionOver ShareRefusal = "session_over"
	// ShareOfAgent means that an agent opened the session.
	ShareOfAgent ShareRefusal = "opened_by_agent"
	// ShareNoSavedHost means that the connection belongs to no saved host, so no
	// switch says whether an agent may use it.
	ShareNoSavedHost ShareRefusal = "no_saved_host"
	// ShareHostNotEnabled means that the "allow agent" switch of the host is off.
	ShareHostNotEnabled ShareRefusal = "host_not_enabled"
	// ShareNoIntegration means that Pegasus cannot tell in the session when the
	// terminal is at a prompt.
	ShareNoIntegration ShareRefusal = "no_integration"
	// ShareNotReady means that the shell did not show its first prompt yet.
	ShareNotReady ShareRefusal = "not_ready"
	// ShareAlreadyShared means that a client has the session already.
	ShareAlreadyShared ShareRefusal = "already_shared"
	// ShareTabPrivate means that the user keeps the tab to themselves.
	ShareTabPrivate ShareRefusal = "tab_private"
	// ShareOnePerHost means that the client has another tab of the user on the host.
	ShareOnePerHost ShareRefusal = "one_per_host"
	// ShareAgentGone means that the client is not connected.
	ShareAgentGone ShareRefusal = "agent_gone"
	// ShareTooMany means that MaxAgentSessions was reached.
	ShareTooMany ShareRefusal = "too_many"
	// ShareAgentFull means that MaxAgentSessionsPerClient was reached: there is room for
	// other clients.
	ShareAgentFull ShareRefusal = "agent_full"
)

// ErrNotShared means that the session was not shared, see ShareRefusal. It comes in
// a *ShareError.
var ErrNotShared = errors.New("the session was not shared")

// ShareError tells why a session was not shared. It has a code that the interface
// translates.
//
//	var refused *session.ShareError
//	if errors.As(err, &refused) { explain(refused.Refusal) }
type ShareError struct{ Refusal ShareRefusal }

// Error implements error.
//
//	(&session.ShareError{Refusal: session.ShareTooMany}).Error()
func (e *ShareError) Error() string { return ErrNotShared.Error() + ": " + string(e.Refusal) }

// Is holds for ErrNotShared, and for ErrUnknownSession when there is no session.
//
//	errors.Is(&session.ShareError{Refusal: session.ShareTooMany}, session.ErrNotShared) // true
func (e *ShareError) Is(target error) bool {
	isUnknown := e.Refusal == ShareSessionOver || e.Refusal == ShareOfAgent
	return target == ErrNotShared || isUnknown && target == ErrUnknownSession
}

// FailureCode returns "share.<refusal>".
//
//	refused.FailureCode() // "share.host_not_enabled"
func (e *ShareError) FailureCode() string { return "share." + string(e.Refusal) }

// FailureParams returns nil: no reason names anything.
//
//	refused.FailureParams()
func (*ShareError) FailureParams() map[string]string { return nil }
