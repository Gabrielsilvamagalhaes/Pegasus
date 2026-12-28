package session_test

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

var approvedYes = session.AgentInput{Text: "y", Keys: "enter"}

// newAskingDesk has commands that ask a question, print the answer and end.
func newAskingDesk(t *testing.T, aboutTerminal string) *commandDesk {
	t.Helper()
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, session.CommandLimits{Quiet: 100 * time.Millisecond}, func(_ string, print func(string)) int {
		print("Continue? [y/N] ")
		answer, _ := desk.server.Shell(0).Await("\r")
		print(strings.TrimSuffix(answer, "\r") + "\r\ngoing on\r\n")
		return 3
	})
	desk.server.AboutTerminal = aboutTerminal
	return desk.open(t)
}

func (d *commandDesk) asks(t *testing.T) {
	t.Helper()
	report, err := d.RunCommand(t.Context(), commandOwner, d.id, "install")
	if err != nil || report.State != session.CommandMaybeWaiting {
		t.Fatalf("RunCommand() = %+v, %v; want it waiting", report, err)
	}
}

func TestAnApprovedInputAnswersTheCommand(t *testing.T) {
	desk := newAskingDesk(t, sessiontest.TerminalEchoes)
	desk.asks(t)
	view, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, approvedYes)
	if err != nil || view.Command != "install" || !strings.HasSuffix(view.Screen, "\nContinue? [y/N] ") || view.HostID != savedHostID {
		t.Fatalf("LookAtInput() = %+v, %v; want the command and its question", view, err)
	}
	typed, err := desk.TypeInput(t.Context(), commandOwner, desk.id, approvedYes, view)
	if err != nil {
		t.Fatalf("TypeInput() error = %v", err)
	}
	report, err := typed.Await(t.Context())
	if err != nil || report.State != session.CommandCompleted || report.ExitCode != 3 || report.Output.Text != "Continue? [y/N] y\ngoing on" {
		t.Errorf("Await() = %+v, %v; want the end of the command", report, err)
	}
	if _, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, approvedYes); !errors.Is(err, session.ErrNothingRunning) {
		t.Errorf("LookAtInput() at the prompt: error = %v, want ErrNothingRunning", err)
	}
}

// Issue #21: at a prompt an input is a command that no policy has seen.
func TestNothingIsTypedWhereNoCommandOfTheClientRuns(t *testing.T) {
	desk := newAskingDesk(t, sessiontest.TerminalEchoes)
	interrupt := session.AgentInput{Keys: "ctrl+c"}
	desk.atFirstPrompt(t)
	before := desk.server.Shell(0).Typed()
	for _, input := range []session.AgentInput{approvedYes, interrupt} {
		if _, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, input); !errors.Is(err, session.ErrNothingRunning) {
			t.Errorf("LookAtInput(%+v) error = %v, want ErrNothingRunning", input, err)
		}
		if _, err := desk.TypeInput(t.Context(), commandOwner, desk.id, input, session.InputView{}); !errors.Is(err, session.ErrNothingRunning) {
			t.Errorf("TypeInput(%+v) error = %v, want ErrNothingRunning", input, err)
		}
		if _, err := desk.TypeInput(t.Context(), "another", desk.id, input, session.InputView{}); !errors.Is(err, session.ErrUnknownSession) {
			t.Errorf("TypeInput(%+v) of another client: error = %v, want ErrUnknownSession", input, err)
		}
	}
	if typed := desk.server.Shell(0).Typed(); typed != before {
		t.Errorf("typed %q", strings.TrimPrefix(typed, before))
	}
}

func (d *commandDesk) atFirstPrompt(t *testing.T) {
	t.Helper()
	if _, err := d.CheckCommand(t.Context(), commandOwner, d.id, "ls"); err != nil {
		t.Fatal(err)
	}
}

func TestTheSwitchOfTheHostIsReadBeforeTheKeys(t *testing.T) {
	desk := newAskingDesk(t, sessiontest.TerminalEchoes)
	desk.asks(t)
	view, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, approvedYes)
	if err != nil {
		t.Fatal(err)
	}
	before := desk.server.Shell(0).Typed()
	desk.switches.AgentOff.Store(true)
	for _, input := range []session.AgentInput{approvedYes, {Keys: "ctrl+c"}} {
		if _, err := desk.TypeInput(t.Context(), commandOwner, desk.id, input, view); !errors.Is(err, session.ErrUnknownSession) {
			t.Errorf("TypeInput(%+v) error = %v, want ErrUnknownSession", input, err)
		}
	}
	if desk.server.Shell(0).Typed() != before {
		t.Error("something was typed on a host that is off")
	}
}

// Issue #21: the question about the echo takes a while, and comes before the last look.
func TestAHostSwitchedOffWhileTheEchoIsAskedAboutGetsNoKeys(t *testing.T) {
	isTyping := atomic.Bool{}
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, session.CommandLimits{Quiet: 100 * time.Millisecond}, func(_ string, print func(string)) int {
		print("Continue? [y/N] ")
		_, _ = desk.server.Shell(0).Await("\r")
		return 0
	})
	desk.server.AboutTerminal = sessiontest.TerminalEchoes
	desk.server.Meanwhile = func(question string) {
		if isTyping.Load() && strings.Contains(question, "stty") {
			desk.switches.AgentOff.Store(true)
		}
	}
	desk.open(t)
	desk.asks(t)
	view, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, approvedYes)
	if err != nil {
		t.Fatal(err)
	}
	before := desk.server.Shell(0).Typed()
	isTyping.Store(true)
	if _, err := desk.TypeInput(t.Context(), commandOwner, desk.id, approvedYes, view); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("TypeInput() error = %v, want ErrUnknownSession", err)
	}
	if typed := desk.server.Shell(0).Typed(); typed != before {
		t.Errorf("typed %q", strings.TrimPrefix(typed, before))
	}
}

// The form of an answer to a question for a secret must not matter: it may be one.
func TestAQuestionForASecretComesBeforeTheFormOfTheInput(t *testing.T) {
	desk := newAskingDesk(t, sessiontest.TerminalHidesLines)
	desk.asks(t)
	for _, input := range []session.AgentInput{approvedYes, {Text: "s3cret\n"}, {}, {Keys: "s3cret"}, {Keys: "enter"}} {
		if _, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, input); !errors.Is(err, session.ErrSecretAsked) {
			t.Errorf("LookAtInput(%+v) error = %v, want ErrSecretAsked", input, err)
		}
	}
}

func TestTheWaitForAnInputEndsAsThatForACommand(t *testing.T) {
	interrupt := session.AgentInput{Keys: "ctrl+c"}
	desk := newAskingDesk(t, sessiontest.TerminalEchoes)
	desk.asks(t)
	typed, err := desk.TypeInput(t.Context(), commandOwner, desk.id, interrupt, session.InputView{})
	if err != nil {
		t.Fatal(err)
	}
	if report, err := typed.Await(t.Context()); err != nil || report.State != session.CommandMaybeWaiting {
		t.Errorf("Await() of a silent command = %+v, %v; want it waiting", report, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := typed.Await(ctx); err != nil && !errors.Is(err, context.Canceled) {
		t.Errorf("Await() of a cancelled call: error = %v", err)
	}
	desk.press(t, "k")
	if report, err := typed.Await(t.Context()); err != nil || report.State != session.CommandTakenOver {
		t.Errorf("Await() after a takeover = %+v, %v; want the user in control", report, err)
	}
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	if _, err := typed.Await(t.Context()); !errors.Is(err, session.ErrCommandOutcomeUnknown) {
		t.Errorf("Await() of a closed session: error = %v, want ErrCommandOutcomeUnknown", err)
	}
}

func TestAViewOfASessionThatIsGoneIsOutdated(t *testing.T) {
	desk := newAskingDesk(t, sessiontest.TerminalEchoes)
	desk.asks(t)
	view, err := desk.LookAtInput(t.Context(), commandOwner, desk.id, approvedYes)
	if err != nil {
		t.Fatal(err)
	}
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	if !desk.AwaitOutdated(t.Context(), commandOwner, view) {
		t.Error("AwaitOutdated() = false, want true")
	}
}
