package mcp

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// Issue #21: a program asked for a password when the user took over, and nobody looks at
// the terminal then.
func TestAnInputNobodyLookedAtIsRecordedWithoutItsText(t *testing.T) {
	for name, stop := range map[string]func(*testing.T, *inputDesk){
		"the user in control": func(t *testing.T, d *inputDesk) { d.press(t, "k") },
		"the command ended":   func(t *testing.T, d *inputDesk) { receive(t, d.send(t.Context(), SendInputInput{Keys: "ctrl+c"})) },
		"the session closed": func(t *testing.T, d *inputDesk) {
			if err := d.registry.Sessions().Close(d.id); err != nil {
				t.Error(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDesk(t, sessiontest.TerminalHidesLines).waiting(t)
			stop(t, desk)
			receive(t, desk.send(t.Context(), SendInputInput{Text: "hunter2", Keys: "enter"}))
			receive(t, desk.send(t.Context(), SendInputInput{Text: "hunter2\n", Keys: "hunter2"}))
			if everything, _ := json.Marshal(recorded(t, desk.journal)); strings.Contains(string(everything), "hunter2") {
				t.Errorf("recorded %s, want nothing of the text", everything)
			}
		})
	}
}

// Under sudo only the first letter tells whether the program hides what is typed.
func TestAnInputUnderSudoIsRecordedOnceItWasShown(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalRunsSudo).waiting(t)
	results := desk.send(t.Context(), SendInputInput{Text: "hunter2", Keys: "enter"})
	desk.answer(t, approval.Approved)
	output := answered[RunCommandOutput](t, receive(t, results))
	if output.Status != StatusFirstKeyTyped || !strings.Contains(output.Notice, `"h"`) || !strings.Contains(output.Notice, "Ctrl+U followed") || strings.Contains(output.Notice, notTyped) {
		t.Errorf("send_input = %+v, want the key that was typed", output)
	}
	desk.expectInputEntry(t, "text: "+withheldText+"\nkeys: \"enter\"\n"+`Only the first key was typed: "h". Ctrl+U followed, to take it back.`, ApprovedByUser, audit.OutcomeFirstKeyTyped)
	expectLimit(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "hunter2\n"})), "For Enter write enter in keys")
	desk.expectInputEntry(t, "text: "+withheldText, Undecided, audit.OutcomeNotRun)

	results = desk.send(t.Context(), yes)
	desk.answer(t, approval.Approved)
	desk.awaitTyped(t, "\x15y")
	desk.ssh.Shell(0).Print("y")
	receive(t, results)
	// The first key may still be on the line, so Enter comes with the warning.
	desk.expectInputEntry(t, yesWarned, ApprovedByUser, audit.OutcomeCompleted)
}

// Issue #21: a program under sudo took one key without showing it, acted on it and ended.
// The agent read that nothing was typed, and the audit said so too.
func TestAKeyThatEndsTheProgramIsRecordedAsTyped(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalRunsSudo)
	desk.readsKey.Store(true)
	desk.waiting(t)
	results := desk.send(t.Context(), SendInputInput{Text: "quit", Keys: "enter"})
	desk.answer(t, approval.Approved)
	output := answered[RunCommandOutput](t, receive(t, results))
	if output.Status != StatusFirstKeyTyped || !strings.Contains(output.Notice, `"q"`) {
		t.Errorf("send_input = %+v, want the key that was typed", output)
	}
	entries := recorded(t, desk.journal)
	last := entries[len(entries)-1]
	if expectEntry(t, last, ApprovedByUser, audit.OutcomeFirstKeyTyped, -1); !strings.Contains(last.Command, "\n"+`Only the first key was typed: "q".`) {
		t.Errorf("entry = %q, want the key", last.Command)
	}
}

func (d *inputDesk) awaitTyped(t *testing.T, end string) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); !strings.HasSuffix(d.ssh.Shell(0).Typed(), end); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("typed %q, want it to end in %q", d.ssh.Shell(0).Typed(), end)
		}
	}
}

// The shell may say so before or after the call returned.
func TestTheRecordTellsThatTheShellGotTheInput(t *testing.T) {
	journal := openAuditJournal(t)
	call := ToolCall{Input: yes, record: &callRecord{}}
	call.Decide(ApprovedByUser)
	steps := []func(*inputEntry){
		func(e *inputEntry) { _ = e.describe(inputText(yes, true)) }, (*inputEntry).InputLeftToShell, (*inputEntry).close,
	}
	for _, order := range [][]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}} {
		id, err := journal.Begin(t.Context(), audit.Attempt{Command: inputText(yes, false), IsInput: true})
		if err != nil {
			t.Fatal(err)
		}
		entry := &inputEntry{gate: &auditGate{journal: journal}, id: id, call: call, outcome: audit.OutcomeCompleted}
		for _, step := range order {
			steps[step](entry)
		}
		entries := recorded(t, journal)
		last := entries[len(entries)-1]
		if last.Command != yesRecorded+"\n"+leftInputText || last.Outcome != audit.OutcomeCompleted {
			t.Errorf("%v: entry = %+v, want the text and that the shell ran it", order, last)
		}
	}
	unknown := &inputEntry{gate: &auditGate{journal: journal}, id: 1, call: call}
	unknown.InputLeftToShell()
	if first := recorded(t, journal)[0]; first.Command != "text: "+withheldText+"\nkeys: \"enter\"\n"+leftInputText {
		t.Errorf("entry = %q, want no text that may be a secret", first.Command)
	}
}

func TestOnlyALookAtTheProgramGivesTheTextAway(t *testing.T) {
	for _, failure := range []error{
		session.ErrNothingRunning, session.ErrUserInControl, session.ErrHandedBack, session.ErrUnknownSession, session.ErrScreenChanged,
		session.ErrSecretAsked, session.ErrEchoUnknown, session.ErrAnsweringSudo, errors.New("anything else"),
	} {
		journal := &FakeAuditJournal{}
		entry := &inputEntry{gate: &auditGate{journal: journal}}
		ctx := withInputEntry(t.Context(), entry)
		for _, view := range []session.InputView{{}, {IsUnproven: true}} {
			if err := noteInput(ctx, yes, view, failure); err != nil || len(journal.descriptions) != 0 {
				t.Errorf("%v: recorded %q, %v; want nothing", failure, journal.descriptions, err)
			}
		}
		_ = noteInput(ctx, yes, session.InputView{IsUnproven: true}, nil)
		_ = noteInput(ctx, yes, session.InputView{}, session.ErrInvalidInput)
		_ = noteInput(ctx, yes, session.InputView{}, nil)
		if !slices.Equal(journal.descriptions, []string{yesRecorded}) {
			t.Errorf("recorded %q, want it once", journal.descriptions)
		}
	}
}
