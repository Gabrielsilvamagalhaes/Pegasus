package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of sharing a tab, translated under errors in locales/en/share.json. The
// reasons in session.ShareRefusal bring their own codes.
const codeShareFailure ErrorCode = "share.unknown"

// OfferedTab is a tab of the user that an agent could get.
//
//	OfferedTab{ID: id, IsBusy: true}
type OfferedTab struct {
	ID session.ID `json:"id"`
	// IsBusy is set while a command runs in it.
	IsBusy bool `json:"isBusy"`
}

// AttachQuestion is who asks for a tab, and which ones the user can choose from.
//
//	AttachQuestion{Agent: AgentClient{ID: "K7Q2..."}, Tabs: []OfferedTab{{ID: id}}}
type AttachQuestion struct {
	Agent AgentClient  `json:"agent"`
	Tabs  []OfferedTab `json:"tabs"`
}

// sharedSessions is the part of session.AgentSessions this service uses.
type sharedSessions interface {
	CheckShare(ctx context.Context, id session.ID) error
	Share(ctx context.Context, owner session.OwnerID, id session.ID) error
	StopSharing(id session.ID) error
	OfferedTabs(anchor session.ID) session.TabQuestion
}

// listedAgents is the part of AgentClientsService this service uses: the user
// chooses among the very agents that the window lists.
type listedAgents interface{ ListAgentClients() []AgentClient }

// ShareService is how the user shares their own tabs with an agent. Only the
// interface calls it: no tool of the agent reaches it. Which tabs are shared the
// frontend hears from ControlService: those of the user that have an agent.
//
//	service := NewShareService(deps.agentSessions, NewAgentClientsService(deps.agentServer, deps.agentSessions))
type ShareService struct {
	sessions sharedSessions
	agents   listedAgents
}

// NewShareService returns the service over sessions, for the agents that agents lists.
//
//	application.NewService(NewShareService(deps.agentSessions, agentClients))
func NewShareService(sessions sharedSessions, agents listedAgents) *ShareService {
	return &ShareService{sessions: sessions, agents: agents}
}

// ListShareAgents returns the agents a tab can be shared with now, the longest
// connected first. It fails when the tab cannot be shared at all.
//
//	agents, err := service.ListShareAgents(ctx, id)
func (s *ShareService) ListShareAgents(ctx context.Context, id session.ID) ([]AgentClient, error) {
	if err := s.sessions.CheckShare(ctx, id); err != nil {
		return nil, codeError(err, shareFailureCode)
	}
	return s.agents.ListAgentClients(), nil
}

// ShareTab shares a tab of the user with one agent. The user stays in control. Only
// a gesture of the user may cause the call.
//
//	err := service.ShareTab(ctx, id, agents[0].ID)
func (s *ShareService) ShareTab(ctx context.Context, id session.ID, agent session.OwnerID) error {
	if err := s.sessions.Share(ctx, agent, id); err != nil {
		slog.Warn("session_not_shared", "session_id", id, "client_id", agent, "error", err.Error())
		return codeError(err, shareFailureCode)
	}
	return nil
}

// StopSharingTab takes a shared tab from its agent.
//
//	err := service.StopSharingTab(id)
func (s *ShareService) StopSharingTab(id session.ID) error {
	if err := s.sessions.StopSharing(id); err != nil {
		return codeError(err, shareFailureCode)
	}
	return nil
}

// OfferedTabs returns what the user decides about in the request of an agent for a tab,
// which is shown in anchor. ApprovalService.ApproveTab then names the tab they chose.
//
//	question := service.OfferedTabs(asked.SessionID)
func (s *ShareService) OfferedTabs(anchor session.ID) AttachQuestion {
	asked := s.sessions.OfferedTabs(anchor)
	question := AttachQuestion{Agent: s.agentOf(asked.Client), Tabs: []OfferedTab{}}
	for _, tab := range asked.Tabs {
		question.Tabs = append(question.Tabs, OfferedTab(tab))
	}
	return question
}

// agentOf also knows the ID of one that left a moment ago.
func (s *ShareService) agentOf(owner session.OwnerID) AgentClient {
	for _, agent := range s.agents.ListAgentClients() {
		if session.OwnerID(agent.ID) == owner {
			return agent
		}
	}
	return AgentClient{ID: mcp.ClientID(owner)}
}

func shareFailureCode(error) ErrorCode { return codeShareFailure }

// hostSharingStopper is the part of session.AgentSessions that ends the sharing on a
// host.
type hostSharingStopper interface{ StopSharingHost(id host.ID) }

// sharingAccess ends the sharing of the tabs on a host with the access of the agent.
// Without that they would be shared again, unasked, once the host is enabled.
type sharingAccess struct {
	agentAccess
	sessions hostSharingStopper
}

// SetAgentAllowed implements agentAccess.
func (s sharingAccess) SetAgentAllowed(ctx context.Context, id host.ID, allowed bool) error {
	if err := s.agentAccess.SetAgentAllowed(ctx, id, allowed); err != nil {
		return err
	}
	if !allowed {
		s.sessions.StopSharingHost(id)
	}
	return nil
}

// forgetSharing is the hostDeletionHook of the shared tabs.
func forgetSharing(sessions hostSharingStopper) hostDeletionHook {
	return func(_ context.Context, id host.ID) error {
		sessions.StopSharingHost(id)
		return nil
	}
}
