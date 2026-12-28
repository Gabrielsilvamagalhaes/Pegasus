package app

import (
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// agentClientsChanged says that ListAgentClients would answer something else. It has
// no data: the frontend asks again, so no answer can be older than the last change.
const agentClientsChanged = "agentclients:changed"

// AgentClient is a connected agent as the user sees it. Nothing the agent says about
// itself is in it, nor any host.
//
//	AgentClient{ID: "K7Q2...", ConnectedAt: 1798362000000, Sessions: 1}
type AgentClient struct {
	// ID is the one in the audit log.
	ID mcp.ClientID `json:"id"`
	// ConnectedAt is in milliseconds since 1970.
	ConnectedAt int64 `json:"connectedAt"`
	// Sessions counts what it opened and the tabs the user shares with it, and tells
	// nothing about which those are.
	Sessions int `json:"sessions"`
}

// connectedClientList is the part of mcp.Server this service uses.
type connectedClientList interface {
	Clients() []mcp.ConnectedClient
}

// ownedSessionCounts is the part of session.AgentSessions this service uses.
type ownedSessionCounts interface {
	OwnedCounts() map[session.OwnerID]int
}

// AgentClientsService tells the frontend which agents are connected.
//
//	service := NewAgentClientsService(deps.agentServer, deps.agentSessions)
type AgentClientsService struct {
	server   connectedClientList
	sessions ownedSessionCounts
}

// NewAgentClientsService returns the service.
//
//	application.NewService(NewAgentClientsService(deps.agentServer, deps.agentSessions))
func NewAgentClientsService(server connectedClientList, sessions ownedSessionCounts) *AgentClientsService {
	return &AgentClientsService{server: server, sessions: sessions}
}

// ListAgentClients returns the agents that completed their handshake and did not
// leave, the longest connected first. An "agentclients:changed" event follows every
// change but the end of a session by itself, which "terminal:ended" tells.
//
//	clients := service.ListAgentClients()
func (a *AgentClientsService) ListAgentClients() []AgentClient {
	counts, listed := a.sessions.OwnedCounts(), []AgentClient{}
	for _, client := range a.server.Clients() {
		listed = append(listed, AgentClient{
			ID: client.ID, ConnectedAt: client.Since.UnixMilli(), Sessions: counts[session.OwnerID(client.ID)],
		})
	}
	return listed
}

// ownershipNews is the part of session.AgentSessions that tells when a client gets
// or loses a session.
type ownershipNews interface {
	OnOwned(listener func())
	OnClosed(listener func(session.ClosedByAgent))
}

// agentClientNews is the mcp.ClientObserver behind announceAgentClients.
type agentClientNews struct{ tell func() }

// announceAgentClients tells the frontend whenever the list of agents changes. The
// observer it returns belongs after the one that releases the sessions. emit is
// (*application.EventManager).Emit, whose data is untyped.
func announceAgentClients(sessions ownershipNews, emit func(name string, data ...any) bool) mcp.ClientObserver {
	news := agentClientNews{tell: func() { emit(agentClientsChanged) }}
	sessions.OnOwned(news.tell)
	sessions.OnClosed(func(session.ClosedByAgent) { news.tell() })
	return news
}

// ClientConnected implements mcp.ClientObserver.
func (a agentClientNews) ClientConnected(mcp.ClientID) { a.tell() }

// ClientDisconnected implements mcp.ClientObserver.
func (a agentClientNews) ClientDisconnected(mcp.ClientID) { a.tell() }
