package session

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// openInTabOfUser gives a client the tab that the user has open on the host, so that
// both work in one session instead of each in their own. The tab chosen in the chat comes
// first, then the one on screen and the one opened last. It gives one per client and host: an agent that opens
// another session has work for a second shell. The tabs that the user keeps to
// themselves are left alone, and so is one that another client has.
//
// The agent gets the terminal at once at a clean prompt. Anywhere else the user stays in
// control, and the approval of the first command lets the agent in, unless
// WithFreeTabsOnly passes such a tab over.
func (a *AgentSessions) openInTabOfUser(ctx context.Context, owner OwnerID, id host.ID) (opened ID, isOpened bool) {
	for _, tab := range a.tabsOfUser(owner, id) {
		if wantsFreeTab(ctx) && a.isBusy(tab) {
			slog.Info("busy_tab_not_shared", "session_id", tab, "host_id", id)
			continue
		}
		err := a.Share(ctx, owner, tab)
		var refused *ShareError
		if errors.As(err, &refused) && refused.Refusal == ShareOnePerHost {
			return "", false
		}
		if err != nil {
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

type freeTabsKey struct{}

// WithFreeTabsOnly has Open pass over the tabs of the user that show no clean prompt: a
// program runs there, or a line is half typed. The agent gets a session of its own then.
//
//	id, err := agentSessions.Open(session.WithFreeTabsOnly(ctx), owner, hostID)
func WithFreeTabsOnly(ctx context.Context) context.Context {
	return context.WithValue(ctx, freeTabsKey{}, true)
}

func wantsFreeTab(ctx context.Context) bool { return ctx.Value(freeTabsKey{}) != nil }

// isBusy is false for a session that ended, which Share explains.
func (a *AgentSessions) isBusy(id ID) bool {
	live, err := a.registry.sessions.find(id)
	if err != nil || live.terminal == nil {
		return false
	}
	live.terminal.mutex.Lock()
	defer live.terminal.mutex.Unlock()
	return live.terminal.handBackBlock() != NotBlocked
}

// tabsOfUser returns what openInTabOfUser tries for a client, in that order.
func (a *AgentSessions) tabsOfUser(owner OwnerID, id host.ID) []ID {
	tabs := []ID{}
	for _, entry := range slices.Backward(a.registry.List()) {
		if entry.HostID == id && entry.Opener == OpenerUser {
			tabs = append(tabs, entry.SessionID)
		}
	}
	a.mutex.Lock()
	preferred := []ID{a.sharing.shown, a.sharing.ofChat[owner]}
	a.mutex.Unlock()
	for _, first := range preferred {
		if index := slices.Index(tabs, first); index > 0 {
			tabs = slices.Insert(slices.Delete(tabs, index, index+1), 0, first)
		}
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

// NoteChatTab tells which session the user chose for the answer that the chat gives now,
// or that there is none with an empty ID. It goes before the one on screen: the user may
// look elsewhere before the agent of the chat opens its session.
//
// owner is the agent of the chat that it was chosen for.
//
//	agentSessions.NoteChatTab(owner, id)
func (a *AgentSessions) NoteChatTab(owner OwnerID, id ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if id == "" {
		delete(a.sharing.ofChat, owner)
		return
	}
	a.sharing.ofChat[owner] = id
}

// ChatTab returns the session that NoteChatTab told of for a client, and otherwise the one of
// the only agent of the chat, which is not told from other clients. It is empty when there
// is none, or when it ended.
//
//	id := agentSessions.ChatTab(owner)
func (a *AgentSessions) ChatTab(owner OwnerID) ID {
	a.mutex.Lock()
	id, isChosen := a.sharing.ofChat[owner]
	if !isChosen {
		id = a.sharing.ofChat[""]
	}
	a.mutex.Unlock()
	isLive := slices.ContainsFunc(a.registry.List(), func(entry Entry) bool { return entry.SessionID == id })
	if !isLive {
		return ""
	}
	return id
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

func (a *AgentSessions) notePrivate(id ID, isPrivate bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.sharing.private[id] = isPrivate
}

// IsKeptPrivate tells whether the user kept a tab to themselves, also once its session
// ended.
//
//	if agentSessions.IsKeptPrivate(ended) { openPrivate() }
func (a *AgentSessions) IsKeptPrivate(id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.sharing.private[id]
}

// KeepPrivacy notes that a private session took the place of one in its tab, so that the
// next one in the same tab is private too. Open that session with Origin.Private: this
// comes after agents could see it. It changes nothing that the user chose meanwhile.
//
//	agentSessions.KeepPrivacy(id)
func (a *AgentSessions) KeepPrivacy(id ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if _, isChosen := a.sharing.private[id]; !isChosen {
		a.sharing.private[id] = true
	}
}
