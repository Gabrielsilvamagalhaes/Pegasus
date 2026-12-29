package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// ListSessionsName is the name of the list_sessions tool.
//
//	call.Tool == mcp.ListSessionsName
const ListSessionsName ToolName = "list_sessions"

// AgentSessionLister lists the live sessions of an agent client.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AgentSessionLister = session.NewAgentSessions(hosts, hostSessions, registry)
type AgentSessionLister interface {
	List(ctx context.Context, owner session.OwnerID) ([]session.AgentSession, error)
}

// ListSessionsInput is empty: the tool takes no arguments.
//
//	call.Input.(mcp.ListSessionsInput)
type ListSessionsInput struct{}

func (ListSessionsInput) toolInput() {}

// ListedSession is what the agent learns about one of its sessions.
//
//	mcp.ListedSession{SessionID: owned.ID, HostID: owned.HostID, HostName: owned.HostName, Control: owned.Control}
type ListedSession struct {
	SessionID session.ID         `json:"session_id"`
	HostID    host.ID            `json:"host_id"`
	HostName  string             `json:"host_name"`
	Control   session.Controller `json:"control" jsonschema:"who types in the terminal: agent or user"`
	Shared    bool               `json:"shared,omitempty" jsonschema:"set for a tab the user opened, which you work in together"`
}

// ListSessionsOutput is the answer of list_sessions, oldest session first.
//
//	mcp.ListSessionsOutput{Sessions: []mcp.ListedSession{}}
type ListSessionsOutput struct {
	Sessions []ListedSession `json:"sessions"`
}

func (ListSessionsOutput) toolOutput() {}

// NewListSessionsTool returns the tool that tells the agent which sessions it
// has open.
//
//	tools := []mcp.Tool{mcp.NewListSessionsTool(agentSessions)}
func NewListSessionsTool(sessions AgentSessionLister) Tool {
	text := toolText{
		name: ListSessionsName,
		description: "Lists your open terminal sessions, with their host and who controls each. " +
			"It has the tabs the user shares with you, and none of their other ones. " +
			"The sessions of other agents are not in it, nor are yours from before you reconnected. " +
			"A session that is missing has ended or is out of your reach: " +
			"the user can close its tab, stop sharing it or disable its host at any time.",
		readOnly: true,
	}
	return newTool(text, func(ctx context.Context, client ClientID, _ ListSessionsInput) (ListSessionsOutput, error) {
		owned, err := sessions.List(ctx, session.OwnerID(client))
		if err != nil {
			return ListSessionsOutput{}, err
		}
		return ListSessionsOutput{Sessions: listedSessions(owned)}, nil
	})
}

func listedSessions(owned []session.AgentSession) []ListedSession {
	// Never nil: the agent always receives a list.
	listed := make([]ListedSession, 0, len(owned))
	for _, each := range owned {
		listed = append(listed, ListedSession{
			SessionID: each.ID, HostID: each.HostID, HostName: each.HostName, Control: each.Control, Shared: each.Shared,
		})
	}
	return listed
}
