package session

import (
	"context"
	"errors"
	"log/slog"
	"maps"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// shareBook is what AgentSessions knows for sharing the tabs of the user. Who has
// a shared session is not in it: that is in AgentSessions.owners, as for any other.
// The mutex of AgentSessions guards it.
type shareBook struct {
	// private is what the user chose for a tab: true keeps it from every agent. A session
	// that ended stays, for the one that takes its place, see KeepPrivacy.
	private map[ID]bool
	// shown is the session on screen, see NoteShownTab.
	shown ID
	// ofChat has the session that the user chose in the chat for each agent of it, see
	// NoteChatTab.
	ofChat map[OwnerID]ID
}

func newShareBook() shareBook { return shareBook{private: map[ID]bool{}, ofChat: map[OwnerID]ID{}} }

func (b *shareBook) isPrivate(entry Entry) bool {
	if isPrivate, isChosen := b.private[entry.SessionID]; isChosen {
		return isPrivate
	}
	return entry.startsPrivate
}

// CheckShare tells why a client cannot get a session of the user now, with a
// *ShareError, or returns nil. It says nothing about a client.
//
//	err := agentSessions.CheckShare(ctx, id)
func (a *AgentSessions) CheckShare(ctx context.Context, id ID) error {
	entry, live, err := a.findTab(id)
	if err != nil {
		return err
	}
	if err := a.requireShareable(ctx, entry); err != nil {
		return err
	}
	a.mutex.Lock()
	_, isShared := a.owners[id]
	isPrivate := a.sharing.isPrivate(entry)
	a.mutex.Unlock()
	switch {
	case isShared:
		return &ShareError{ShareAlreadyShared}
	case isPrivate:
		return &ShareError{ShareTabPrivate}
	default:
		return live.checkShare()
	}
}

// Share gives a session that the user opened to one connected client. A tool reaches
// it through Open alone, for a tab that the user did not make private.
//
// The user stays in control, so nothing is typed for the agent before HandBack. The
// agent reads nothing of what the terminal showed before: what it can read once the
// user hands the terminal over starts here, or at the next clean prompt when
// something else than an empty one is on the screen. It fails with a *ShareError.
//
//	err := agentSessions.Share(ctx, owner, id)
func (a *AgentSessions) Share(ctx context.Context, owner OwnerID, id ID) error {
	entry, live, err := a.findTab(id)
	if err != nil {
		return err
	}
	err = a.giveTab(ctx, owner, entry, live)
	// Also after a refusal: for a moment the tab counted for the client.
	a.tellOwned()
	if err != nil {
		return err
	}
	slog.Info("session_shared", "session_id", id, "host_id", entry.HostID, "client_id", owner)
	return nil
}

func (a *AgentSessions) giveTab(ctx context.Context, owner OwnerID, entry Entry, live *liveSession) error {
	live.sharing.Lock()
	defer live.sharing.Unlock()
	if err := a.claimTab(owner, entry); err != nil {
		return err
	}
	// After the claim: whoever switches the host off meanwhile finds the session in
	// StopSharingHost, or the switch is seen here.
	err := a.requireShareable(ctx, entry)
	if err == nil {
		err = live.share()
	}
	if err != nil {
		a.dropOwner(entry.SessionID, owner)
	}
	return err
}

// StopSharing takes a shared session from its agent, at once and whoever controls
// the terminal: no tool finds it anymore, a call in progress returns, and what was
// not typed for the agent yet never is. The session goes on for the user. It does
// nothing for one that is not shared, and fails with ErrUnknownSession for one that
// ended or that an agent opened. It waits for no server.
//
//	err := agentSessions.StopSharing(id)
func (a *AgentSessions) StopSharing(id ID) error {
	if _, _, err := a.findTab(id); err != nil {
		return err
	}
	if !a.detach(id, "") {
		// Its client may be leaving at this moment, and no owner is left to drop.
		a.leaveToUser([]ID{id})
	}
	return nil
}

// detach is StopSharing for the session of one client, or of whichever has it. It
// returns whether there was one.
func (a *AgentSessions) detach(id ID, only OwnerID) (wasOwned bool) {
	if !a.dropOwner(id, only) {
		return false
	}
	a.leaveToUser([]ID{id})
	a.tellOwned()
	slog.Info("session_sharing_stopped", "session_id", id)
	return true
}

// StopSharingHost is StopSharing for every shared session on a host, for when it is
// disabled for the agent or deleted. Enabling it again shares nothing.
//
//	agentSessions.StopSharingHost(id)
func (a *AgentSessions) StopSharingHost(id host.ID) {
	for _, entry := range a.registry.List() {
		if entry.HostID == id && entry.Opener == OpenerUser {
			// It fails for a session that ended meanwhile.
			_ = a.StopSharing(entry.SessionID)
		}
	}
}

// findTab finds a live session that the user opened.
func (a *AgentSessions) findTab(id ID) (Entry, *liveSession, error) {
	entry, isRunning := a.registry.runningEntry(id)
	if !isRunning {
		return Entry{}, nil, &ShareError{ShareSessionOver}
	}
	if entry.Opener != OpenerUser {
		return Entry{}, nil, &ShareError{ShareOfAgent}
	}
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return Entry{}, nil, &ShareError{ShareSessionOver}
	}
	return entry, live, nil
}

func (a *AgentSessions) requireShareable(ctx context.Context, entry Entry) error {
	if entry.HostID == "" {
		return &ShareError{ShareNoSavedHost}
	}
	err := a.requireEnabled(ctx, entry.HostID)
	if errors.Is(err, ErrHostNotEnabled) {
		return &ShareError{ShareHostNotEnabled}
	}
	return err
}

// claimTab makes a connected client the owner. Release cannot come in between, so
// no session stays shared with a client that left. Two calls of one client cannot both
// pass either, so it never gets a second tab on the host.
func (a *AgentSessions) claimTab(owner OwnerID, entry Entry) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	_, isShared := a.owners[entry.SessionID]
	switch {
	case !a.ownership.isConnected(owner):
		return &ShareError{ShareAgentGone}
	case isShared:
		return &ShareError{ShareAlreadyShared}
	case a.sharing.isPrivate(entry):
		return &ShareError{ShareTabPrivate}
	case a.sessionsOfAgents() >= MaxAgentSessions:
		return &ShareError{ShareTooMany}
	case a.isClientFull(owner):
		return &ShareError{ShareAgentFull}
	case a.hasTabOn(owner, entry.HostID):
		return &ShareError{ShareOnePerHost}
	}
	a.own(owner, entry.SessionID)
	return nil
}

// hasTabOn tells whether the client has a tab of the user on the host. It runs under the
// mutex.
func (a *AgentSessions) hasTabOn(owner OwnerID, host host.ID) bool {
	for id := range a.owners {
		entry, isRunning := a.registry.runningEntry(id)
		isTab := isRunning && entry.Opener == OpenerUser && entry.HostID == host
		if isTab && a.isOwnedBy(owner, id) {
			return true
		}
	}
	return false
}

// sessionsOfAgents counts what MaxAgentSessions limits. It runs under the mutex.
func (a *AgentSessions) sessionsOfAgents() int {
	count := a.registry.runningOf(OpenerAgent)
	for opening := range maps.Values(a.opening) {
		count += opening
	}
	for id := range a.owners {
		if entry, isRunning := a.registry.runningEntry(id); isRunning && entry.Opener == OpenerUser {
			count++
		}
	}
	return count
}

// IsSharedWith tells whether the user shares a session of theirs with this client
// now. It does not look at the switch of the host.
//
//	if agentSessions.IsSharedWith(owner, id) { recordItsID() }
func (a *AgentSessions) IsSharedWith(owner OwnerID, id ID) bool {
	entry, isRunning := a.registry.runningEntry(id)
	return isRunning && entry.Opener == OpenerUser && a.mayUse(owner, id)
}
