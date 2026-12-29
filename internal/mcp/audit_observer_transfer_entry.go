package mcp

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
)

// transferEntry is the entry of one transfer in the audit. It says at every
// moment what a crash of the application would leave true: pending until the copy
// starts, running until it is over (issue #24). A nil one records nothing, for a
// server without an audit.
type transferEntry struct {
	gate   *auditGate
	id     audit.EntryID
	client ClientID

	// mutex keeps the writes in order: the panic button closes the entry while
	// the call it abandoned may still be about to start.
	mutex     sync.Mutex
	isStarted bool
	isClosed  bool
}

// transferEntryKey carries the entry to the gate and the tool, which learn what
// the transfer really is and how far it got.
type transferEntryKey struct{}

func transferEntryOf(ctx context.Context) *transferEntry {
	entry, _ := ctx.Value(transferEntryKey{}).(*transferEntry)
	return entry
}

// describe replaces the text of the entry, also after it was closed.
func (e *transferEntry) describe(text string) error {
	if e == nil {
		return nil
	}
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	return e.logged(e.gate.journal.Describe(writing, e.id, text))
}

// start marks the copy as running. Nothing is copied when it fails.
func (e *transferEntry) start(decision CallDecision) error {
	if e == nil {
		return nil
	}
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.isClosed {
		return errors.New("start a transfer: its entry is closed: expected an open one")
	}
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	running := audit.Result{Decision: audit.Decision(decision), Outcome: audit.OutcomeRunning}
	err := e.logged(e.gate.journal.Finish(writing, e.id, running))
	e.isStarted = err == nil
	return err
}

// close writes the result. What never started, and cannot start any more, did
// not run, whatever the call could tell.
func (e *transferEntry) close(result audit.Result) {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.isClosed = true
	if !e.isStarted && result.Outcome == audit.OutcomeUnknown {
		result.Outcome = audit.OutcomeNotRun
	}
	e.gate.finish(e.client, e.id, result)
}

func (e *transferEntry) logged(err error) error {
	if err != nil {
		slog.Error("audit_write_failed", "client_id", e.client, "stage", "transfer", "entry_id", e.id, "error", err.Error())
	}
	return err
}
