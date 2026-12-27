package approval

import (
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// ControlledTerminals tells who controls the terminals of agents.
// *session.AgentSessions implements it.
//
//	var terminals approval.ControlledTerminals = session.NewAgentSessions(hosts, hostSessions, registry)
type ControlledTerminals interface {
	Controls() []session.ControlState
	OnControlChanged(listener func(session.ControlState))
}

// FollowControl withdraws the request of a terminal when the user takes it: the
// command would not run anymore, whatever they answered. That is also so when they
// share the terminal by themselves while an agent asks for it. Call it before the
// first Ask.
//
//	queue.FollowControl(agentSessions)
func (q *Queue) FollowControl(terminals ControlledTerminals) {
	q.terminals = terminals
	terminals.OnControlChanged(func(changed session.ControlState) {
		if changed.Controller == session.ControllerUser {
			q.withdraw(changed.SessionID)
		}
	})
}

// withdraw ends the requests of a session without a pause: it was the user who
// took the terminal, not the agent who gave up.
func (q *Queue) withdraw(id session.ID) {
	for _, pending := range q.Pending() {
		if pending.SessionID == id {
			_ = q.settle(pending.ID, Decision{Verdict: Withdrawn})
		}
	}
}

// withdrawIfTaken is for a request that was just added. A terminal taken before
// that shows here, and one taken later reaches the listener.
func (q *Queue) withdrawIfTaken(request Request) (isTaken bool) {
	if q.terminals == nil || !request.Kind.needsAgentTerminal() {
		return false
	}
	isTaken = slices.ContainsFunc(q.terminals.Controls(), func(state session.ControlState) bool {
		return state.SessionID == request.SessionID && state.Controller == session.ControllerUser
	})
	if isTaken {
		q.withdraw(request.SessionID)
	}
	return isTaken
}
