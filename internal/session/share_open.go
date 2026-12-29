package session

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// openInTabOfUser gives a client the tab that the user has open on the host, so that
// both work in one session instead of each in their own. The tab on screen comes first,
// then the one opened last. It gives one per client and host: an agent that opens
// another session has work for a second shell. The tabs that the user keeps to
// themselves are left alone, and so is one that another client has.
//
// The agent gets the terminal at once at a clean prompt. Anywhere else the user stays in
// control, and the approval of the first command lets the agent in.
func (a *AgentSessions) openInTabOfUser(ctx context.Context, owner OwnerID, id host.ID) (opened ID, isOpened bool) {
	tabs := a.tabsOfUser(id)
	if slices.ContainsFunc(tabs, func(tab ID) bool { return a.mayUse(owner, tab) }) {
		return "", false
	}
	for _, tab := range tabs {
		if err := a.Share(ctx, owner, tab); err != nil {
			slog.Info("session_not_shared", "session_id", tab, "host_id", id, "reason", err.Error())
			continue
		}
		if err := a.HandBack(tab); err != nil {
			slog.Info("session_shared_with_user_in_control", "session_id", tab, "reason", err.Error())
		}
		return tab, true
	}
	return "", false
}

// tabsOfUser returns what openInTabOfUser tries, in that order.
func (a *AgentSessions) tabsOfUser(id host.ID) []ID {
	tabs := []ID{}
	for _, entry := range slices.Backward(a.registry.List()) {
		if entry.HostID == id && entry.Opener == OpenerUser {
			tabs = append(tabs, entry.SessionID)
		}
	}
	a.mutex.Lock()
	shown := a.sharing.shown
	a.mutex.Unlock()
	if index := slices.Index(tabs, shown); index > 0 {
		tabs = slices.Insert(slices.Delete(tabs, index, index+1), 0, shown)
	}
	return tabs
}

// NoteShownTab tells which session is on screen, or that none is with an empty ID. It
// is the one an agent that opens a session on its host gets.
//
//	agentSessions.NoteShownTab(id)
func (a *AgentSessions) NoteShownTab(id ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.sharing.shown = id
}

// TabAccess is whether agents can use a tab of the user.
//
//	if access == session.TabOpen { drawSwitchOn() }
type TabAccess string

// The kinds of access.
const (
	// TabOpen means that an agent that opens a session on the host gets this tab.
	TabOpen TabAccess = "open"
	// TabPrivate means that the user keeps the tab to themselves.
	TabPrivate TabAccess = "private"
	// TabOutOfReach means that there is nothing to choose: the agent may not use the
	// host, opened the session itself, or cannot work in it.
	TabOutOfReach TabAccess = "out_of_reach"
)

// TabAccess tells whether agents can use a session.
//
//	access := agentSessions.TabAccess(ctx, id)
func (a *AgentSessions) TabAccess(ctx context.Context, id ID) TabAccess {
	err := a.CheckShare(ctx, id)
	if err == nil {
		return TabOpen
	}
	var refused *ShareError
	if !errors.As(err, &refused) {
		slog.Warn("tab_access_unread", "session_id", id, "error", err.Error())
		return TabOutOfReach
	}
	switch refused.Refusal {
	case ShareAlreadyShared, ShareNotReady:
		return TabOpen
	case ShareTabPrivate:
		return TabPrivate
	default:
		return TabOutOfReach
	}
}

// SetTabPrivate keeps a tab of the user from every agent, or opens it to them again. An
// agent that works in it loses it at once, see StopSharing, and does not get it back by
// itself. It is for a gesture of the user alone: no tool may reach it. It fails with
// ErrUnknownSession for a session that ended or that an agent opened.
//
//	err := agentSessions.SetTabPrivate(id, true)
func (a *AgentSessions) SetTabPrivate(id ID, isPrivate bool) error {
	if _, _, err := a.findTab(id); err != nil {
		return err
	}
	a.notePrivate(id, isPrivate)
	if !isPrivate {
		return nil
	}
	// After the note: a client that claims the tab meanwhile is refused, or dropped here.
	return a.StopSharing(id)
}

// notePrivate also forgets the sessions that ended.
func (a *AgentSessions) notePrivate(id ID, isPrivate bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	for other := range a.sharing.private {
		if _, isRunning := a.registry.runningEntry(other); !isRunning {
			delete(a.sharing.private, other)
		}
	}
	delete(a.sharing.private, id)
	if isPrivate {
		a.sharing.private[id] = struct{}{}
	}
}
