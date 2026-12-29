package mcp

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// StatusUserInControl means that the user has the terminal. Either the command
// did not run, or the user took over while it ran.
const StatusUserInControl CommandStatus = "user_in_control"

// What the agent reads when the user is in control.
const (
	userInControlNotice = "The command did not run and nothing was typed: the user is in control of this terminal. Call run_command " +
		"again to ask them: their approval lets you back in, once nothing of theirs runs there. They can also let you " +
		"continue by themselves. Do not open another session to work around it. list_sessions tells who is in control. " +
		"Once you are back in, use run_command_output to read what the terminal showed meanwhile."
	handedBackNotice = "The command did not run and nothing was typed: after this call was made, the user took control of the " +
		"terminal, and has handed it back since. screen holds what it showed meanwhile. The directory, the variables and the " +
		"files may have changed. Decide again whether to run the command: an approval of this call does not count for another."
	sessionLostText = notRunPrefix + " and nothing was typed: this session is not yours anymore. The user stopped sharing it, " +
		"closed it or disabled its host. Do not work around it. Ask the user how to go on."
	sudoTicketLeftText = notRunPrefix + " and nothing was typed: sudo may still be unlocked in this session. " +
		"Call run_command again, and the user will be asked about it."
	closeRefusedText = "The session was not closed: the user is in control of its terminal. " +
		"They can close the tab or hand the terminal back."
)

// StatusHandedBack means that the command did not run, because the user had the
// terminal between the call and the moment to type it.
const StatusHandedBack CommandStatus = "handed_back"

// These are how the refusals travel from the tool, or from a gate closer to it,
// to the control gate, which turns them into a status.
var (
	errUserInControl = &AgentError{Message: userInControlNotice}
	errHandedBack    = &AgentError{Message: handedBackNotice}
)

// SessionFinder tells who controls a session of an agent client, and what the
// user did in it.
// *session.AgentSessions implements it.
//
//	var sessions mcp.SessionFinder = session.NewAgentSessions(hosts, hostSessions, registry)
type SessionFinder interface {
	Find(ctx context.Context, owner session.OwnerID, id session.ID) (session.AgentSession, error)
	ReadScreenOfUser(ctx context.Context, owner session.OwnerID, id session.ID) (session.OutputPage, error)
}

type controlGate struct{ sessions SessionFinder }

// NewControlGate returns the gate that has the user asked about every command while
// they control the terminal, whatever the policy of the host: their approval gives the
// terminal back for it. It belongs before every gate
// that decides about commands, because it also notes how often the terminal was
// handed back when the call was made: a call from before a hand-back does not run
// after it. The gate proves nothing, as the user can take over after it looked.
// What decides is session.AgentSessions.RunCommand, at the moment it types.
//
//	gates := []mcp.Gate{mcp.NewControlGate(agentSessions)}
func NewControlGate(sessions SessionFinder) Gate { return controlGate{sessions: sessions} }

// Pass implements Gate.
func (g controlGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isCommand := call.Input.(RunCommandInput)
	if !isCommand {
		return next(ctx, call)
	}
	// A session that cannot be found is left to the tool, which explains it.
	found, err := g.sessions.Find(ctx, session.OwnerID(call.Client), input.SessionID)
	if err == nil && found.Control == session.ControllerUser {
		ctx = withReturn(ctx)
	} else {
		ctx = session.WithHandBacks(ctx, found.HandBacks)
	}
	output, err := next(ctx, call)
	switch {
	case errors.Is(err, errUserInControl):
		return refusedForUser(), g.lossOf(ctx, call.Client, input.SessionID)
	case errors.Is(err, errHandedBack):
		return g.refusedForChange(ctx, call.Client, input.SessionID), g.lossOf(ctx, call.Client, input.SessionID)
	default:
		return output, err
	}
}

type returnKey struct{}

// withReturn tells the other gates that the user has the terminal, so that only their
// approval of the call lets it run.
func withReturn(ctx context.Context) context.Context {
	return context.WithValue(ctx, returnKey{}, true)
}

func needsReturn(ctx context.Context) bool { return ctx.Value(returnKey{}) != nil }

// lossOf tells the agent that the user did more than take the terminal: they stopped
// sharing it, which is not something to wait for. It returns nil for a session that
// is still there.
func (g controlGate) lossOf(ctx context.Context, client ClientID, id session.ID) error {
	if _, err := g.sessions.Find(ctx, session.OwnerID(client), id); errors.Is(err, session.ErrUnknownSession) {
		return &AgentError{Message: sessionLostText}
	}
	return nil
}

// refusedForChange has no screen when the user took over once more: it is theirs
// again.
func (g controlGate) refusedForChange(ctx context.Context, client ClientID, id session.ID) RunCommandOutput {
	page, err := g.sessions.ReadScreenOfUser(ctx, session.OwnerID(client), id)
	if err != nil {
		slog.Warn("user_screen_unreadable", "client_id", client, "session_id", id, "error", err.Error())
	}
	return withScreen(RunCommandOutput{Status: StatusHandedBack}, page, handedBackNotice)
}

// controlFailure is for the tool and the gates that commandFailure serves.
func controlFailure(err error) error {
	switch {
	case errors.Is(err, session.ErrUserInControl), errors.Is(err, session.ErrPromptNotClean):
		return errUserInControl
	case errors.Is(err, session.ErrHandedBack):
		return errHandedBack
	case errors.Is(err, session.ErrSudoTicketLeft):
		return &AgentError{Message: sudoTicketLeftText}
	default:
		return ownedSessionFailure(err)
	}
}

func refusedForUser() RunCommandOutput {
	return RunCommandOutput{Status: StatusUserInControl, Notice: userInControlNotice}
}
