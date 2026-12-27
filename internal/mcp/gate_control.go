package mcp

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// StatusUserInControl means that the user has the terminal. Either the command
// did not run, or the user took over while it ran.
const StatusUserInControl CommandStatus = "user_in_control"

// What the agent reads when the user is in control.
const (
	userInControlNotice = "The command did not run and nothing was typed: the user is in control of this terminal. Only they " +
		"can hand it back, in its tab. Tell them what you need and wait. Do not open another session to work around it. " +
		"list_sessions tells who is in control. After they hand it back, use run_command_output to read what the terminal " +
		"showed meanwhile, before you run another command."
	closeRefusedText = "The session was not closed: the user is in control of its terminal. " +
		"They can close the tab or hand the terminal back."
)

// errUserInControl is how the refusal travels from the tool, or from a gate
// closer to it, to the control gate, which turns it into a status.
var errUserInControl = &AgentError{Message: userInControlNotice}

// SessionFinder tells who controls a session of an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.SessionFinder = session.NewAgentSessions(hosts, hostSessions, registry)
type SessionFinder interface {
	Find(ctx context.Context, owner session.OwnerID, id session.ID) (session.AgentSession, error)
}

type controlGate struct{ sessions SessionFinder }

// NewControlGate returns the gate that answers for the user while they control
// a terminal: a command is not run, nor asked about, and the session is not
// closed under their hands. It belongs before every gate that decides about
// commands. It spares the user a question and proves nothing: the user can take
// over after it looked. What decides is session.AgentSessions.RunCommand, at the
// moment it types.
//
//	gates := []mcp.Gate{mcp.NewControlGate(agentSessions)}
func NewControlGate(sessions SessionFinder) Gate { return controlGate{sessions: sessions} }

// Pass implements Gate.
func (g controlGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	switch input := call.Input.(type) {
	case RunCommandInput:
		if g.isUsers(ctx, call.Client, input.SessionID) {
			return refusedForUser(), nil
		}
		output, err := next(ctx, call)
		if errors.Is(err, errUserInControl) {
			return refusedForUser(), nil
		}
		return output, err
	case CloseSessionInput:
		if g.isUsers(ctx, call.Client, input.SessionID) {
			return nil, &AgentError{Message: closeRefusedText}
		}
	}
	return next(ctx, call)
}

// isUsers leaves a session that cannot be found to the tool, which explains it.
func (g controlGate) isUsers(ctx context.Context, client ClientID, id session.ID) bool {
	found, err := g.sessions.Find(ctx, session.OwnerID(client), id)
	return err == nil && found.Control == session.ControllerUser
}

func refusedForUser() RunCommandOutput {
	return RunCommandOutput{Status: StatusUserInControl, Notice: userInControlNotice}
}
