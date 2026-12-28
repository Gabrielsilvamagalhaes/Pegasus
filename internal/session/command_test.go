package session_test

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeHostSwitches holds the two switches of every host.
type FakeHostSwitches struct {
	AgentOff       atomic.Bool
	IntegrationOff atomic.Bool
	Err            error
}

func (f *FakeHostSwitches) AgentAllowed(context.Context, host.ID) (bool, error) {
	return !f.AgentOff.Load(), nil
}

func (f *FakeHostSwitches) ShellIntegration(context.Context, host.ID) (bool, error) {
	return !f.IntegrationOff.Load(), f.Err
}

// commandDesk is a server whose shell runs commands with run.
type commandDesk struct {
	*session.AgentSessions
	switches *FakeHostSwitches
	server   *sessiontest.FakeIntegratedServer
	observer *sessiontest.FakeObserver
	registry *session.Registry
	hosts    *session.HostSessions
	id       session.ID
}

const commandOwner session.OwnerID = "one"

func shortLimits() session.CommandLimits {
	return session.CommandLimits{Ready: 5 * time.Second, Start: 5 * time.Second, Run: 5 * time.Second}
}

func newCommandDesk(t *testing.T, limits session.CommandLimits, run sessiontest.FakeCommand) *commandDesk {
	t.Helper()
	desk := &commandDesk{
		switches: &FakeHostSwitches{}, observer: sessiontest.NewFakeObserver(),
		server: &sessiontest.FakeIntegratedServer{Run: run},
	}
	desk.registry = session.NewRegistry(desk.server, desk.observer)
	desk.registry.Sessions().WithCommandLimits(limits)
	t.Cleanup(desk.registry.Sessions().CloseAll)
	sources := session.NewHostPasswords(&FakeHostSecrets{Password: "saved"}, &FakeCredentialPrompter{})
	hosts := session.NewHostSessions(FakeSavedHosts{}, desk.registry, sources).WithShellIntegration(desk.switches)
	desk.AgentSessions, desk.hosts = session.NewAgentSessions(desk.switches, hosts, desk.registry), hosts
	desk.Connect(commandOwner)
	return desk
}

func (d *commandDesk) open(t *testing.T) *commandDesk {
	t.Helper()
	id, err := d.Open(t.Context(), commandOwner, savedHostID)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	d.id = id
	return d
}

func (d *commandDesk) runs(t *testing.T, command, output string, exitCode int) {
	t.Helper()
	report, err := d.RunCommand(t.Context(), commandOwner, d.id, command)
	if err != nil || report.State != session.CommandCompleted || report.Output.Text != output || report.ExitCode != exitCode {
		t.Errorf("RunCommand(%q) = %+v, %v; want %q and exit code %d", command, report, err, output, exitCode)
	}
}

func (d *commandDesk) refuses(t *testing.T, want error) {
	t.Helper()
	if _, err := d.RunCommand(t.Context(), commandOwner, d.id, "refused"); !errors.Is(err, want) {
		t.Errorf("RunCommand() error = %v, want %v", err, want)
	}
}

// handBack is the user who leaves the line they typed at the prompt with Ctrl+C.
func (d *commandDesk) handBack(t *testing.T) {
	t.Helper()
	d.press(t, "\x03")
	eventually(t, "a clean prompt", func() bool {
		err := d.HandBack(d.id)
		if err != nil && !errors.Is(err, session.ErrPromptNotClean) {
			t.Fatalf("HandBack() error = %v", err)
		}
		return err == nil
	})
}

// atPrompt runs a command and waits for the prompt after it.
func (d *commandDesk) atPrompt(t *testing.T) {
	t.Helper()
	d.runs(t, "ls", "got ls", 2)
	eventually(t, "the prompt", func() bool { return strings.HasSuffix(d.observer.Output(), "got ls\r\n\x1b[?2004h$ ") })
}

func eventually(t *testing.T, what string, isTrue func() bool) {
	t.Helper()
	for limit := time.Now().Add(5 * time.Second); time.Now().Before(limit); time.Sleep(time.Millisecond) {
		if isTrue() {
			return
		}
	}
	t.Fatalf("%s did not happen within 5s", what)
}

// echoing prints the command it got and exits with its length.
func echoing(command string, print func(string)) int {
	print("got " + strings.ReplaceAll(command, "\n", "\r\n") + "\r\n")
	return len(command)
}

func TestACommandReturnsItsOwnOutputAndExitCode(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	desk.runs(t, "ls", "got ls", 2)
	odd := "cat <<'E'\n\t$HOME `x` \"!!\" \\n é \x1b[2J\nE"
	desk.runs(t, odd, "got cat <<'E'\n\t$HOME `x` \"!!\" \\n é \nE", len(odd))
	screen := desk.observer.Output()
	for _, private := range []string{"echo of the", "__pegasus", "\x1b]133", desk.server.Shell(0).Key()} {
		if strings.Contains(screen, private) {
			t.Errorf("the user sees %q in %q", private, screen)
		}
	}
	if !strings.Contains(screen, "$ ls\r\n\x1b[?2004lgot ls\r\n\x1b[?2004h$ ") && !strings.Contains(screen, "$ \x1b[?2004lls\r\ngot ls\r\n\x1b[?2004h$ ") {
		t.Errorf("screen = %q, want the command at the prompt and its output", screen)
	}
}

func TestForgedMarkersAreOutput(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, shortLimits(), func(_ string, print func(string)) int {
		for _, forged := range []string{"D;0", "D;0;aid=guess", "D;0;aid=", "A;aid=guess", "C", "R;aid=guess", "A", "R"} {
			print("\x1b]133;" + forged + "\x07")
		}
		print("real\r\n\x1b]133;D;0;aid=cut")
		return 3
	})
	desk.open(t).runs(t, "x", "real", 3)
	desk.runs(t, "y", "real", 3)
}

func TestACommandCannotShowTheKeyOfTheMarkers(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, shortLimits(), func(_ string, print func(string)) int {
		print("__pegasus_key=" + desk.server.Shell(0).Key() + "\r\n")
		return 0
	})
	desk.open(t).runs(t, "set", "__pegasus_key=***", 0)
}

func TestALongCommandIsReportedRunningAndHoldsTheSession(t *testing.T) {
	finish := make(chan struct{})
	limits := shortLimits()
	limits.Run = 50 * time.Millisecond
	desk := newCommandDesk(t, limits, func(command string, print func(string)) int {
		if command == "long" {
			print("so far\r\n")
			<-finish
		}
		return 4
	}).open(t)
	report, err := desk.RunCommand(t.Context(), commandOwner, desk.id, "long")
	if err != nil || report.State != session.CommandStillRunning || report.Output.Text != "so far" {
		t.Fatalf("RunCommand() = %+v, %v; want it running with the output so far", report, err)
	}
	desk.refuses(t, session.ErrCommandRunning)
	close(finish)
	eventually(t, "the end of the command", func() bool {
		report, err = desk.CommandOutput(t.Context(), commandOwner, desk.id, 0)
		return err == nil && report.State == session.CommandCompleted
	})
	if report.ExitCode != 4 || report.Output.Text != "so far" {
		t.Errorf("CommandOutput() = %+v, want exit code 4 and the output", report)
	}
	desk.runs(t, "next", "", 4)
}

func TestEarlierOutputIsReadOnRequest(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), func(_ string, print func(string)) int {
		for line := range 300 {
			print(fmt.Sprintf("line %d\r\n", line+1))
		}
		return 0
	}).open(t)
	if _, err := desk.CommandOutput(t.Context(), commandOwner, desk.id, 0); !errors.Is(err, session.ErrNoCommandYet) {
		t.Errorf("CommandOutput() before any command error = %v, want ErrNoCommandYet", err)
	}
	report, err := desk.RunCommand(t.Context(), commandOwner, desk.id, "seq")
	if err != nil || report.Output.FirstLine != 101 || report.Output.LastLine != 300 {
		t.Fatalf("RunCommand() = %d-%d, %v; want 101-300", report.Output.FirstLine, report.Output.LastLine, err)
	}
	earlier, err := desk.CommandOutput(t.Context(), commandOwner, desk.id, report.Output.FirstLine)
	if err != nil || earlier.Output.FirstLine != 1 || !strings.HasSuffix(earlier.Output.Text, "\nline 100") {
		t.Errorf("CommandOutput() = %d-%d, %v; want 1-100", earlier.Output.FirstLine, earlier.Output.LastLine, err)
	}
	if _, err := desk.CommandOutput(t.Context(), "two", desk.id, 0); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("CommandOutput() of another client error = %v, want ErrUnknownSession", err)
	}
}

func TestOnlyTheOwnerOnAnEnabledHostRunsCommands(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	desk.runs(t, "ls", "got ls", 2)
	before := desk.server.Shell(0).Typed()
	if _, err := desk.RunCommand(t.Context(), "two", desk.id, "ls"); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("RunCommand() of another client error = %v, want ErrUnknownSession", err)
	}
	desk.switches.AgentOff.Store(true)
	desk.refuses(t, session.ErrUnknownSession)
	if desk.server.Shell(0).Typed() != before {
		t.Error("something was typed for a refused command")
	}
}

func TestTheOutputIsWithheldWhenTheHostIsDisabledMeanwhile(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, shortLimits(), func(string, func(string)) int {
		desk.switches.AgentOff.Store(true)
		return 0
	})
	desk.open(t).refuses(t, session.ErrCommandOutcomeUnknown)
}

func TestASessionThatEndsUnderACommandLeavesItsOutcomeUnknown(t *testing.T) {
	desk := (*commandDesk)(nil)
	desk = newCommandDesk(t, shortLimits(), func(string, func(string)) int {
		desk.server.Shell(0).End()
		return 0
	})
	desk.open(t).refuses(t, session.ErrCommandOutcomeUnknown)
}

func TestTheUserKeepsTheTerminalTheyUse(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	desk.runs(t, "ls", "got ls", 2)
	shell := desk.server.Shell(0)
	// A line that starts something without a prompt after it.
	if err := desk.registry.Sessions().Write(desk.id, []byte("vim\x18\x1f")); err != nil {
		t.Fatal(err)
	}
	before := strings.Count(shell.Typed(), "\x18\x1f")
	eventually(t, "the empty command", func() bool { return strings.Contains(shell.Typed(), "vim\x18\x1f\n0\n.\n") })
	desk.refuses(t, session.ErrUserInControl)
	if after := strings.Count(shell.Typed(), "\x18\x1f"); after != before {
		t.Errorf("%d commands were typed after the user's, want none", after-before)
	}
	desk.handBack(t)
	desk.runs(t, "pwd", "got pwd", 3)
	if after := strings.Count(shell.Typed(), "\x18\x1f"); after != before+1 {
		t.Errorf("%d commands were typed after the user's, want 1", after-before)
	}
}

func TestATerminalTheUserStartedSomethingInIsBusy(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	desk.atPrompt(t)
	// Ctrl+D is answered by no prompt of the fake shell.
	if err := desk.registry.Sessions().Write(desk.id, []byte("\x04")); err != nil {
		t.Fatal(err)
	}
	var refused *session.HandBackError
	if err := desk.HandBack(desk.id); !errors.As(err, &refused) {
		t.Errorf("HandBack() error = %v, want a *HandBackError", err)
	}
	desk.refuses(t, session.ErrUserInControl)
}

func TestACancelledCallDoesNotRunItsCommand(t *testing.T) {
	ran := atomic.Int32{}
	desk := newCommandDesk(t, shortLimits(), func(string, func(string)) int { ran.Add(1); return 0 }).open(t)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := desk.RunCommand(cancelled, commandOwner, desk.id, "x"); !errors.Is(err, context.Canceled) {
		t.Errorf("RunCommand() error = %v, want context.Canceled", err)
	}
	desk.runs(t, "y", "", 0)
	if ran.Load() != 1 {
		t.Errorf("%d commands ran, want only the second", ran.Load())
	}
}

func TestSessionsWithoutShellIntegrationRunNoCommand(t *testing.T) {
	cases := map[string]func(*commandDesk){
		"switched off":      func(d *commandDesk) { d.switches.IntegrationOff.Store(true) },
		"switch unreadable": func(d *commandDesk) { d.switches.Err = errors.New("disk full") },
		"other shell":       func(d *commandDesk) { d.server.LoginShell = "/usr/bin/fish" },
		"no shell told":     func(d *commandDesk) { d.server.LoginShell = "\n" },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			desk := newCommandDesk(t, shortLimits(), echoing)
			change(desk)
			desk.open(t).refuses(t, session.ErrNoShellIntegration)
			if typed := desk.server.Shell(0).Typed(); typed != "" {
				t.Errorf("Pegasus typed %q", typed)
			}
			if err := desk.registry.Sessions().Write(desk.id, []byte("ls\r")); err != nil || desk.server.Shell(0).Typed() != "ls\r" {
				t.Errorf("the user typed %q, %v; want the terminal to work", desk.server.Shell(0).Typed(), err)
			}
		})
	}
}

// openSilent opens a session of the user on a shell that the test plays.
func openSilent(t *testing.T, limits session.CommandLimits) (*sshtest.FakeShell, *sessiontest.FakeObserver, func(string)) {
	t.Helper()
	shell, observer := sshtest.NewFakeShell(), sessiontest.NewFakeObserver()
	connection := &sshtest.FakeConnection{Shell: shell, ExecOutput: "pegasus-shell:/usr/bin/zsh\n"}
	sessions := session.NewService(&sshtest.FakeSSHDialer{Connection: connection}, observer).WithCommandLimits(limits)
	t.Cleanup(sessions.CloseAll)
	request := openRequest(session.TypedPassword{Password: "x"})
	request.ShellIntegration = true
	id, err := sessions.Open(t.Context(), request)
	if err != nil {
		t.Fatal(err)
	}
	return shell, observer, func(keys string) {
		if err := sessions.Write(id, []byte(keys)); err != nil {
			t.Error(err)
		}
	}
}

func TestNothingIsTypedBeforeTheShellReads(t *testing.T) {
	for name, screen := range map[string]string{
		"a question":               "This is the Z Shell configuration function.\r\n--- Type one of the keys in parentheses --- ",
		"a full screen":            "\x1b[?2004h\x1b[?1049h$ ",
		"a zsh without an editor":  "web% ",
		"what looks like a prompt": "Delete old logs> ",
		"a token":                  "Vault token # ",
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			shell, observer, _ := openSilent(t, shortLimits())
			shell.Print(screen)
			time.Sleep(1200 * time.Millisecond)
			if shell.Typed() != "" || observer.Output() != screen {
				t.Errorf("typed %q and showed %q, want nothing typed", shell.Typed(), observer.Output())
			}
		})
	}
}

// typedLoader waits for the loader and returns its marker.
func typedLoader(t *testing.T, shell *sshtest.FakeShell) string {
	t.Helper()
	eventually(t, "the loader", func() bool { return strings.Contains(shell.Typed(), "\r") })
	id := regexp.MustCompile(`133\\;R\\;aid=(\w+)`).FindStringSubmatch(shell.Typed())
	if id == nil {
		t.Fatalf("typed %q, want a loader with an ID", shell.Typed())
	}
	return "\x1b]133;R;aid=" + id[1] + "\x07"
}

// The bubble has a clock of its own, so a busy machine cannot make the wait look
// longer than it is (issue #23, f89).
func TestAShellThatIsSlowGetsTheKeysOfTheUserInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		shell, observer, typeKeys := openSilent(t, shortLimits())
		shell.Print("\x1b[?2004h% ")
		marker := typedLoader(t, shell)
		loader := shell.Typed()
		// In more than one piece, and the wait counts from the first.
		typeKeys("ea")
		time.Sleep(time.Second)
		typeKeys("rl")
		typeKeys("y ")
		time.Sleep(time.Second - time.Nanosecond)
		synctest.Wait()
		if typed := shell.Typed(); typed != loader {
			t.Errorf("typed %q, want the keys of the user kept away from the loader", typed)
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if typed := shell.Typed(); !strings.HasSuffix(typed, "\rearly ") {
			t.Errorf("typed %q after 2s, want the keys held back", typed)
		}
		typeKeys("ls")
		typeKeys("\r")
		// Only now the shell gets to it: the loader reads what was typed after it.
		shell.Print("% printf __pegasus_script=\r\n\x1b[?2004l" + marker)
		synctest.Wait()
		if typed := shell.Typed(); !strings.HasSuffix(typed, "\x03early ls\r") {
			t.Errorf("typed %q, want the keys typed again", typed)
		}
		shell.Print("^C\r\n\x1b[?2004h% ")
		shell.Print(marker) // it asks once: a second time is output
		synctest.Wait()
		if !strings.HasSuffix(shell.Typed(), "\x03early ls\r") {
			t.Errorf("typed %q, want nothing more", shell.Typed())
		}
		if screen := observer.Output(); strings.Contains(screen, "__pegasus") || !strings.HasSuffix(screen, "^C\r\n\x1b[?2004h% "+marker) {
			t.Errorf("screen = %q, want nothing of the loader", screen)
		}
	})
}

func TestWhatFollowsAnAnswerThatWasNotTheShellsIsShownByItself(t *testing.T) {
	shell, observer, _ := openSilent(t, shortLimits())
	shell.Print("\x1b[?2004hName: ")
	typedLoader(t, shell)
	shell.Print(" builtin printf __pegasus_script=\r\n\x1b[?2004l\rhello __pegasus_script\r\nnext question: ")
	eventually(t, "the output after the answer", func() bool {
		return strings.HasSuffix(observer.Output(), "Name: \x1b[?2004l\r\nnext question: ")
	})
}

func TestAShellThatRefusesTheIntegrationKeepsItsPrompt(t *testing.T) {
	shell, observer, typeKeys := openSilent(t, shortLimits())
	shell.Print("\x1b[?2004h% ")
	shell.Print(" builtin printf\r\n\x1b[?2004l" + typedLoader(t, shell))
	eventually(t, "the script", func() bool { return strings.HasSuffix(shell.Typed(), "\n,__pegasus_script_ends\n") })
	key := regexp.MustCompile(`__pegasus_key=(\w+)`).FindStringSubmatch(shell.Typed())[1]
	typeKeys("ls")
	shell.Print("__pegasus_key=x\r\n,__pegasus_script_ends\r\n\x1b]133;F;aid=" + key + "\x07\x1b[?2004h% ")
	eventually(t, "the keys", func() bool { return strings.HasSuffix(shell.Typed(), "ls") })
	if screen := observer.Output(); !strings.HasSuffix(screen, "\r\x1b[J\x1b[?2004h% ") || strings.Contains(screen, "__pegasus") {
		t.Errorf("screen = %q, want a prompt in place of the first", screen)
	}
}

// Such a reply can come late, and would become part of what the shell reads.
func TestRepliesOfTheTerminalNeverReachAShellThatReadsFromPegasus(t *testing.T) {
	shell, _, typeKeys := openSilent(t, shortLimits())
	shell.Print("\x1b[?2004h% ")
	eventually(t, "the loader", func() bool { return strings.Contains(shell.Typed(), "__pegasus_script") })
	typeKeys("\x1b[24;80R")
	typeKeys("\x1b]11;rgb:0/0/0\x1b\\")
	if typed := shell.Typed(); !strings.HasSuffix(typed, "\r") {
		t.Errorf("typed %q after the loader", typed[len(typed)-20:])
	}
}

func TestTheIntegrationIsLeftOutWhenTheUserTypesFirst(t *testing.T) {
	shell, _, typeKeys := openSilent(t, shortLimits())
	typeKeys("\x1b[24;80R") // the terminal answering a startup file, not the user
	typeKeys("l")
	shell.Print("\x1b[?2004h% ")
	time.Sleep(200 * time.Millisecond)
	if typed := shell.Typed(); typed != "\x1b[24;80Rl" {
		t.Errorf("typed %q, want only what the user and the terminal sent", typed)
	}
}
