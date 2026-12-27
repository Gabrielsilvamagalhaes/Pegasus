package app

import (
	"errors"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of handing a terminal back, translated under errors in
// locales/en/takeover.json.
const (
	codeControlSessionOver ErrorCode = "takeover.session_over"
	codeControlNoAgent     ErrorCode = "takeover.no_agent"
	codeControlNotClean    ErrorCode = "takeover.not_clean"
	codeControlFailure     ErrorCode = "takeover.unknown"
)

// controlledSessions is the part of session.AgentSessions this service uses.
type controlledSessions interface {
	Controls() []session.ControlState
	HandBack(id session.ID) error
}

// ControlService is the frontend's access to who controls the terminals of the
// agent. The user takes one by typing in it, so there is no call for that.
//
//	service := NewControlService(deps.agentSessions)
type ControlService struct {
	sessions controlledSessions
}

// NewControlService returns the service over sessions.
//
//	application.NewService(NewControlService(deps.agentSessions))
func NewControlService(sessions controlledSessions) *ControlService {
	return &ControlService{sessions: sessions}
}

// announceControl tells the frontend of every terminal that changes hands. emit
// is (*application.EventManager).Emit, whose data is untyped.
func announceControl(sessions *session.AgentSessions, emit func(name string, data ...any) bool) {
	sessions.OnControlChanged(func(changed session.ControlState) { emit("session:control-changed", changed) })
}

// ListControls returns who controls each live session of the agent. Changes
// arrive as "session:control-changed" events.
//
//	controls := service.ListControls()
func (c *ControlService) ListControls() []session.ControlState { return c.sessions.Controls() }

// HandBackControl returns the terminal to the agent, which can then read what it
// showed since the user took it. Only a gesture of the user may cause the call. It
// is refused while the terminal shows no clean prompt, see session.HandBackBlock.
//
//	err := service.HandBackControl(id)
func (c *ControlService) HandBackControl(id session.ID) error {
	if err := c.sessions.HandBack(id); err != nil {
		return codeError(err, controlFailureCode)
	}
	slog.Info("terminal_handed_back", "session_id", id)
	return nil
}

func controlFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, session.ErrUnknownSession):
		return codeControlSessionOver
	case errors.Is(err, session.ErrNoAgentInSession):
		return codeControlNoAgent
	case errors.Is(err, session.ErrPromptNotClean):
		return codeControlNotClean
	default:
		return codeControlFailure
	}
}
