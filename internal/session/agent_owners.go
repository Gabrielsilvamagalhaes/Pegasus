package session

import (
	"slices"
)

// sessionOwner is the client that a session belongs to. The mutex of AgentSessions
// guards the map of them.
type sessionOwner struct {
	id OwnerID
	// lost is closed when the session stops belonging to it.
	lost chan struct{}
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
	if found, isOwned := a.owners[id]; isOwned && found.id == owner {
		return found.lost
	}
	lost := make(chan struct{})
	close(lost)
	return lost
}

func (a *AgentSessions) owns(owner OwnerID, id ID) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	found, isOwned := a.owners[id]
	return isOwned && found.id == owner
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

// claim also drops the sessions that ended by themselves, so a client that
// stays connected does not pile them up.
func (a *AgentSessions) claim(owner OwnerID, id ID) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	for other := range a.owners {
		if _, isRunning := a.registry.runningEntry(other); !isRunning {
			a.disownSession(other)
		}
	}
	a.own(owner, id)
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
	delete(a.sharing.clients, owner)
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
