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
		for _, text := range []string{"sudo -n id -un", "ls; sudo id", "/usr/bin/s?do id", "s''udo id", "eval 'sudo id'", "su"} {
			expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: text, Keys: "enter"})), inputCommandText)
		}
	})
	if desk.expectNoQuestion(t); typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.expectInputEntry(t, "text: \"su\"\nkeys: \"enter\"", Undecided, audit.OutcomeNotRun)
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
		attempt.input = SendInputInput{SessionID: desk.id, Keys: "up enter"}
		if reason := attempt.rootWarning(t.Context(), view); (reason == "") != (want == "") {
			t.Errorf("%s: rootWarning() = %q", login, reason)
		}
	}
}

// underSudo has "sudo true; sh" run, which the user approved: whatever that shell reads
// can use the ticket.
func (d *inputDesk) underSudo(t *testing.T) *inputDesk {
	t.Helper()
	results := d.start(t.Context(), "sudo true; sh")
	if asked := d.answer(t, approval.Approved); asked.Kind != approval.SudoKind {
		t.Fatalf("asked %+v, want sudo", asked)
	}
	if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusRunning {
		t.Fatalf("run_command = %+v, want it running", output)
	}
	return d
}

// refuses has the user deny an input with a message, so that the agent may ask again.
func (d *inputDesk) refuses(t *testing.T, input SendInputInput) approval.Pending {
	t.Helper()
	results := d.send(t.Context(), input)
	asked := receive(t, d.asked)
	if err := d.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Denied, Message: "no"}); err != nil {
		t.Fatal(err)
	}
	receive(t, results)
	receive(t, d.settled) // which holds nine
	return asked
}

// Issue #21: common answers were refused, because a shell could make a command of them.
// Nothing tells the two apart, so the user reads what it can be.
func TestATextThatCouldHideACommandIsAskedAboutWithTheWarning(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	for _, text := range []string{"it's", "~/x", "$HOME/x", "SELECT * FROM t;", "$a$b id", "bash", `sud\`} {
		asked := desk.refuses(t, SendInputInput{Text: text, Keys: "enter"})
		if asked.Kind != approval.InputKind || asked.Reason != approval.InputHiddenCommand {
			t.Errorf("%q: asked %+v, want the reason %q", text, asked.Request, approval.InputHiddenCommand)
		}
	}
	for _, text := range []string{"y", "3", "/dev/sda1", "me@example.com"} {
		if asked := desk.refuses(t, SendInputInput{Text: text, Keys: "enter"}); asked.Reason != "" {
			t.Errorf("%q: asked %+v, want no reason", text, asked.Request)
		}
	}
	// Enter alone hands over what an earlier input typed.
	desk.sends(t, SendInputInput{Text: "$a$b id"})
	if asked := desk.refuses(t, SendInputInput{Keys: "enter"}); asked.Reason != approval.InputHiddenCommand {
		t.Errorf("asked %+v, want the reason %q", asked.Request, approval.InputHiddenCommand)
	}
}

// A shell joins the lines, and the second one alone says nothing.
func TestALineThatGoesOnBehindABackslashIsJudgedWhole(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes)
	desk.readsLines.Store(true)
	desk.waiting(t).sends(t, SendInputInput{Text: `sud\`, Keys: "enter"})
	expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "o -n id", Keys: "enter"})), inputCommandText)
	desk.expectNoQuestion(t)
}

const yesWarned = yesRecorded + "\n" + warnedInputText

// Issue #21: the text of an input tells nothing about the script that it starts.
func TestEveryInputSaysThatItCanRunAsRootWhileSudoIsUnlocked(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).underSudo(t)
	typed := desk.typedAfter(func() {
		for _, input := range []SendInputInput{yes, {Text: "./deploy", Keys: "enter"}, {Keys: "down"}, {Keys: "ctrl+c ctrl+c"}} {
			if asked := desk.refuses(t, input); asked.Kind != approval.InputKind || asked.Reason != approval.InputSudoUnlocked {
				t.Errorf("%+v: asked %+v, want the reason %q", input, asked.Request, approval.InputSudoUnlocked)
			}
		}
		expectRefusal(t, receive(t, desk.send(t.Context(), SendInputInput{Text: "sudo id"})), inputCommandText)
	})
	if typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.refuses(t, yes)
	desk.expectInputEntry(t, yesRecorded, DeniedByUser, audit.OutcomeNotRun)
	results := desk.send(t.Context(), yes)
	desk.answer(t, approval.Approved)
	receive(t, results)
	desk.expectInputEntry(t, yesWarned, ApprovedByUser, audit.OutcomeCompleted)
}

// The program still runs as the user approved it after the first input.
func TestTheSecondInputUnderSudoSaysItToo(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).underSudo(t)
	desk.sends(t, SendInputInput{Text: "l"})
	if asked := desk.refuses(t, SendInputInput{Text: "s"}); asked.Reason != approval.InputSudoUnlocked {
		t.Errorf("asked %+v, want the reason %q", asked.Request, approval.InputSudoUnlocked)
	}
}

func TestAnInputSaysThatItCanRunAsRootAfterATicketThatStays(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes)
	desk.ssh.KeepSudo(true)
	desk.press(t, "sudo ls")
	desk.handBack(t)
	results := desk.start(t.Context(), "apt upgrade")
	desk.answer(t, approval.Approved)
	receive(t, results)
	if asked := desk.refuses(t, yes); asked.Reason != approval.InputSudoUnlocked {
		t.Errorf("asked %+v, want the reason %q", asked.Request, approval.InputSudoUnlocked)
	}
}

func TestCtrlCNeedsNoApprovalWhileSudoIsUnlocked(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).underSudo(t)
	receive(t, desk.send(t.Context(), SendInputInput{Keys: "ctrl+c"}))
	desk.expectNoQuestion(t)
	desk.expectInputEntry(t, `keys: "ctrl+c"`, AllowedByPolicy, audit.OutcomeCompleted)
}

func TestEnterOnAnEditedLineSaysThatItCanRunAsRoot(t *testing.T) {
	desk := newInputDesk(t, sessiontest.TerminalEchoes).waiting(t)
	for _, tc := range []struct {
		input SendInputInput
		want  approval.Reason
	}{{yes, ""}, {SendInputInput{Keys: "up"}, ""}, {SendInputInput{Text: "l", Keys: "tab enter"}, approval.InputLineEdited}} {
		if asked := desk.refuses(t, tc.input); asked.Reason != tc.want {
			t.Errorf("%+v: asked %+v, want the reason %q", tc.input, asked.Request, tc.want)
		}
	}
	desk.sends(t, SendInputInput{Text: "l", Keys: "ctrl+d"})
	if asked := desk.refuses(t, SendInputInput{Keys: "enter"}); asked.Reason != approval.InputLineEdited {
		t.Errorf("asked %+v, want the reason %q", asked.Request, approval.InputLineEdited)
	}
}
