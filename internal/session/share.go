package session

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// AgentClient is a connected agent, as the user can choose it for a tab.
//
//	for _, client := range agentSessions.Clients() { offer(client.ID, client.ConnectedAt) }
type AgentClient struct {
	ID          OwnerID
	ConnectedAt time.Time
	// Sessions is how many live sessions it has, shared ones included.
	Sessions int
}

// shareBook is what AgentSessions knows for sharing the tabs of the user. Who has
// a shared session is not in it: that is in AgentSessions.owners, as for any other.
// The mutex of AgentSessions guards it.
type shareBook struct {
	// clients are the connected agents, and since when.
	clients map[OwnerID]time.Time
	// offers are the questions of agents for a tab, by TabOffer.Anchor.
	offers map[ID]*TabOffer
	// quietUntil holds the hosts whose tabs no agent may ask for again yet.
	quietUntil map[host.ID]time.Time
}

func newShareBook() shareBook {
	return shareBook{clients: map[OwnerID]time.Time{}, offers: map[ID]*TabOffer{}, quietUntil: map[host.ID]time.Time{}}
}

// Connect notes a client that can be given a tab, until Release.
//
//	agentSessions.Connect(owner)
func (a *AgentSessions) Connect(owner OwnerID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.sharing.clients[owner] = a.clock.Now()
}

// Clients returns the connected agents, the longest connected first.
//
//	if len(agentSessions.Clients()) > 1 { askWhichOne() }
func (a *AgentSessions) Clients() []AgentClient {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	sessions := map[OwnerID]int{}
	for id, owner := range a.owners {
		if _, isRunning := a.registry.runningEntry(id); isRunning {
			sessions[owner]++
		}
	}
	clients := []AgentClient{}
	for id, at := range a.sharing.clients {
		clients = append(clients, AgentClient{ID: id, ConnectedAt: at, Sessions: sessions[id]})
	}
	slices.SortFunc(clients, func(one, other AgentClient) int {
		return cmp.Or(one.ConnectedAt.Compare(other.ConnectedAt), cmp.Compare(one.ID, other.ID))
	})
	return clients
}

// CheckShare tells why the user cannot share a session now, with a *ShareError, or
// returns nil. It says nothing about a client.
//
//	err := agentSessions.CheckShare(ctx, id)
func (a *AgentSessions) CheckShare(ctx context.Context, id ID) error {
	entry, live, err := a.findTab(id)
	if err != nil {
		return err
	}
	if a.isOwned(id) {
		return &ShareError{ShareAlreadyShared}
	}
	if err := a.requireShareable(ctx, entry); err != nil {
		return err
	}
	return live.checkShare()
}

// Share gives a session that the user opened to one connected client. It is for
// the user alone: for a gesture of theirs on the tab, or their answer to a request
// of the agent, which TabOffer.Accept carries out. No tool may reach it.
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
	live.sharing.Lock()
	defer live.sharing.Unlock()
	if err := a.claimTab(owner, id); err != nil {
		return err
	}
	// After the claim: whoever switches the host off meanwhile finds the session in
	// StopSharingHost, or the switch is seen here.
	err = a.requireShareable(ctx, entry)
	if err == nil {
		err = live.share()
	}
	if err != nil {
		a.dropOwner(id, owner)
		return err
	}
	slog.Info("session_shared", "session_id", id, "host_id", entry.HostID, "client_id", owner)
	return nil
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
// no session stays shared with a client that left.
func (a *AgentSessions) claimTab(owner OwnerID, id ID) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if _, isConnected := a.sharing.clients[owner]; !isConnected {
		return &ShareError{ShareAgentGone}
	}
	if _, isShared := a.owners[id]; isShared {
		return &ShareError{ShareAlreadyShared}
	}
	if a.sessionsOfAgents() >= MaxAgentSessions {
		return &ShareError{ShareTooMany}
	}
	a.owners[id] = owner
	return nil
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
	return isRunning && entry.Opener == OpenerUser && a.owns(owner, id)
}

func (a *AgentSessions) isOwned(id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	_, isOwned := a.owners[id]
	return isOwned
}

// dropOwner takes a session from the client only, or from any for an empty one.
func (a *AgentSessions) dropOwner(id ID, only OwnerID) (wasOwned bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	owner, isOwned := a.owners[id]
	if !isOwned || only != "" && owner != only {
		return false
	}
	delete(a.owners, id)
	return true
}
