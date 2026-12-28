package mcp

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// Issue #21: "sudo true; sh" was approved, and "sudo -n id" as an input of that shell ran
// as root with no question about sudo.
func TestAnInputThatCouldEscalateIsRefused(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	typed := desk.typedAfter(func() {
		for _, text := range []string{"sudo -n id -un", "ls; sudo id", "/usr/bin/s?do id", "$x id", "eval $x", "su", "`x`", "bash"} {
			expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: text, Keys: "enter"})), inputCommandText)
		}
	})
	if desk.expectNoQuestion(t); typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.expectInputEntry(t, "text: \"bash\"\nkeys: \"enter\"", Undecided, audit.OutcomeNotRun)
	for _, text := range []string{"y", "", "yes please", "3", "/dev/sda1", "me@example.com", "12:30"} {
		results := desk.send(t.Context(), SendInputInput{Text: text, Keys: "backspace"})
		if asked := desk.answer(t, approval.Denied); asked.Kind != approval.InputKind {
			t.Errorf("%q: asked %+v, want the usual question", text, asked)
		}
		receive(t, results)
		desk = newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	}
}

func (d *inputDesk) sends(t *testing.T, input SendInputInput) {
	t.Helper()
	results := d.send(t.Context(), input)
	d.answer(t, approval.Approved)
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusRunning {
		t.Fatalf("send_input = %+v, want it typed", output)
	}
}

// Each half says nothing, and Tab and the history bring what no text has.
func TestAnInputIsJudgedWithTheLineItGoesOnWith(t *testing.T) {
	enter := SendInputInput{Keys: "enter"}
	for name, tc := range map[string]struct {
		before SendInputInput
		shown  string
		then   SendInputInput
		want   string
	}{
		"two halves":         {SendInputInput{Text: "sud"}, "sud", SendInputInput{Text: "o id", Keys: "enter"}, inputCommandText},
		"Tab completed it":   {SendInputInput{Text: "sud", Keys: "tab"}, "sudo id", enter, inputCommandText},
		"it was in history":  {SendInputInput{Keys: "up"}, "sudo id", enter, inputCommandText},
		"a harmless line":    {SendInputInput{Keys: "up"}, "ls", enter, ""},
		"more text after up": {SendInputInput{Keys: "up"}, "ls", SendInputInput{Text: "x", Keys: "enter"}, unseenLineText},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
			desk.ssh.Shell(0).Print("\r\n\x1b[?2004hnested$ ")
			desk.awaitShown(t, "nested$ ")
			desk.sends(t, tc.before)
			desk.ssh.Shell(0).Print(tc.shown)
			desk.awaitShown(t, tc.shown)
			results := desk.send(t.Context(), tc.then)
			if tc.want != "" {
				expectRefusal(t, receive(t, results), tc.want)
				desk.expectNoQuestion(t)
				return
			}
			desk.answer(t, approval.Denied)
			receive(t, results)
		})
	}
}

// Issue #21: Ctrl+D hands over a line that is not empty without ending it, and what comes
// next goes on with it.
func TestALineIsJudgedWholeUntilSomethingEndsIt(t *testing.T) {
	for name, tc := range map[string]struct{ before, then SendInputInput }{
		"Ctrl+D":            {SendInputInput{Text: "sud", Keys: "ctrl+d"}, SendInputInput{Text: "o -n id -un", Keys: "enter"}},
		"erased before":     {SendInputInput{Text: "x", Keys: "backspace"}, SendInputInput{Text: "sudo -n id", Keys: "enter"}},
		"Escape in between": {SendInputInput{Text: "sud", Keys: "escape"}, SendInputInput{Text: "o -n id", Keys: "enter"}},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
			desk.sends(t, tc.before)
			typed := desk.typedAfter(func() {
				expectRefusal(t, receive(t, desk.send(t.Context(), tc.then)), inputCommandText)
			})
			if desk.expectNoQuestion(t); typed != "" {
				t.Errorf("typed %q", typed)
			}
		})
	}
}

func TestEnterDoesNotFollowKeysThatBringAnUnseenLine(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalRunsMenu).waiting(t)
	desk.ssh.Shell(0).Print("\r\n\x1b[?2004hnested$ ")
	desk.awaitShown(t, "nested$ ")
	expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Keys: "up enter"})), unseenLineText)
	// A menu is no line editor.
	desk.ssh.Shell(0).Print("\x1b[?2004l\r\nPick one")
	desk.awaitShown(t, "Pick one")
	results := desk.send(t.Context(), SendInputInput{Keys: "down enter"})
	desk.answer(t, approval.Denied)
	receive(t, results)
}

// FakeLogins are sessions with the login they were opened for.
type FakeLogins []session.Entry

func (f FakeLogins) List() []session.Entry { return f }

// A root login has nothing to escalate to, as for a command.
func TestAnInputAsRootIsAskedAboutAsAnyOther(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	view, err := desk.sessions.LookAtInput(t.Context(), session.OwnerID(desk.client(t)), desk.id, yes.typed())
	if err != nil {
		t.Fatal(err)
	}
	for login, want := range map[string]string{"root": "", "deploy": inputCommandText, "Root": inputCommandText} {
		attempt := inputAttempt{
			gate:  inputGate{sessions: desk.sessions, logins: FakeLogins{{SessionID: desk.id, User: login}}},
			call:  ToolCall{Client: desk.client(t)},
			input: SendInputInput{SessionID: desk.id, Text: "sudo id"},
		}
		got := ""
		if err := attempt.commandRefusal(t.Context(), view); err != nil {
			got = err.Error()
		}
		if !strings.Contains(got, want) || (got == "") != (want == "") {
			t.Errorf("%s: commandRefusal() = %q, want %q", login, got, want)
		}
	}
}
