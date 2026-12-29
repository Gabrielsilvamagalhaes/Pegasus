package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of the switch of a tab, translated under errors in locales/en/share.json. The
// reasons in session.ShareRefusal bring their own codes.
const codeShareFailure ErrorCode = "share.unknown"

// tabAccess is the part of session.AgentSessions this service uses.
type tabAccess interface {
	TabAccess(ctx context.Context, id session.ID) session.TabAccess
	SetTabPrivate(id session.ID, isPrivate bool) error
	NoteShownTab(id session.ID)
}

// ShareService is how the user says which of their tabs the agent can use. Only the
// interface calls it: no tool of the agent reaches it. In which tabs an agent works the
// frontend hears from ControlService: those of the user that have one.
//
//	service := NewShareService(deps.agentSessions)
type ShareService struct{ sessions tabAccess }

// NewShareService returns the service over sessions.
//
//	application.NewService(NewShareService(deps.agentSessions))
func NewShareService(sessions tabAccess) *ShareService { return &ShareService{sessions: sessions} }

// TabAccess tells whether agents can use a tab, or that there is nothing to choose.
//
//	access := service.TabAccess(ctx, id)
func (s *ShareService) TabAccess(ctx context.Context, id session.ID) session.TabAccess {
	return s.sessions.TabAccess(ctx, id)
}

// SetTabPrivate keeps a tab from every agent, at once also for the one that works in it,
// or opens it to them again. Only a gesture of the user may cause the call.
//
//	err := service.SetTabPrivate(id, true)
func (s *ShareService) SetTabPrivate(id session.ID, isPrivate bool) error {
	if err := s.sessions.SetTabPrivate(id, isPrivate); err != nil {
		return codeError(err, func(error) ErrorCode { return codeShareFailure })
	}
	slog.Info("tab_access_changed", "session_id", id, "private", isPrivate)
	return nil
}

// NoteShownTab tells which session is on screen, empty for none: the one that an agent
// which opens a session on its host gets.
//
//	service.NoteShownTab(id)
func (s *ShareService) NoteShownTab(id session.ID) { s.sessions.NoteShownTab(id) }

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
