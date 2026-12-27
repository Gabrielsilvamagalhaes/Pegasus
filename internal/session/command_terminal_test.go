package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// playedTerminal is a commandTerminal at its prompt whose shell the test plays,
// one marker at a time.
type playedTerminal struct {
	*commandTerminal
	shell   *sshtest.FakeShell
	reports chan CommandReport
	errs    chan error
}

func newPlayedTerminal(t *testing.T, limits CommandLimits) *playedTerminal {
	t.Helper()
	shell := sshtest.NewFakeShell()
	terminal := newCommandTerminal("s", shell, nil, limits)
	terminal.phase = phaseIdle
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-terminal.work:
				terminal.typeOutbox()
			case <-stop:
				return
			}
		}
	}()
	t.Cleanup(func() { close(stop); <-stopped })
	return &playedTerminal{terminal, shell, make(chan CommandReport, 1), make(chan error, 1)}
}

func (p *playedTerminal) start(ctx context.Context, command string) {
	go func() {
		report, err := p.runCommand(ctx, "one", command)
		p.reports <- report
		p.errs <- err
	}()
}

func (p *playedTerminal) awaitTyped(t *testing.T, end string) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); !strings.HasSuffix(p.shell.Typed(), end); time.Sleep(time.Millisecond) {
		if time.Now().After(limit) {
			t.Fatalf("typed %q, want it to end in %q", p.shell.Typed(), end)
		}
	}
}

func (p *playedTerminal) runID() string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.run.id
}

func (p *playedTerminal) outcome(t *testing.T) (CommandReport, error) {
	t.Helper()
	select {
	case report := <-p.reports:
		return report, <-p.errs
	case <-time.After(5 * time.Second):
		t.Fatal("the call did not return within 5s")
		panic("unreachable")
	}
}

// running gets a command to where its output starts.
func (p *playedTerminal) running(t *testing.T) string {
	t.Helper()
	p.start(t.Context(), "ls")
	p.awaitTyped(t, triggerKeys)
	p.prints("R", p.key)
	p.awaitTyped(t, "ls\n.\n")
	p.prints("C", p.runID())
	return p.runID()
}

func TestACommandCancelledBeforeTheShellAsksIsNeverTyped(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	ctx, cancel := context.WithCancel(t.Context())
	terminal.start(ctx, "rm x")
	terminal.awaitTyped(t, triggerKeys)
	cancel()
	isWithdrawn := func() bool {
		terminal.mutex.Lock()
		defer terminal.mutex.Unlock()
		return terminal.run.withdrawn
	}
	for limit := time.Now().Add(time.Second); !isWithdrawn() && time.Now().Before(limit); {
		time.Sleep(time.Millisecond)
	}
	terminal.prints("R", terminal.key)
	terminal.awaitTyped(t, triggerKeys+abortPayload)
	terminal.prints("A", terminal.key)
	if _, err := terminal.outcome(t); !errors.Is(err, context.Canceled) {
		t.Errorf("runCommand() error = %v, want context.Canceled", err)
	}
}

func TestACommandTheShellAsksForTooLateIsNeverTyped(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{Start: 20 * time.Millisecond})
	terminal.start(t.Context(), "rm x")
	if _, err := terminal.outcome(t); !errors.Is(err, ErrCommandNotStarted) {
		t.Errorf("runCommand() error = %v, want ErrCommandNotStarted", err)
	}
	terminal.prints("R", terminal.key)
	terminal.awaitTyped(t, triggerKeys+abortPayload)
	if terminal.prints("A", terminal.key); terminal.phase != phaseIdle {
		t.Errorf("phase = %d, want the shell to be free again", terminal.phase)
	}
}

// Issue #20: the call gave up before serve got to type what it was to.
func TestNothingOfACallThatGaveUpIsTypedLater(t *testing.T) {
	for name, tc := range map[string]struct {
		until func(*commandTerminal)
		typed string
	}{
		"the trigger": {func(*commandTerminal) {}, ""},
		"the command": {func(terminal *commandTerminal) {
			terminal.typeOutbox()
			terminal.prints("R", terminal.key)
		}, triggerKeys + abortPayload},
	} {
		t.Run(name, func(t *testing.T) {
			terminal, shell := agentTerminal(phaseIdle)
			run := beginCommand(t, terminal)
			tc.until(terminal)
			if err := terminal.startOf(run); !errors.Is(err, ErrCommandNotStarted) {
				t.Errorf("startOf() error = %v, want ErrCommandNotStarted", err)
			}
			press(t, terminal, "user\r")
			terminal.typeOutbox()
			if want := tc.typed + "user\r"; shell.Typed() != want {
				t.Errorf("typed %q, want %q", shell.Typed(), want)
			}
		})
	}
}

func TestKeysOfTheUserWaitWhileTheShellReadsACommand(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.start(t.Context(), "ls")
	terminal.awaitTyped(t, triggerKeys)
	if err := terminal.typeAsUser([]byte("mine")); err != nil {
		t.Fatal(err)
	}
	terminal.prints("R", terminal.key)
	terminal.awaitTyped(t, "ls\n.\n")
	if strings.Contains(terminal.shell.Typed(), "mine") {
		t.Error("the keys went to the shell while it was reading the command")
	}
	terminal.prints("C", terminal.runID())
	terminal.awaitTyped(t, "ls\n.\nmine")
	terminal.prints("D;0", terminal.runID())
	if _, err := terminal.outcome(t); err != nil {
		t.Errorf("runCommand() error = %v", err)
	}
}

func TestMarkersOfACommandAtTheWrongTimeAreOutput(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.start(t.Context(), "ls")
	terminal.awaitTyped(t, triggerKeys)
	id := terminal.runID()
	isOutput := func(marker string) {
		t.Helper()
		terminal.mutex.Lock()
		_, isOurs := terminal.obey(markerOf(t, marker, id))
		terminal.mutex.Unlock()
		if isOurs {
			t.Errorf("marker %q was obeyed", marker)
		}
	}
	isOutput("C") // before the command was given
	isOutput("D;0")
	terminal.prints("R", terminal.key)
	terminal.awaitTyped(t, "ls\n.\n")
	isOutput("D;0") // before its output started
	terminal.prints("C", id)
	terminal.receive([]byte("real"))
	isOutput("C")
	isOutput("D")
	isOutput("D;x")
	terminal.prints("D;4", id)
	isOutput("D;0")
	report, err := terminal.outcome(t)
	if err != nil || report.ExitCode != 4 || report.Output.Text != "real" {
		t.Errorf("runCommand() = %+v, %v; want exit code 4 and the output", report, err)
	}
}

func TestOutputThatIsNoEchoIsNotHiddenForever(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{Start: 100 * time.Millisecond})
	terminal.start(t.Context(), "ls")
	terminal.awaitTyped(t, triggerKeys)
	line := strings.Repeat("x", 1023) + "\n"
	shown := 0
	for range maxHidden/len(line) + 1 {
		shown += len(terminal.receive([]byte(line)))
	}
	if shown <= maxHidden || terminal.hiding {
		t.Errorf("%d bytes shown, want all of them after %d", shown, maxHidden)
	}
	terminal.prints("A", terminal.key)
	_, _ = terminal.outcome(t)
}

func TestTheEndOfTheSessionEndsEveryWait(t *testing.T) {
	running := newPlayedTerminal(t, CommandLimits{})
	running.running(t)
	sending := newPlayedTerminal(t, CommandLimits{})
	sending.start(t.Context(), "ls")
	sending.awaitTyped(t, triggerKeys)
	for terminal, want := range map[*playedTerminal]error{running: ErrCommandOutcomeUnknown, sending: ErrCommandNotStarted} {
		start := time.Now()
		terminal.close()
		if _, err := terminal.outcome(t); !errors.Is(err, want) || time.Since(start) > time.Second {
			t.Errorf("runCommand() error = %v after %s, want %v at once", err, time.Since(start), want)
		}
	}
	opening := newCommandTerminal("s", sshtest.NewFakeShell(), nil, CommandLimits{})
	opening.close()
	if err := opening.awaitPrompt(t.Context()); !errors.Is(err, ErrUnknownSession) {
		t.Errorf("awaitPrompt() error = %v, want ErrUnknownSession", err)
	}
}

// The command ends while the report is made, at another step of it each time.
func TestACompletedReportHasTheWholeOutput(t *testing.T) {
	terminal := newPlayedTerminal(t, CommandLimits{})
	for range 3000 {
		run := newCommandRun("id", "one", "ls")
		go func() {
			terminal.mutex.Lock()
			defer terminal.mutex.Unlock()
			run.raw = append(run.raw, "last line"...)
			run.end(0, true)
		}()
		report := terminal.report(run, 0)
		if report.State == CommandCompleted && report.Output.Text != "last line" {
			t.Fatalf("report = %+v, want a completed one with all of the output", report)
		}
	}
}

func markerOf(t *testing.T, marker, id string) osc133.Marker {
	t.Helper()
	pieces := (&osc133.Parser{}).Parse([]byte("\x1b]133;" + marker + ";aid=" + id + "\x07"))
	if len(pieces) != 1 || pieces[0].Marker == nil {
		t.Fatalf("%q is no marker", marker)
	}
	return *pieces[0].Marker
}
