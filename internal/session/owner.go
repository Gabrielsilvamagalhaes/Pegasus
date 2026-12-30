package session

import (
	"slices"
)

// sessionOwner is the client that has a session: it opened it, or the user shares the
// tab with it now. The mutex of AgentSessions guards the map of them.
type sessionOwner struct {
	id OwnerID
	// lost is closed when the session stops belonging to it.
	lost chan struct{}
}

// ownership is what AgentSessions knows beside who owns what. The zero value is
// ready, and the mutex of AgentSessions guards it.
type ownership struct {
	// connected has the clients that can own a session. Since when, and who is shown to
	// the user, is for the server of the agents to tell: this is only here because
	// whether a client is there and what it gets must be decided in one step.
	connected map[OwnerID]struct{}
	// opening counts the calls of Open in progress of each client.
	opening map[OwnerID]int
	onOwned []func()
}

func (o *ownership) isConnected(owner OwnerID) bool {
	_, isConnected := o.connected[owner]
	return isConnected
}

// Connect lets a client own sessions, until Release: those it opens, and the tabs the
// user shares with it.
//
//	agentSessions.Connect(owner)
func (a *AgentSessions) Connect(owner OwnerID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.ownership.connected == nil {
		a.ownership.connected = map[OwnerID]struct{}{}
	}
	a.ownership.connected[owner] = struct{}{}
}

// Release forgets a disconnected client and what it owned. Its sessions stay open
// for the user, who controls them from then on, and no client owns them anymore. So
// does one that it is still opening, once that is done. No tab can be shared with it
// anymore.
//
//	agentSessions.Release(owner)
func (a *AgentSessions) Release(owner OwnerID) {
	a.NoteChatTab(owner, "")
	a.leaveToUser(a.disown(owner))
}

// mayUse is the one rule of who reaches a session: the client that opened it, or the
// one the user shares the tab with, for as long as it is connected and they do. A
// session without an owner is out of reach of all.
func (a *AgentSessions) mayUse(owner OwnerID, id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.isOwnedBy(owner, id)
}

// isOwnedBy runs under the mutex.
func (a *AgentSessions) isOwnedBy(owner OwnerID, id ID) bool {
	found, isOwned := a.owners[id]
	return isOwned && found.id == owner
}

// SessionLoss is closed when a session stops belonging to owner: the user stopped
// sharing it, or the client closed it or left. It already is for a session of anybody
// else. The end of the session itself is SessionEnd, and the switch of the host is
// only seen by Find.
//
//	select { case <-agentSessions.SessionLoss(owner, id): case <-copied: }
func (a *AgentSessions) SessionLoss(owner OwnerID, id ID) <-chan struct{} {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.isOwnedBy(owner, id) {
		return a.owners[id].lost
	}
	lost := make(chan struct{})
	close(lost)
	return lost
}

func (a *AgentSessions) isOwned(id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	_, isOwned := a.owners[id]
	return isOwned
}

// own runs under the mutex, as disownSession does.
func (a *AgentSessions) own(owner OwnerID, id ID) {
	a.owners[id] = sessionOwner{id: owner, lost: make(chan struct{})}
}

func (a *AgentSessions) disownSession(id ID) {
	if found, isOwned := a.owners[id]; isOwned {
		close(found.lost)
		delete(a.owners, id)
	}
}

// claim makes a client the owner of the session it opened, unless it left meanwhile:
// the panic button lets it go while Open still runs, and an owner that is gone would
// keep the session from everybody for good (issue #23, f95). It also drops the
// sessions that ended by themselves, so a client that stays connected does not pile
// them up.
func (a *AgentSessions) claim(owner OwnerID, id ID) (isOwner bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	for other := range a.owners {
		if _, isRunning := a.registry.runningEntry(other); !isRunning {
			a.disownSession(other)
		}
	}
	if !a.ownership.isConnected(owner) {
		return false
	}
	a.own(owner, id)
	return true
}

// dropOwner takes a session from the client only, or from any for an empty one.
func (a *AgentSessions) dropOwner(id ID, only OwnerID) (wasOwned bool) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	owner, isOwned := a.owners[id]
	if !isOwned || only != "" && owner.id != only {
		return false
	}
	a.disownSession(id)
	return true
}

// disown is for a client that left, and returns what it had.
func (a *AgentSessions) disown(owner OwnerID) []ID {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.ownership.connected, owner)
	owned := []ID{}
	for id, other := range a.owners {
		if other.id == owner {
			owned = append(owned, id)
			a.disownSession(id)
		}
	}
	return owned
}

// forgetClosed returns who to tell.
func (a *AgentSessions) forgetClosed(id ID) []func(ClosedByAgent) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.disownSession(id)
	return slices.Clone(a.listeners)
}

// OnOwned calls listener every time OwnedCounts changed because a client opened a
// session, or because the user shared a tab or stopped. What a client closes is told by
// OnClosed. Registry.OnOpened is earlier: by then the session is nobody's yet.
//
//	agentSessions.OnOwned(func() { emit("agentclients:changed") })
func (a *AgentSessions) OnOwned(listener func()) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.ownership.onOwned = append(a.ownership.onOwned, listener)
}

func (a *AgentSessions) tellOwned() {
	a.mutex.Lock()
	listeners := slices.Clone(a.ownership.onOwned)
	a.mutex.Unlock()
	for _, listener := range listeners {
		listener()
	}
}
