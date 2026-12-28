package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const (
	// withheldText stands for the text of an input until Pegasus saw that the program
	// asks for no secret. Without quotes, no text of an agent looks like it.
	withheldText = "not recorded, as it may be a secret"
	// refusedInputText is for arguments that do not fit the tool, which may hold one
	// too.
	refusedInputText = "The arguments are " + withheldText + "."
)

// inputEntry is the entry of one input in the audit. The call, which the panic button
// can abandon, and the keys come in any order: whichever is last writes what both
// know. A nil one records nothing, for a server without an audit.
type inputEntry struct {
	gate *auditGate
	id   audit.EntryID
	call ToolCall

	mutex       sync.Mutex
	isDescribed bool
	isClosed    bool
	// outcome is OutcomeNotRun until the keys left.
	outcome audit.Outcome
}

type inputEntryKey struct{}

func inputEntryOf(ctx context.Context) *inputEntry {
	entry, _ := ctx.Value(inputEntryKey{}).(*inputEntry)
	return entry
}

// recordInput writes one entry per input, also for those that are denied or refused,
// before anything happens (issue #21). Its text comes later, see noteInput.
func (g *auditGate) recordInput(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	attempt := g.attemptOf(call)
	if attempt.InvalidInput {
		attempt.Command, attempt.IsInput = refusedInputText, true
	}
	writing, stop := context.WithTimeout(context.WithoutCancel(ctx), auditWriteLimit)
	id, err := g.journal.Begin(writing, attempt)
	stop()
	if err != nil {
		slog.Error("audit_write_failed", "client_id", call.Client, "stage", "before_input", "error", err.Error())
		return nil, &AgentError{Message: unrecordedInputText}
	}
	entry := &inputEntry{gate: g, id: id, call: call, outcome: audit.OutcomeNotRun}
	defer entry.close()
	return next(context.WithValue(ctx, inputEntryKey{}, entry), call)
}

// inputText quotes what the agent chose, so that it can fake no line. What is no name
// of a key can be a secret as well as the text can.
func inputText(input SendInputInput, isNoSecret bool) string {
	lines := []string{}
	switch {
	case input.Text != "" && isNoSecret:
		lines = append(lines, "text: "+boundedField(strconv.Quote(input.Text)))
	case input.Text != "":
		lines = append(lines, "text: "+withheldText)
	}
	names := input.typed().KeyNames()
	switch {
	case len(names) > 0 && (isNoSecret || input.typed().HasKnownKeys()):
		lines = append(lines, "keys: "+boundedField(strconv.Quote(strings.Join(names, " "))))
	case len(names) > 0:
		lines = append(lines, "keys: "+withheldText)
	}
	return strings.Join(lines, "\n")
}

// noteInput adds the text to the entry, once the first look at the session told that
// it is no answer to a question for a secret. Why the look failed is lookErr. An input
// is not typed when this fails.
func noteInput(ctx context.Context, input SendInputInput, lookErr error) error {
	entry := inputEntryOf(ctx)
	if entry == nil || !isKnownNoSecret(lookErr) {
		return nil
	}
	if err := entry.describe(inputText(input, true)); err != nil {
		return &AgentError{Message: unrecordedInputText}
	}
	return nil
}

func isKnownNoSecret(lookErr error) bool {
	if lookErr == nil {
		return true
	}
	for _, known := range []error{
		session.ErrNothingRunning, session.ErrInvalidInput, session.ErrUserInControl, session.ErrHandedBack, session.ErrUnknownSession,
	} {
		if errors.Is(lookErr, known) {
			return true
		}
	}
	return false
}

func (e *inputEntry) describe(text string) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.isDescribed {
		return nil
	}
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	if err := e.gate.journal.Describe(writing, e.id, text); err != nil {
		slog.Error("audit_write_failed", "client_id", e.call.Client, "stage", "input", "entry_id", e.id, "error", err.Error())
		return fmt.Errorf("describe an input: %w", err)
	}
	e.isDescribed = true
	return nil
}

// noteInputTyped tells the entry that the keys left, or may have.
func noteInputTyped(ctx context.Context, err error) {
	entry := inputEntryOf(ctx)
	if entry == nil || err != nil && !errors.Is(err, session.ErrCommandOutcomeUnknown) {
		return
	}
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	entry.outcome = inputOutcome(err)
	if entry.isClosed {
		entry.write()
	}
}

func (e *inputEntry) close() {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.isClosed = true
	e.write()
}

// write runs under the mutex.
func (e *inputEntry) write() {
	result := audit.Result{Decision: audit.Decision(e.call.Decision()), Outcome: e.outcome}
	e.gate.finish(e.call.Client, e.id, result)
}
