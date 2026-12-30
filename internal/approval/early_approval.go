package approval

import (
	"context"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// This file is about approvals that come before the terminal can take the command: the
// user has it, and no clean prompt shows. They are kept, and count once one does, so
// that nobody has to come back only to approve.

// OnApproved calls listener when a request was approved and still waits, because its
// terminal is not free. OnSettled tells of its end, as of any other.
//
//	queue.OnApproved(func(pending approval.Pending) { showAsApproved(pending) })
func (q *Queue) OnApproved(listener func(Pending)) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	q.onApproved = append(q.onApproved, listener)
}

// approve settles a request, at once unless it has to wait for its terminal.
func (q *Queue) approve(id ID, decision Decision) error {
	pending, err := q.find(id)
	if err != nil {
		return err
	}
	if q.terminals == nil || !pending.ReturnsTerminal {
		return q.settle(id, decision)
	}
	approved, err := q.noteEarly(id, decision)
	if err != nil {
		return err
	}
	// After the note: a terminal that gets free from here on reaches the listener.
	if !q.releaseIfFree(pending.SessionID) {
		q.tellApproved(approved)
	}
	return nil
}

// noteEarly takes the first approval only, as settle does.
func (q *Queue) noteEarly(id ID, decision Decision) (Pending, error) {
	q.mutex.Lock()
	defer q.mutex.Unlock()
	index := slices.IndexFunc(q.waiting, func(waiting waitingRequest) bool { return waiting.ID == id })
	if index < 0 || q.waiting[index].early != nil {
		return Pending{}, notPending(id)
	}
	q.waiting[index].early, q.waiting[index].IsApproved = &decision, true
	return q.waiting[index].Pending, nil
}

func (q *Queue) isApproved(id ID) bool {
	pending, err := q.find(id)
	return err == nil && pending.IsApproved
}

// releaseIfFree settles what was approved early in a session whose terminal the agent
// can have now, and tells whether it can.
func (q *Queue) releaseIfFree(id session.ID) (isFree bool) {
	if q.terminals != nil {
		controls := q.terminals.Controls()
		index := slices.IndexFunc(controls, func(state session.ControlState) bool { return state.SessionID == id })
		if index >= 0 && !isFreeFor(controls[index]) {
			return false
		}
	}
	q.release(id)
	return true
}

// isFreeFor tells whether the agent has the terminal, or an approval can give it back.
func isFreeFor(state session.ControlState) bool {
	return state.Controller == session.ControllerAgent || !state.AgentGone && state.Blocked == session.NotBlocked
}

func (q *Queue) release(id session.ID) {
	q.mutex.Lock()
	waiting := slices.Clone(q.waiting)
	q.mutex.Unlock()
	for _, request := range waiting {
		if request.SessionID == id && request.early != nil {
			_ = q.settle(request.ID, *request.early)
		}
	}
}

// forgetEarly tells whoever wants an approval kept that nothing ran.
func (w waitingRequest) forgetEarly() {
	if w.early != nil {
		w.early.Conclude(context.Background(), false)
	}
}

func (q *Queue) tellApproved(pending Pending) {
	q.mutex.Lock()
	listeners := slices.Clone(q.onApproved)
	q.mutex.Unlock()
	for _, listener := range listeners {
		listener(pending)
	}
}
