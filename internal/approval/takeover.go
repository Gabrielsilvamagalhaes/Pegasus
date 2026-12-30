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
// command would not run anymore, whatever they answered. One that was made while they
// already had it stays, see Request.ReturnsTerminal, unless they keep the agent out of
// the session. An approval that came before the terminal was free counts once it is. Call
// it before the first Ask.
//
//	queue.FollowControl(agentSessions)
func (q *Queue) FollowControl(terminals ControlledTerminals) {
	q.terminals = terminals
	terminals.OnControlChanged(func(changed session.ControlState) {
		if changed.Controller == session.ControllerUser {
			q.withdraw(changed)
		}
		if isFreeFor(changed) {
			q.release(changed.SessionID)
		}
	})
}

// withdraw ends the requests of a session without a pause: it was the user who
// took the terminal, not the agent who gave up.
func (q *Queue) withdraw(taken session.ControlState) {
	for _, pending := range q.Pending() {
		if pending.SessionID == taken.SessionID && pending.isMootFor(taken) {
			_ = q.settle(pending.ID, Decision{Verdict: Withdrawn})
		}
	}
}

// isMootFor tells whether an approval would change nothing for the agent.
func (r Request) isMootFor(taken session.ControlState) bool {
	return !r.ReturnsTerminal || taken.AgentGone
}

// withdrawIfTaken is for a request that was just added. A terminal taken before
// that shows here, and one taken later reaches the listener.
func (q *Queue) withdrawIfTaken(request Request) (isTaken bool) {
	if q.terminals == nil {
		return false
	}
	controls := q.terminals.Controls()
	index := slices.IndexFunc(controls, func(state session.ControlState) bool {
		return state.SessionID == request.SessionID && state.Controller == session.ControllerUser
	})
	if index < 0 || !request.isMootFor(controls[index]) {
		return false
	}
	q.withdraw(controls[index])
	return true
}
