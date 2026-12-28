package session

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var ctrlC = AgentInput{Keys: "ctrl+c"}

// types is a send_input that needs no screen, or one whose screen was approved.
func (d *sudoDesk) types(t *testing.T, input AgentInput, seen inputScreen) error {
	t.Helper()
	_, err := d.typeInput(t.Context(), "one", input, seen)
	return err
}

// goneSudo has sudo gone as soon as it was confirmed that it asks.
func goneSudo(d *sudoDesk) {
	d.server.meanwhile = func() {
		if d.server.asked > 1 {
			d.server.answer = shellInFront
		}
	}
}

func (d *sudoDesk) awaitDelivered(t *testing.T) {
	t.Helper()
	for limit := time.Now().Add(2 * deliveryPatience); d.isDelivering(); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("nobody knows who got the password after %s", 2*deliveryPatience)
		}
	}
}

// Issue #21: Ctrl+C ended sudo between the look at it and the password, which then went
// to the shell. Here it comes in the middle of that time.
func TestTheAgentTypesNothingBetweenThePromptAndThePassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	refusals := []error{}
	desk.runApproved(t)
	desk.output("$ ")
	seen, err := desk.seeInputScreen(t.Context(), "one")
	if err != nil {
		t.Fatal(err)
	}
	desk.server.meanwhile = func() {
		refusals = append(refusals, desk.types(t, ctrlC, inputScreen{}), desk.types(t, yes, seen))
	}
	desk.output("\r\n" + desk.sudoPrompt)
	desk.typesPassword(t)
	refusals = append(refusals, desk.types(t, ctrlC, inputScreen{}))
	for _, refusal := range refusals {
		if !errors.Is(refusal, ErrAnsweringSudo) {
			t.Errorf("error = %v, want ErrAnsweringSudo", refusal)
		}
	}
	if len(refusals) < 3 || strings.Contains(desk.shell.Typed(), "\x03") {
		t.Errorf("%d refusals and typed %q, want no key of the agent", len(refusals), desk.shell.Typed())
	}
}

// The prompt was on its way when the agent pressed Ctrl+C.
func TestAPromptAfterAKeyOfTheAgentGetsNoPassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	if err := desk.types(t, ctrlC, inputScreen{}); err != nil {
		t.Fatal(err)
	}
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoNotApproved)
	desk.expectNoPassword(t)
}

func TestTheLastLookBeforeThePasswordWantsTheApproval(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.server.meanwhile = func() {
		desk.mutex.Lock()
		defer desk.mutex.Unlock()
		desk.sudo.isApproved = false
	}
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.expectState(t, SudoPasswordWithheld)
	desk.expectNoPassword(t)
}

func TestAKeyOfTheAgentAndThePasswordAtTheSameTime(t *testing.T) {
	for range 200 {
		desk, both, refusal := newSudoDesk(t, asIs), sync.WaitGroup{}, error(nil)
		desk.runApproved(t)
		both.Go(func() { refusal = desk.types(t, ctrlC, inputScreen{}) })
		both.Go(func() { desk.output(desk.sudoPrompt) })
		both.Wait()
		if refusal != nil {
			desk.typesPassword(t)
			continue
		}
		time.Sleep(time.Millisecond)
		if strings.Contains(desk.shell.Typed(), savedSudoPassword) {
			t.Fatalf("typed %q, want either the key or the password", desk.shell.Typed())
		}
	}
}

// Issue #21: in such a line something else than sudo can read the password.
func TestThePasswordIsForALineWithNothingButSudo(t *testing.T) {
	for _, line := range []string{"sudo -k; sudo id", "sudo id; read -r x", "sudo apt update && sudo apt upgrade", "sudo -s"} {
		desk := newSudoDesk(t, asIs)
		desk.start(WithApprovedSudo(t.Context(), line), line)
		desk.awaitTyped(t, triggerKeys)
		desk.prints("R", desk.key)
		desk.awaitTyped(t, "\n.\n")
		desk.prints("C", desk.runID())
		desk.output(desk.sudoPrompt)
		if told := desk.expectState(t, SudoNotAlone); !told.Notify {
			t.Errorf("%q: the user is not notified", line)
		}
		if desk.expectNoPassword(t); desk.reads.Load() != 0 {
			t.Errorf("%q: the keyring was read", line)
		}
		_ = desk.typeAsUser([]byte("mine\r"))
		if desk.output("\r\nroot\r\n"); desk.ends(t).State != CommandCompleted {
			t.Errorf("%q: the password of the user took the terminal", line)
		}
	}
}

func (d *sudoDesk) endsBeforeThePassword(t *testing.T) {
	t.Helper()
	d.runApproved(t)
	d.output(d.sudoPrompt)
	d.typesPassword(t)
	d.output("\r\n")
	d.prints("D;1", d.runID())
	d.prints("A;1", d.key)
}

// expectNothingOfThePassword wants the terminal with the user and the command without
// anything to read, also after they hand the terminal back.
func (d *sudoDesk) expectNothingOfThePassword(t *testing.T) {
	t.Helper()
	report, err := d.outcome(t)
	if err != nil || report.State != CommandWithheld || report.Output != (OutputPage{}) {
		t.Errorf("runCommand() = %+v, %v; want nothing but the state", report, err)
	}
	if !d.control.isUser() {
		t.Error("the agent still has the terminal")
	}
	d.output("more of " + reversedSudoPassword() + "\r\n")
	d.prints("A;1", d.key)
	if err := d.handBack(); err != nil {
		t.Fatal(err)
	}
	last, err := d.lastReport(t.Context(), "one", 0)
	if err != nil || last != (CommandReport{State: CommandWithheld}) {
		t.Errorf("lastReport() = %+v, %v; want nothing but the state", last, err)
	}
	d.output("later\r\n")
	screen := d.readScreen("one", 0).Lines.Text
	if strings.Contains(screen, savedSudoPassword) || strings.Contains(screen, reversedSudoPassword()) || !strings.HasSuffix(screen, "] password: \nlater") {
		t.Errorf("screen = %q, want only what came before and after", screen)
	}
}

// reversedSudoPassword is a form of it that no mask finds.
func reversedSudoPassword() string {
	runes := []rune(savedSudoPassword)
	slices.Reverse(runes)
	return string(runes)
}

// Issue #21: the shell ran the password as a command, and a handler that the agent had
// set for unknown commands printed it in another form.
func TestAPasswordThatSudoNeverReadIsKeptFromTheAgent(t *testing.T) {
	desk := newSudoDesk(t, goneSudo)
	desk.endsBeforeThePassword(t)
	desk.output("$ " + savedSudoPassword + "\r\n")
	if screen := desk.readScreen("one", 0); screen.State != CommandStillRunning || !strings.HasSuffix(screen.Lines.Text, "] password: ") {
		t.Errorf("screen = %+v, want nothing after the prompt", screen)
	}
	desk.prints("S", desk.key)
	desk.output("unknown: " + reversedSudoPassword() + "\r\n")
	if told := desk.expectState(t, SudoPasswordMisdirected); !told.Notify {
		t.Error("the user is not notified")
	}
	desk.expectNothingOfThePassword(t)
}

// A quote that is open keeps the shell from running the line, and from telling.
func TestAPasswordThatWaitsAtThePromptOfTheShellIsNoticed(t *testing.T) {
	desk := newSudoDesk(t, goneSudo)
	desk.endsBeforeThePassword(t)
	desk.output("$ " + savedSudoPassword[:5] + "\x1b[1m" + savedSudoPassword[5:] + "\r\n> ")
	desk.expectState(t, SudoPasswordMisdirected)
	desk.expectNothingOfThePassword(t)
}

// The shell took longer than anybody waits for it.
func TestAPasswordThatTheShellTakesLateStillEndsTheTurnOfTheAgent(t *testing.T) {
	desk := newSudoDesk(t, goneSudo)
	desk.endsBeforeThePassword(t)
	desk.awaitDelivered(t)
	if report, err := desk.outcome(t); err != nil || report.State != CommandCompleted {
		t.Fatalf("runCommand() = %+v, %v; want it completed", report, err)
	}
	desk.prints("S", desk.key)
	desk.output("unknown: " + reversedSudoPassword() + "\r\n")
	desk.expectState(t, SudoPasswordMisdirected)
	if report, _ := desk.lastReport(t.Context(), "one", 0); !desk.control.isUser() || report.State != CommandWithheld {
		t.Errorf("lastReport() = %+v, want it withheld and the user in control", report)
	}
}

// Most commands are over before anybody can look.
func TestTheResultOfAShortCommandWaitsUntilSudoIsKnownToHaveReadThePassword(t *testing.T) {
	desk := newSudoDesk(t, goneSudo)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.output("\r\nroot\r\n")
	desk.prints("D;3", desk.runID())
	if report, err := desk.lastReport(t.Context(), "one", 0); err != nil || report.State != CommandStillRunning || strings.Contains(report.Output.Text, "root") {
		t.Errorf("lastReport() = %+v, %v; want it to go on, up to the prompt", report, err)
	}
	desk.prints("A;1", desk.key)
	if _, err := desk.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrTerminalBusy) {
		t.Errorf("begin() error = %v, want ErrTerminalBusy", err)
	}
	report, err := desk.outcome(t)
	if err != nil || report.ExitCode != 3 || report.State != CommandCompleted || report.Output.Text != desk.sudoPrompt+"\nroot" {
		t.Errorf("runCommand() = %+v, %v; want all of it", report, err)
	}
	if err := desk.awaitPrompt(t.Context()); err != nil {
		t.Errorf("awaitPrompt() error = %v", err)
	}
	// This line is of the user.
	_ = desk.typeAsUser([]byte("ls\r"))
	desk.prints("S", desk.key)
	if report, _ := desk.lastReport(t.Context(), "one", 0); report.State != CommandCompleted || len(desk.prompts) != 0 {
		t.Errorf("lastReport() = %+v, want a line of the user to change nothing", report)
	}
}

// The line of the prompt is over, and sudo may be so too.
func TestTheAgentTypesNothingUntilItIsKnownWhoReadThePassword(t *testing.T) {
	desk := newSudoDesk(t, goneSudo)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.output("\r\n")
	if err := desk.types(t, ctrlC, inputScreen{}); !errors.Is(err, ErrAnsweringSudo) || !desk.isDelivering() {
		t.Errorf("error = %v, want ErrAnsweringSudo", err)
	}
	desk.server.mutex.Lock()
	desk.server.answer, desk.server.meanwhile = oneSudo, func() {}
	desk.server.mutex.Unlock()
	desk.awaitDelivered(t)
	if err := desk.types(t, ctrlC, inputScreen{}); err != nil {
		t.Errorf("error = %v once sudo has it, want Ctrl+C typed", err)
	}
}

func TestACallThatEndsDoesNotWaitForTheDelivery(t *testing.T) {
	ctx, cancel := context.WithCancel(WithApprovedSudo(t.Context(), sudoLine))
	desk := newSudoDesk(t, goneSudo)
	desk.run(ctx, t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.prints("D;0", desk.runID())
	cancel()
	if _, err := desk.outcome(t); !errors.Is(err, context.Canceled) {
		t.Errorf("runCommand() error = %v, want context.Canceled", err)
	}
}

// Without an answer nothing shows that the password is there yet.
func TestAServerThatStopsAnsweringKeepsTheResultBackForAWhile(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newSudoDesk(t, func(d *sudoDesk) {
			d.server.meanwhile = func() {
				if d.server.asked > 1 {
					d.server.err = errors.New("no channel")
				}
			}
		})
		started := time.Now()
		desk.endsBeforeThePassword(t)
		desk.awaitDelivered(t)
		if took := time.Since(started); took < deliveryPatience || took > deliveryPatience+time.Second {
			t.Errorf("it took %s, want %s", took, deliveryPatience)
		}
	})
}

func TestWhoIsStillOnTheTerminal(t *testing.T) {
	became := strings.ReplaceAll(oneSudo, "sudo sudo true", "true true")
	for name, tc := range map[string]struct {
		answer string
		want   bool
	}{
		"the same sudo": {oneSudo, true}, "another": {anotherSudo, false}, "the shell": {shellInFront, false}, "nothing": {"", false},
		"it became the command": {became, true}, "only at first": {strings.Replace(oneSudo, "\n100 ", "\n200 ", 1), false},
		"only one look": {oneSudo[:len(oneSudo)/2], false},
	} {
		if got := isInEveryLook(tc.answer, "100"); got != tc.want {
			t.Errorf("%s: isInEveryLook() = %t, want %t in %q", name, got, tc.want, tc.answer)
		}
	}
}

// The shell is free and sudo has no ticket, and still nobody knows who got the password.
func TestNoCommandBeginsWhileADeliveryIsOpen(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.ticket, terminal.delivery.isOpen = ticketGone, true
	if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrTerminalBusy) {
		t.Errorf("begin() error = %v, want ErrTerminalBusy", err)
	}
	terminal.delivery.isOpen = false
	if _, err := terminal.begin(t.Context(), "one", "ls"); err != nil {
		t.Errorf("begin() error = %v once it is known, want it to begin", err)
	}
}
