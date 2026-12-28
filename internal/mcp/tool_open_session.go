package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// OpenSessionName is the name of the open_session tool.
//
//	call.Tool == mcp.OpenSessionName
const OpenSessionName ToolName = "open_session"

// What the agent reads when open_session fails. The texts are fixed, because
// the errors behind them name addresses, users and fingerprints.
const (
	hostNotEnabledText = "This host is not enabled for the agent. " +
		"Use list_hosts to see the enabled ones, or ask the user to enable it in Pegasus."
	credentialNotGivenText = "No session was opened: Pegasus asked the user for a credential, " +
		"and the user cancelled or did not answer in time. Ask the user before trying again."
	hostKeyDeclinedText = "No session was opened: the user did not trust the host key of the server. " +
		"Ask the user before trying again."
	hostKeyUnansweredText = "No session was opened: Pegasus asked the user to confirm the host key of the server, " +
		"and the user did not answer in time. Ask the user before trying again."
	hostNotConnectedText = "No session was opened: the connection to the host failed. " +
		"The user can connect to it in Pegasus to see why."
	hostAlreadyOpeningText = "No session was opened: another session is still being opened on this host. " +
		"Wait for that open_session to return."
	tooManyOpeningsFormat = "No session was opened: %d sessions are being opened, which is the limit. " +
		"Wait for one of those open_session calls to return."
	tooManySessionsFormat = "No session was opened: agents have %d sessions open, which is the limit. " +
		"Close one with close_session, or ask the user to close a tab."
	ownOpeningsFormat = "No session was opened: you are opening %d sessions already, which is the limit for one agent. " +
		"Wait for one of those open_session calls to return."
	ownSessionsFormat = "No session was opened: you have %d sessions open, which is the limit for one agent. " +
		"Close one with close_session, or ask the user to close a tab."
	hostCoolingDownFormat = "No session was opened: the last login on this host was refused or not answered. " +
		"Pegasus accepts no new one on it for %.0f seconds. Ask the user before trying again."
)

// AgentSessionOpener opens sessions that belong to an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentSessionOpener = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentSessionOpener interface {
	Open(ctx context.Context, owner session.OwnerID, id host.ID) (session.ID, error)
}

// OpenSessionInput says where to open the session.
//
//	mcp.OpenSessionInput{HostID: listed.ID}
type OpenSessionInput struct {
	HostID host.ID `json:"host_id" jsonschema:"the id of a host from list_hosts"`
}

func (OpenSessionInput) toolInput() {}

// OpenSessionOutput is the answer of open_session.
//
//	mcp.OpenSessionOutput{SessionID: id}
type OpenSessionOutput struct {
	SessionID session.ID `json:"session_id" jsonschema:"identifies the session in other tools"`
}

func (OpenSessionOutput) toolOutput() {}

// NewOpenSessionTool returns the tool that opens a terminal tab for the agent.
// The call lasts as long as the user takes to answer what Pegasus asks.
//
//	tools := []mcp.Tool{mcp.NewOpenSessionTool(agentSessions)}
func NewOpenSessionTool(sessions AgentSessionOpener) Tool {
	text := toolText{
		name: OpenSessionName,
		description: "Opens a terminal session of your own on an enabled host, in a tab the user can watch. " +
			"Pegasus logs in and never tells you the credentials. The call can take minutes, " +
			"because Pegasus may have to ask the user for a password or to confirm the host key. " + ownSessionsOnlyText,
	}
	return newTool(text, func(ctx context.Context, client ClientID, input OpenSessionInput) (OpenSessionOutput, error) {
		opened, err := sessions.Open(ctx, session.OwnerID(client), input.HostID)
		if err != nil {
			slog.Warn("agent_session_not_opened", "client_id", client, "host_id", input.HostID, "error", err.Error())
			return OpenSessionOutput{}, openSessionFailure(err)
		}
		return OpenSessionOutput{SessionID: opened}, nil
	})
}

// openSessionFailure chooses the text for the agent. An error that is not about
// the host or the user is returned as it is, for InternalErrorText.
func openSessionFailure(err error) error {
	switch {
	case errors.Is(err, session.ErrHostNotEnabled):
		return &AgentError{Message: hostNotEnabledText}
	case errors.Is(err, session.ErrCredentialNotGiven):
		return &AgentError{Message: credentialNotGivenText}
	case errors.Is(err, ssh.ErrHostKeyDeclined):
		return &AgentError{Message: hostKeyDeclinedText}
	case errors.Is(err, ssh.ErrHostKeyUnanswered):
		return &AgentError{Message: hostKeyUnansweredText}
	case errors.Is(err, session.ErrHostNotConnected):
		return &AgentError{Message: hostNotConnectedText}
	default:
		return openingLimitFailure(err)
	}
}

// openingLimitFailure tells the agent which limit of package session it hit.
func openingLimitFailure(err error) error {
	switch {
	case errors.Is(err, session.ErrHostAlreadyOpening):
		return &AgentError{Message: hostAlreadyOpeningText}
	case errors.Is(err, session.ErrTooManyAgentOpenings):
		return &AgentError{Message: fmt.Sprintf(tooManyOpeningsFormat, session.MaxAgentOpenings)}
	case errors.Is(err, session.ErrTooManyAgentSessions):
		return &AgentError{Message: fmt.Sprintf(tooManySessionsFormat, session.MaxAgentSessions)}
	case errors.Is(err, session.ErrTooManyClientOpenings):
		return &AgentError{Message: fmt.Sprintf(ownOpeningsFormat, session.MaxAgentOpeningsPerClient)}
	case errors.Is(err, session.ErrTooManyClientSessions):
		return &AgentError{Message: fmt.Sprintf(ownSessionsFormat, session.MaxAgentSessionsPerClient)}
	case errors.Is(err, session.ErrHostCoolingDown):
		return &AgentError{Message: fmt.Sprintf(hostCoolingDownFormat, session.AgentHostCooldown.Seconds())}
	default:
		return err
	}
}

// AgentSessionReleaser knows which agent clients are connected, and forgets what one
// owned. *session.AgentSessions implements it.
//
//	var sessions mcp.AgentSessionReleaser = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentSessionReleaser interface {
	// Connect lets the client own sessions until Release: those it opens, and the tabs
	// the user shares with it.
	Connect(owner session.OwnerID)
	Release(owner session.OwnerID)
}

// sessionReleaser is the ClientObserver behind NewSessionReleaser.
type sessionReleaser struct {
	sessions AgentSessionReleaser
}

// NewSessionReleaser returns the observer that releases the sessions of agents
// that disconnect. Their tabs stay open for the user. Only while it knows of a client
// can that one own a session, so no server of agents goes without it.
//
//	observers := []mcp.ClientObserver{mcp.NewSessionReleaser(agentSessions)}
func NewSessionReleaser(sessions AgentSessionReleaser) ClientObserver {
	return sessionReleaser{sessions: sessions}
}

// ClientConnected lets the client own sessions. It runs before its first call.
func (s sessionReleaser) ClientConnected(client ClientID) {
	s.sessions.Connect(session.OwnerID(client))
}

// ClientDisconnected releases the sessions. It runs after the last call of the client
// returned. An open_session that the panic button cut short may still be at work then,
// and AgentSessions gives what that one opens to the user.
func (s sessionReleaser) ClientDisconnected(client ClientID) {
	s.sessions.Release(session.OwnerID(client))
}
