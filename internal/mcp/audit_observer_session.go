package mcp

import (
	"context"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// SharedTabs tells which client has a tab of the user, from the moment they share it
// until they stop. *session.AgentSessions implements it.
//
//	var shared mcp.SharedTabs = session.NewAgentSessions(hosts, hostSessions, registry)
type SharedTabs interface {
	IsSharedWith(owner session.OwnerID, id session.ID) bool
}

// openedSession is a session a client opened, as the audit gate saw it.
type openedSession struct {
	client ClientID
	id     session.ID
}

// noteOpened remembers which client opened which session: open_session is the
// only way to own one, and this gate is outside every other. A tab of the user is
// not owned but shared, which they can do and undo without a call: see SharedTabs.
func (g *auditGate) noteOpened(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	output, err := next(ctx, call)
	opened, isOpened := output.(OpenSessionOutput)
	if err != nil || !isOpened {
		return output, err
	}
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.opened = slices.DeleteFunc(g.opened, func(other openedSession) bool { return !g.isLive(other.id) })
	g.opened = append(g.opened, openedSession{client: call.Client, id: opened.SessionID})
	return output, err
}

// knownSession returns the ID to record: the agent chooses what it sends, so
// only a live session of its own is written down (issue #24), or a tab that the
// user shares with it right now (issue #22).
func (g *auditGate) knownSession(client ClientID, id session.ID) session.ID {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	switch {
	case id == "":
		return ""
	case g.hasSession(client, id) && g.isLive(id):
		return id
	default:
		return audit.InvalidSessionID
	}
}

// hasSession runs under the mutex.
func (g *auditGate) hasSession(client ClientID, id session.ID) bool {
	return slices.Contains(g.opened, openedSession{client: client, id: id}) ||
		g.shared.IsSharedWith(session.OwnerID(client), id)
}

func (g *auditGate) isLive(id session.ID) bool {
	return slices.ContainsFunc(g.directory.List(), func(live session.Entry) bool { return live.SessionID == id })
}
