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
	// MaxAgentSessionsPerClient is of the MaxAgentSessions, openings included.
	MaxAgentSessionsPerClient = 6
)

// Reasons AgentSessions.Open fails that only concern the client that calls.
var (
	// ErrTooManyClientOpenings means that MaxAgentOpeningsPerClient was reached.
	ErrTooManyClientOpenings = errors.New("the client is opening too many sessions")
	// ErrTooManyClientSessions means that MaxAgentSessionsPerClient was reached.
	ErrTooManyClientSessions = errors.New("the client has too many sessions open")
)

// ownership is what AgentSessions knows beside who owns what. The zero value is
// ready, and the mutex of AgentSessions guards it.
type ownership struct {
	// opening counts the calls of Open in progress of each client.
	opening map[OwnerID]int
	onOwned []func()
}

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

// clientLimitReached runs under the mutex.
func (a *AgentSessions) clientLimitReached(owner OwnerID) error {
	opening := a.ownership.opening[owner]
	switch {
	case opening >= MaxAgentOpeningsPerClient:
		return ErrTooManyClientOpenings
	case opening+a.countOwned()[owner] >= MaxAgentSessionsPerClient:
		return ErrTooManyClientSessions
	default:
		return nil
	}
}

// OwnedCounts returns how many live sessions each client owns, and nothing for a
// client without any. Those whose client disconnected are nobody's.
//
//	sessions := agentSessions.OwnedCounts()[owner]
func (a *AgentSessions) OwnedCounts() map[OwnerID]int {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return a.countOwned()
}

// countOwned runs under the mutex.
func (a *AgentSessions) countOwned() map[OwnerID]int {
	counts := map[OwnerID]int{}
	for id, owner := range a.owners {
		if _, isRunning := a.registry.runningEntry(id); isRunning {
			counts[owner]++
		}
	}
	return counts
}

// OnOwned calls listener every time a client came to own a session from now on.
// Registry.OnOpened is earlier: by then the session is nobody's yet.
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

// mayUse is the one rule of who reaches a session: the client that owns it, or one
// the user shares it with. A session without an owner is out of reach of all.
func (a *AgentSessions) mayUse(owner OwnerID, id ID) bool {
	return a.owns(owner, id) || slices.Contains(sharedWith(owner), id)
}

// sharedWith returns the tabs of the user that they share with a client. There are
// none before issue #22, which fills this in.
func sharedWith(OwnerID) []ID { return nil }
