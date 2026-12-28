package mcp

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// CloseSessionName is the name of the close_session tool.
//
//	call.Tool == mcp.CloseSessionName
const CloseSessionName ToolName = "close_session"

// unknownSessionText does not tell a session of another client from one that
// never existed: it says whose sessions the agent can use, and not whether this
// one is there.
const unknownSessionText = "You have no open session with this session_id. " + ownSessionsOnlyText + " " +
	"It may have ended, or the user closed it or disabled its host. Use list_sessions to see your open sessions."

// ownSessionsOnlyText is for an agent that connected again, or got the session_id
// from another one.
const ownSessionsOnlyText = "A session belongs to the connection that opened it: no other agent can use it, " +
	"and neither can you after you reconnect. Its tab then stays open for the user."

// AgentSessionCloser closes a session of an agent client, together with its
// tab. *session.AgentSessions implements it.
//
//	var sessions mcp.AgentSessionCloser = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentSessionCloser interface {
	Close(ctx context.Context, owner session.OwnerID, id session.ID) error
}

// CloseSessionInput says which session to close.
//
//	mcp.CloseSessionInput{SessionID: opened.SessionID}
type CloseSessionInput struct {
	SessionID session.ID `json:"session_id" jsonschema:"a session_id from open_session or list_sessions"`
}

func (CloseSessionInput) toolInput() {}

// CloseSessionOutput is the answer of close_session. A failure is an error, so
// Closed is always true.
//
//	mcp.CloseSessionOutput{Closed: true}
type CloseSessionOutput struct {
	Closed bool `json:"closed"`
}

func (CloseSessionOutput) toolOutput() {}

// NewCloseSessionTool returns the tool that closes a session of the agent.
//
//	tools := []mcp.Tool{mcp.NewCloseSessionTool(agentSessions)}
func NewCloseSessionTool(sessions AgentSessionCloser) Tool {
	text := toolText{
		name:        CloseSessionName,
		description: "Closes one of your terminal sessions and its tab. Whatever still runs in it is stopped.",
	}
	return newTool(text, func(ctx context.Context, client ClientID, input CloseSessionInput) (CloseSessionOutput, error) {
		err := sessions.Close(ctx, session.OwnerID(client), input.SessionID)
		if errors.Is(err, session.ErrUserInControl) {
			return CloseSessionOutput{}, &AgentError{Message: closeRefusedText}
		}
		if err != nil {
			return CloseSessionOutput{}, ownedSessionFailure(err)
		}
		return CloseSessionOutput{Closed: true}, nil
	})
}

// ownedSessionFailure is for every tool that takes a session_id.
func ownedSessionFailure(err error) error {
	if errors.Is(err, session.ErrUnknownSession) {
		return &AgentError{Message: unknownSessionText}
	}
	return err
}
