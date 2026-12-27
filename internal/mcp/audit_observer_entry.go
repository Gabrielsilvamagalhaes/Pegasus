package mcp

import (
	"sync"
	"sync/atomic"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// commandEntry closes the entry of one command (issue #20, f48). It is the
// session.CommandObserver of that command alone, so an end can never be taken for
// the one of another command, and it is gone when the session lets go of it.
//
// The call and the command end in any order. Whichever comes last writes, or
// writes again, what both know.
type commandEntry struct {
	gate   *auditGate
	id     audit.EntryID
	client ClientID
	// isGiven is set under a lock of the session, so nothing may block on it.
	isGiven atomic.Bool

	// mutex is held while the entry is written, which keeps the writes in order.
	mutex sync.Mutex
	// ending is nil until the command ended.
	ending *session.CommandEnding
	// returned is what the call knew, nil while it is in progress.
	returned *audit.Result
	written  audit.Result
}

// CommandGiven implements session.CommandObserver.
func (e *commandEntry) CommandGiven() { e.isGiven.Store(true) }

// CommandEnded implements session.CommandObserver.
func (e *commandEntry) CommandEnded(ending session.CommandEnding) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.ending = &ending
	if e.returned == nil {
		return // the call is about to write
	}
	if result := e.settled(); !isSameResult(result, e.written) {
		e.write(result)
	}
}

func (e *commandEntry) callReturned(result audit.Result) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.returned = &result
	e.write(e.settled())
}

func (e *commandEntry) write(result audit.Result) {
	e.written = result
	e.gate.finish(e.client, e.id, result)
}

// settled puts what the session told over what the call saw. A command that the
// session never took did not run, and one that it took runs until it says so.
func (e *commandEntry) settled() audit.Result {
	result := *e.returned
	switch {
	case e.ending != nil:
		result.Outcome, result.ExitCode = outcomeOf(*e.ending)
	case result.Outcome == audit.OutcomeUnknown && e.isGiven.Load():
		result.Outcome = audit.OutcomeRunning
	case result.Outcome == audit.OutcomeUnknown:
		result.Outcome = audit.OutcomeNotRun
	}
	return result
}

func outcomeOf(ending session.CommandEnding) (outcome audit.Outcome, exitCode *int) {
	switch ending.State {
	case session.CommandCompleted:
		return audit.OutcomeCompleted, &ending.ExitCode
	case session.CommandNotRun:
		return audit.OutcomeNotRun, nil
	default:
		return audit.OutcomeUnknown, nil
	}
}

func isSameResult(one, other audit.Result) bool {
	isSameCode := one.ExitCode == other.ExitCode ||
		one.ExitCode != nil && other.ExitCode != nil && *one.ExitCode == *other.ExitCode
	return isSameCode && one.Outcome == other.Outcome && one.Decision == other.Decision
}
