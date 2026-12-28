package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

// sharedInputDesk is a tab that the user shares, whose commands ask once.
type sharedInputDesk struct {
	*sharingDesk
	inputs *inputDesk
}

func newSharedInputDesk(t *testing.T, prepare ...func(*commandDesk)) *sharedInputDesk {
	t.Helper()
	desk := &sharedInputDesk{inputs: &inputDesk{}}
	echoes := func(inner *commandDesk) {
		inner.ssh.AboutTerminal, desk.inputs.commandDesk = sessiontest.TerminalEchoes, inner
	}
	run := func(_ string, print func(string)) int { return desk.inputs.ask(print) }
	desk.sharingDesk = newSharingDesk(t, run, append([]func(*commandDesk){echoes}, prepare...)...).shared(t)
	desk.inputs.journal, desk.inputs.panic = desk.journal, desk.panic
	return desk
}

// waiting hands the tab over, and has a command of the agent ask in it.
func (d *sharedInputDesk) waiting(t *testing.T) *sharedInputDesk {
	t.Helper()
	d.handBack(t)
	d.inputs.waiting(t)
	return d
}

var ctrlCInput = SendInputInput{Keys: "ctrl+c"}

func (d *sharedInputDesk) sends(t *testing.T, input SendInputInput) RunCommandOutput {
	t.Helper()
	return answered[RunCommandOutput](t, receive(t, d.inputs.send(t.Context(), input)))
}

func TestAnInputInASharedTabIsAskedAboutAndRecordedAsShared(t *testing.T) {
	for name, input := range map[string]SendInputInput{"y\r": yes, "\x03": ctrlCInput} {
		desk := newSharedInputDesk(t).waiting(t)
		typed := desk.inputs.typedAfter(func() {
			results := desk.inputs.send(t.Context(), input)
			if input != ctrlCInput {
				if asked := desk.answer(t, approval.Approved); asked.Kind != approval.InputKind || asked.SessionID != desk.id {
					t.Errorf("asked %+v, want the input in the tab", asked)
				}
			}
			if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusCompleted {
				t.Errorf("send_input = %+v, want the command to end", output)
			}
		})
		if desk.inputs.expectNoQuestion(t); typed != name {
			t.Errorf("typed %q, want %q", typed, name)
		}
		entries := recorded(t, desk.journal)
		if last := entries[len(entries)-1]; !last.IsInput || last.Outcome != audit.OutcomeCompleted {
			t.Errorf("entry = %+v, want an input that was typed", last)
		}
		desk.expectAttempts(t, 2, desk.id, true)
	}
}

// Issues #21 and #22: Ctrl+C asks nobody, so only who has the tab keeps it out.
func TestNoInputReachesATabThatIsNotInTheHandsOfItsAgent(t *testing.T) {
	inControl := func(t *testing.T, desk *sharedInputDesk, input SendInputInput) {
		if output := desk.sends(t, input); output.Status != StatusUserInControl || output.Notice != inputControlNotice {
			t.Errorf("send_input = %+v, want the user in control", output)
		}
	}
	notTheirs := func(t *testing.T, desk *sharedInputDesk, input SendInputInput) {
		expectRefusal(t, receive(t, desk.inputs.send(t.Context(), input)), unknownSessionText)
	}
	for name, tc := range map[string]struct {
		prepare func(*testing.T, *sharedInputDesk)
		expect  func(*testing.T, *sharedInputDesk, SendInputInput)
		isKnown bool
	}{
		"before the hand-over": {func(*testing.T, *sharedInputDesk) {}, inControl, true},
		"handed over, with nothing running": {func(t *testing.T, desk *sharedInputDesk) { desk.handBack(t) },
			func(t *testing.T, desk *sharedInputDesk, input SendInputInput) {
				expectRefusal(t, receive(t, desk.inputs.send(t.Context(), input)), nothingRunningText)
			}, true},
		"taken over":             {func(t *testing.T, desk *sharedInputDesk) { desk.waiting(t).press(t, "n") }, inControl, true},
		"not shared anymore":     {func(t *testing.T, desk *sharedInputDesk) { desk.waiting(t).stopSharing(t) }, notTheirs, false},
		"taken over and stopped": {func(t *testing.T, desk *sharedInputDesk) { desk.waiting(t).press(t, "n"); desk.stopSharing(t) }, notTheirs, false},
		"stopped, shared again":  {func(t *testing.T, desk *sharedInputDesk) { desk.waiting(t).stopSharing(t); desk.shared(t) }, inControl, true},
		"of another client":      {func(t *testing.T, desk *sharedInputDesk) { desk.waiting(t).agent = desk.connect(t) }, notTheirs, false},
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSharedInputDesk(t)
			tc.prepare(t, desk)
			typed := desk.inputs.typedAfter(func() {
				for _, input := range []SendInputInput{ctrlCInput, yes} {
					tc.expect(t, desk, input)
				}
			})
			if desk.inputs.expectNoQuestion(t); typed != "" {
				t.Errorf("typed %q", typed)
			}
			entries := recorded(t, desk.journal)
			for _, entry := range entries[len(entries)-2:] {
				isNamed := entry.SessionID == desk.id
				if !entry.IsInput || entry.Outcome != audit.OutcomeNotRun || entry.Shared != tc.isKnown || isNamed != tc.isKnown {
					t.Errorf("entry = %+v, want an input that was not typed, shared: %t", entry, tc.isKnown)
				}
			}
		})
	}
}

func TestStoppingToShareWithdrawsTheRequestOfItsInput(t *testing.T) {
	desk := newSharedInputDesk(t).waiting(t)
	typed := desk.inputs.typedAfter(func() {
		results := desk.inputs.send(t.Context(), yes)
		asked := receive(t, desk.asked)
		desk.stopSharing(t)
		expectRefusal(t, receive(t, results), unknownSessionText)
		if settled := receive(t, desk.settled); settled != asked.ID || len(desk.approvals.Pending()) != 0 {
			t.Errorf("settled %q with %d pending, want the request withdrawn", settled, len(desk.approvals.Pending()))
		}
		if err := desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err == nil {
			t.Error("the request took an answer after the tab was gone")
		}
	})
	if desk.inputs.expectNoQuestion(t); typed != "" {
		t.Errorf("typed %q", typed)
	}
	desk.inputs.expectInputEntry(t, yesRecorded, Undecided, audit.OutcomeNotRun)
	desk.expectAttempts(t, 2, desk.id, true)
}

// Sharing starts a new recording of the terminal, which has to follow the styles as the
// first one did: Enter in a menu is for the entry that is marked.
func TestAnotherMarkedEntryInASharedTabAsksAgain(t *testing.T) {
	desk := newSharedInputDesk(t, func(inner *commandDesk) { inner.ssh.AboutTerminal = sessiontest.TerminalRunsMenu }).waiting(t)
	desk.ssh.Shell(0).Print("\r\n\x1b[7m[No]\x1b[0m [Yes]")
	desk.awaitShown(t, "[Yes]")
	typed := desk.inputs.typedAfter(func() {
		results := desk.inputs.send(t.Context(), SendInputInput{Keys: "enter"})
		first := receive(t, desk.asked)
		desk.ssh.Shell(0).Print("\r[No] \x1b[7m[Yes]\x1b[0m")
		if settled := receive(t, desk.settled); settled != first.ID {
			t.Errorf("settled %q, want the question about the first entry", settled)
		}
		desk.answer(t, approval.Denied)
		receive(t, results)
	})
	if typed != "" {
		t.Errorf("typed %q", typed)
	}
}

// Issue #22: nothing of the agent goes without a question while sudo may be unlocked.
// Ctrl+C runs nothing.
func TestAnInputIsAskedAboutWhileSudoMayBeUnlocked(t *testing.T) {
	desk := newSharedInputDesk(t)
	desk.ssh.KeepSudo(true)
	desk.handBack(t)
	results := desk.start(t.Context(), "sh script")
	if asked := desk.answer(t, approval.Approved); asked.Reason != approval.SudoTicketLeft {
		t.Fatalf("asked %+v, want the reason %q", asked, approval.SudoTicketLeft)
	}
	receive(t, results)
	typed := desk.inputs.typedAfter(func() {
		results := desk.inputs.send(t.Context(), yes)
		asked := receive(t, desk.asked)
		if asked.Kind != approval.InputKind {
			t.Errorf("asked %+v, want the input", asked)
		}
		_ = desk.approvals.Answer(asked.ID, approval.Decision{Verdict: approval.Denied, Message: "not now"})
		if output := answered[RunCommandOutput](t, receive(t, results)); output.Status != StatusDenied {
			t.Errorf("send_input = %+v, want it denied", output)
		}
		if output := desk.sends(t, ctrlCInput); output.Status != StatusCompleted {
			t.Errorf("send_input = %+v, want Ctrl+C to end the command", output)
		}
	})
	if desk.inputs.expectNoQuestion(t); typed != "\x03" {
		t.Errorf("typed %q, want Ctrl+C alone", typed)
	}
}

// heldQuestion keeps the answers to one question beside the shell back.
type heldQuestion struct{ asked, release chan struct{} }

func holdQuestion(desk *commandDesk, mark string) heldQuestion {
	held := heldQuestion{asked: make(chan struct{}, 99), release: make(chan struct{})}
	desk.ssh.Meanwhile = func(question string) {
		if strings.Contains(question, mark) {
			held.asked <- struct{}{}
			<-held.release
		}
	}
	return held
}

// Issues #21 and #22: the hand-over has sudo forget on a channel of its own.
func TestAnInputRightAfterTheHandOverWaitsForNothingAndTypesNothing(t *testing.T) {
	held := heldQuestion{}
	desk := newSharedInputDesk(t, func(inner *commandDesk) { held = holdQuestion(inner, "sudo -K") })
	desk.handBack(t)
	receive(t, held.asked)
	typed := desk.inputs.typedAfter(func() {
		for _, input := range []SendInputInput{ctrlCInput, yes} {
			expectRefusal(t, receive(t, desk.inputs.send(t.Context(), input)), nothingRunningText)
		}
		results := desk.start(t.Context(), "apt upgrade")
		select {
		case <-results:
			t.Error("run_command returned before sudo forgot the user")
		case <-time.After(50 * time.Millisecond):
		}
	})
	if desk.inputs.expectNoQuestion(t); typed != "" {
		t.Errorf("typed %q before sudo forgot the user", typed)
	}
	close(held.release)
	desk.awaitShown(t, inputQuestion)
	if output := desk.sends(t, ctrlCInput); output.Status != StatusCompleted {
		t.Errorf("send_input = %+v, want Ctrl+C to end the command", output)
	}
}

// The user takes the tab while Pegasus looks into the prompt of sudo, and hands it over
// again before that is done.
func TestAHandOverWhilePegasusAnswersSudoTypesNoPassword(t *testing.T) {
	held := heldQuestion{}
	desk := newSharedInputDesk(t, func(inner *commandDesk) {
		held = holdQuestion(inner, "pegasus-processes:")
		inner.ssh.AboutTerminal = sessiontest.SudoReadsTerminal
		inner.sessions.WithSudoPasswords(FakeSudoVault{Password: "s3cret"})
	})
	desk.handBack(t)
	desk.inputs.asksSudo.Store(true)
	results := desk.start(t.Context(), "sudo id")
	desk.answer(t, approval.Approved)
	receive(t, held.asked)
	if output := desk.sends(t, ctrlCInput); output.Status != StatusAnsweringSudo {
		t.Errorf("send_input = %+v, want it to wait for sudo", output)
	}
	desk.inputs.asksSudo.Store(false)
	desk.press(t, "\x03")
	receive(t, results)
	desk.handBack(t)
	desk.inputs.waiting(t)
	typed := desk.inputs.typedAfter(func() {
		close(held.release)
		if output := desk.sends(t, ctrlCInput); output.Status != StatusCompleted {
			t.Errorf("send_input = %+v, want Ctrl+C to end the next command", output)
		}
	})
	if typed != "\x03" || strings.Contains(desk.ssh.Shell(0).Typed(), "s3cret") {
		t.Errorf("typed %q and %q in all, want no password", typed, desk.ssh.Shell(0).Typed())
	}
}

// Issue #21: the saved password is for one plain sudo, whoever opened the tab.
func TestTheSavedPasswordInASharedTabIsForOnePlainSudo(t *testing.T) {
	for command, want := range map[string]approval.Reason{"sudo id": "", "sudo id; read x": approval.SudoNotAlone} {
		desk := newSharedInputDesk(t, func(inner *commandDesk) {
			inner.ssh.RunsSudo("s3cret")
			inner.sessions.WithSudoPasswords(FakeSudoVault{Password: "s3cret"})
		})
		desk.handBack(t)
		results := desk.start(t.Context(), command)
		if asked := desk.answer(t, approval.Approved); asked.Kind != approval.SudoKind || asked.Reason != want {
			t.Errorf("%q: asked %+v, want the reason %q", command, asked, want)
		}
		output := answered[RunCommandOutput](t, receive(t, results))
		isTyped := strings.Contains(desk.ssh.Shell(0).Typed(), "s3cret")
		if isPlain := want == ""; isTyped != isPlain || (output.Status == StatusCompleted) != isPlain {
			t.Errorf("%q: typed the password: %t, and run_command = %+v", command, isTyped, output)
		}
	}
}

// FakeLosingSessions loses the session in the middle of the look at it, which then only
// sees that the user has the terminal.
type FakeLosingSessions struct {
	InputSessions
	Lose func()
	Seen error
}

func (f FakeLosingSessions) LookAtInput(
	context.Context, session.OwnerID, session.ID, session.AgentInput,
) (session.InputView, error) {
	f.Lose()
	return session.InputView{}, f.Seen
}

// Issue #22: there is nothing to wait for once the user stopped sharing.
func TestAnInputIsToldThatSharingEndedWhileItWasLookedAt(t *testing.T) {
	for _, seen := range []error{session.ErrUserInControl, session.ErrHandedBack} {
		desk := newSharedInputDesk(t).waiting(t)
		client := ClientID(desk.client(t))
		losing := FakeLosingSessions{InputSessions: desk.sessions, Lose: func() { desk.stopSharing(t) }, Seen: seen}
		asked := ToolCall{Tool: SendInputName, Client: client, Input: SendInputInput{SessionID: desk.id, Text: "y"}, record: &callRecord{}}
		output, err := NewInputGate(losing, desk.registry, desk.approvals).Pass(t.Context(), asked, nil)
		if visible := (*AgentError)(nil); !errors.As(err, &visible) || visible.Message != unknownSessionText {
			t.Errorf("%v: Pass() = %+v, %v; want %q", seen, output, err, unknownSessionText)
		}
	}
}
