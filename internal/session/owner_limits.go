package session

import (
	"errors"
	"slices"
)

// Limits of one client, beside those of all clients together. They keep one that
// asks for a lot from leaving nothing to the others: two sessions, and so the two
// requests that can wait for the user in them, and one opening. They are no
// defence against a program that connects many times or reconnects, because each
// connection is a client. The limits of all clients together hold for that.
const (
	// MaxAgentOpeningsPerClient is of the MaxAgentOpenings.
	MaxAgentOpeningsPerClient = 2
	// MaxAgentSessionsPerClient is of the MaxAgentSessions, openings and the tabs that
	// the user shares with the client included.
	MaxAgentSessionsPerClient = 6
)

// Reasons AgentSessions.Open fails that only concern the client that calls.
var (
	// ErrTooManyClientOpenings means that MaxAgentOpeningsPerClient was reached.
	ErrTooManyClientOpenings = errors.New("the client is opening too many sessions")
	// ErrTooManyClientSessions means that MaxAgentSessionsPerClient was reached.
	ErrTooManyClientSessions = errors.New("the client has too many sessions open")
)

func (o *ownership) startOpening(owner OwnerID) {
	if o.opening == nil {
		o.opening = map[OwnerID]int{}
	}
	o.opening[owner]++
}

func (o *ownership) endOpening(owner OwnerID) {
	o.opening[owner]--
	if o.opening[owner] == 0 {
		delete(o.opening, owner)
	}
}

// clientLimitReached runs under the mutex, as isClientFull does.
func (a *AgentSessions) clientLimitReached(owner OwnerID) error {
	switch {
	case a.ownership.opening[owner] >= MaxAgentOpeningsPerClient:
		return ErrTooManyClientOpenings
	case a.isClientFull(owner):
		return ErrTooManyClientSessions
	default:
		return nil
	}
}

// isClientFull holds for what the client opens and for what the user shares with it.
func (a *AgentSessions) isClientFull(owner OwnerID) bool {
	return a.ownership.opening[owner]+a.countOwned()[owner] >= MaxAgentSessionsPerClient
}

// OwnedCounts returns how many live sessions each client has, and nothing for a
// client without any. The tabs that the user shares with it count, and no other tab of
// the user does. Those whose client disconnected are nobody's.
//
//	sessions := agentSessions.OwnedCounts()[owner]
func (a *AgentSessions) OwnedCounts() map[OwnerID]int {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.countOwned()
}

// OwnedIDs returns the live sessions of one client.
//
//	sessions := agentSessions.OwnedIDs(owner)
func (a *AgentSessions) OwnedIDs(owner OwnerID) []ID {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	owned := []ID{}
	for id := range a.owners {
		if _, isRunning := a.registry.runningEntry(id); isRunning && a.isOwnedBy(owner, id) {
			owned = append(owned, id)
		}
	}
	slices.Sort(owned)
	return owned
}

// countOwned runs under the mutex.
func (a *AgentSessions) countOwned() map[OwnerID]int {
	counts := map[OwnerID]int{}
	for id, owner := range a.owners {
		if _, isRunning := a.registry.runningEntry(id); isRunning {
			counts[owner.id]++
		}
	}
	return counts
}
