package mcp

import (
	"cmp"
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
	// leftInputText is a line of its own after the text. Without quotes, no text of an
	// agent looks like it.
	leftInputText = "The command ended without reading it, and the shell ran it as a command."
	// warnedInputText is another one.
	warnedInputText = "The user approved it with the warning that it can run as root."
)

// inputEntry is the entry of one input in the audit. The call, which the panic button
// can abandon, and the keys come in any order: whichever is last writes what both
// know. A nil one records nothing, for a server without an audit.
type inputEntry struct {
	gate *auditGate
	id   audit.EntryID
	call ToolCall

	mutex sync.Mutex
	// text is what was asked for, once it is known to be no secret.
	text string
	// isWarned is set when the user approved it knowing that it can run as root, and isLeft
	// when the shell got it.
	isWarned bool
	isLeft   bool
	// firstKey is the line about the only key that was typed, if that is so.
	firstKey string
	isClosed bool
	// outcome is OutcomeNotRun until the keys left.
	outcome audit.Outcome
}

type inputEntryKey struct{}

func withInputEntry(ctx context.Context, entry *inputEntry) context.Context {
	return context.WithValue(ctx, inputEntryKey{}, entry)
}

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
	return next(session.WithInputObserver(withInputEntry(ctx, entry), entry), call)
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
// it is no answer to a question for a secret. Why the look failed is lookErr: only one
// that is about the form of the input came after that question. Under the control of the
// user, or after the end of the command, nobody looked. An input is not typed when this
// fails.
func noteInput(ctx context.Context, input SendInputInput, view session.InputView, lookErr error) error {
	entry := inputEntryOf(ctx)
	isLookedAt := lookErr == nil || errors.Is(lookErr, session.ErrInvalidInput)
	if entry == nil || !isLookedAt || view.IsUnproven {
		return nil
	}
	if err := entry.describe(inputText(input, true)); err != nil {
		return &AgentError{Message: unrecordedInputText}
	}
	return nil
}

// describe keeps the first text. A later look at the same input adds nothing.
func (e *inputEntry) describe(text string) error {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if e.text != "" {
		return nil
	}
	if err := e.writeText(text); err != nil {
		return err
	}
	e.text = text
	return nil
}

// InputLeftToShell implements session.InputObserver.
func (e *inputEntry) InputLeftToShell() {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	e.isLeft = true
	_ = e.rewriteText() // a failure is in the log
}

// noteRootWarning tells the entry whether the approval that counts came with the warning
// that the input can run as root. The input is not typed when this fails.
func noteRootWarning(ctx context.Context, isWarned bool) error {
	entry := inputEntryOf(ctx)
	if entry == nil {
		return nil
	}
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	if entry.isWarned == isWarned {
		return nil
	}
	entry.isWarned = isWarned
	if err := entry.rewriteText(); err != nil {
		return &AgentError{Message: unrecordedInputText}
	}
	return nil
}

// rewriteText is for something new about the input. It runs under the mutex.
func (e *inputEntry) rewriteText() error {
	return e.writeText(cmp.Or(e.text, inputText(e.input(), false)))
}

func (e *inputEntry) input() SendInputInput {
	input, _ := e.call.Input.(SendInputInput)
	return input
}

// writeText runs under the mutex.
func (e *inputEntry) writeText(text string) error {
	if e.firstKey != "" {
		text += "\n" + e.firstKey
	}
	if e.isWarned {
		text += "\n" + warnedInputText
	}
	if e.isLeft {
		text += "\n" + leftInputText
	}
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	if err := e.gate.journal.Describe(writing, e.id, text); err != nil {
		slog.Error("audit_write_failed", "client_id", e.call.Client, "stage", "input", "entry_id", e.id, "error", err.Error())
		return fmt.Errorf("describe an input: %w", err)
	}
	return nil
}

// noteInputTyped tells the entry that the keys left, or may have, or that only the first one
// did. A text that nobody knew about before was shown by the program when all of it left, so
// it is no secret.
func noteInputTyped(ctx context.Context, err error) {
	entry, outcome := inputEntryOf(ctx), inputOutcome(err)
	if entry == nil || outcome == audit.OutcomeNotRun {
		return
	}
	if err == nil {
		_ = entry.describe(inputText(entry.input(), true)) // a failure is in the log
	}
	entry.mutex.Lock()
	defer entry.mutex.Unlock()
	entry.outcome = outcome
	if first := (*session.FirstKeyError)(nil); errors.As(err, &first) {
		entry.firstKey = firstKeyText(first)
		_ = entry.rewriteText() // a failure is in the log
	}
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
