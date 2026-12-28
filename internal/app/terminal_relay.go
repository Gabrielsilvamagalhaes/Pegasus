package app

import (
	"context"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// TerminalOutput is the payload of the "terminal:output" event. Chunk is raw
// bytes, base64 in JSON, because a chunk may end inside a UTF-8 sequence. Marks are
// the places in it that the shell integration vouches for, in order.
//
//	events.outputProduced(TerminalOutput{SessionID: id, Chunk: chunk})
type TerminalOutput struct {
	SessionID session.ID     `json:"sessionId"`
	Chunk     []byte         `json:"chunk"`
	Marks     []session.Mark `json:"marks,omitempty"`
}

// TerminalEnded is the payload of the "terminal:ended" event, the last one of
// a session.
//
//	events.sessionEnded(TerminalEnded{SessionID: id, Reason: session.EndExited})
type TerminalEnded struct {
	SessionID session.ID        `json:"sessionId"`
	Reason    session.EndReason `json:"reason"`
	// Unanswered narrows a lost connection to a server that stopped answering
	// keepalive probes (issue #9).
	Unanswered bool `json:"unanswered,omitempty"`
}

// terminalEvents delivers session events to the frontend.
type terminalEvents interface {
	outputProduced(output TerminalOutput)
	sessionEnded(ended TerminalEnded)
}

// terminalRelay forwards what sessions do to the frontend, no faster than the
// frontend asks for it. Without that, a command printing without end would
// queue output far ahead of the terminal, and Ctrl+C would seem to do nothing.
type terminalRelay struct {
	events terminalEvents

	mutex   sync.Mutex
	credits map[session.ID]*outputCredit
}

func newTerminalRelay(events terminalEvents) *terminalRelay {
	return &terminalRelay{events: events, credits: map[session.ID]*outputCredit{}}
}

// SessionOpened implements session.Observer.
//
//	relay.SessionOpened(id)
func (r *terminalRelay) SessionOpened(id session.ID) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.credits[id] = newOutputCredit()
}

// SessionOutput implements session.Observer. It blocks until the frontend has
// credit left.
//
//	relay.SessionOutput(ctx, id, chunk)
func (r *terminalRelay) SessionOutput(ctx context.Context, id session.ID, chunk []byte) {
	r.SessionMarkedOutput(ctx, id, chunk, nil)
}

// SessionMarkedOutput implements session.MarkObserver. Marks wait for credit with
// their chunk, also an empty one, so the frontend gets everything in order.
//
//	relay.SessionMarkedOutput(ctx, id, chunk, marks)
func (r *terminalRelay) SessionMarkedOutput(ctx context.Context, id session.ID, chunk []byte, marks []session.Mark) {
	if !r.creditOf(id).spend(ctx, len(chunk)) {
		return
	}
	// The event is encoded after this call returns, when chunk is reused.
	r.events.outputProduced(TerminalOutput{SessionID: id, Chunk: append([]byte(nil), chunk...), Marks: marks})
}

// SessionEnded implements session.Observer. It waits for the first credit, so
// a shell that ends at once does not report it before the frontend listens.
//
//	relay.SessionEnded(ctx, id, session.EndExited)
func (r *terminalRelay) SessionEnded(ctx context.Context, id session.ID, reason session.EndReason) {
	r.creditOf(id).waitFirstGrant(ctx)
	r.mutex.Lock()
	delete(r.credits, id)
	r.mutex.Unlock()
	r.events.sessionEnded(endedEvent(id, reason))
}

// endedEvent reports an unanswered server as a lost connection with a detail,
// so that whoever reads only the reason still says something true.
func endedEvent(id session.ID, reason session.EndReason) TerminalEnded {
	if reason == session.EndNoReply {
		return TerminalEnded{SessionID: id, Reason: session.EndConnectionLost, Unanswered: true}
	}
	return TerminalEnded{SessionID: id, Reason: reason}
}

// grantCredit ignores ended sessions: the last grants of the frontend race
// with the end of the session.
func (r *terminalRelay) grantCredit(id session.ID, bytes int) {
	if credit := r.creditOf(id); credit != nil {
		credit.grant(bytes)
	}
}

func (r *terminalRelay) creditOf(id session.ID) *outputCredit {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.credits[id]
}
