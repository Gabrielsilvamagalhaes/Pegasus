package session

import (
	"fmt"
	"strings"
	"testing"
)

func (t *commandTerminal) expectScreen(test *testing.T, state CommandState, want string) {
	test.Helper()
	if report := t.readScreen("one", 0); report.State != state || report.Lines.Text != want {
		test.Errorf("readScreen() = %s %q, want %s %q", report.State, report.Lines.Text, state, want)
	}
}

// runTo gets a command of the agent to where its output starts.
func (t *commandTerminal) runTo(test *testing.T) *commandRun {
	test.Helper()
	run := beginCommand(test, t)
	t.typeOutbox()
	t.prints("R", t.key)
	t.typeOutbox()
	t.prints("C", run.id)
	return run
}

func TestTheScreenIsWhatTheUserSawAndHowFarTheCommandIs(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.receive([]byte("Welcome\r\n\x1b[1m$ \x1b[0m"))
	terminal.expectScreen(t, CommandNone, "Welcome\n$ ")
	run := terminal.runTo(t)
	terminal.receive([]byte("\x1b[32mout\x1b[0m\r\n"))
	terminal.expectScreen(t, CommandStillRunning, "Welcome\n$ rm x\nout")
	run.isQuiet = true
	terminal.expectScreen(t, CommandMaybeWaiting, "Welcome\n$ rm x\nout")
	terminal.prints("D;3", run.id)
	terminal.prints("A;1", terminal.key)
	terminal.receive([]byte("$ "))
	terminal.expectScreen(t, CommandCompleted, "Welcome\n$ rm x\nout\n$ ")
	if report := terminal.readScreen("one", 0); report.ExitCode != 3 {
		t.Errorf("exit code = %d, want 3", report.ExitCode)
	}
	if report := terminal.readScreen("two", 0); report.State != CommandNone {
		t.Errorf("state = %s for a client that ran nothing, want none", report.State)
	}
}

func TestTheScreenOfTheUserIsReadOnlyOnceTheyHandItBack(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := terminal.runTo(t)
	terminal.receive([]byte("before\r\n"))
	press(t, terminal, "k")
	terminal.receive([]byte("theirs\r\n"))
	for _, before := range []int{0, 1, 2, 3, 99} {
		if report := terminal.readScreen("one", before); report != (ScreenReport{State: CommandTakenOver}) {
			t.Errorf("readScreen(%d) = %+v while the user is in control, want nothing", before, report)
		}
	}
	terminal.prints("D;0", run.id)
	terminal.prints("A;1", terminal.key)
	terminal.handBackAfterCtrlC(t)
	terminal.expectScreen(t, CommandCompleted, "rm x\nbefore\ntheirs")
	// It does not count as having read the turn of the user.
	// Nor does the next command take it away, which brings it to the agent.
	beginCommand(t, terminal)
	if page := terminal.readTurn(t.Context()); page.Text != "theirs" {
		t.Errorf("readTurn() = %q after the next command, want the turn still there", page.Text)
	}
	press(t, terminal, "k")
	terminal.expectScreen(t, CommandTakenOver, "")
	terminal.leaveToUser()
	terminal.expectScreen(t, CommandTakenOver, "")
}

func TestTheScreenIsReadInPagesAndKeepsAnEnd(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	for line := range maxKeptLines + 500 {
		terminal.receive(fmt.Appendf(nil, "line %d\r\n", line+1))
	}
	page := terminal.readScreen("one", 0).Lines
	if page.LastLine-page.FirstLine+1 != OutputPageLines || page.TotalLines != maxKeptLines+500 || page.OldestLine != 501 {
		t.Errorf("page = %d-%d of %d from %d, want the limits of any output",
			page.FirstLine, page.LastLine, page.TotalLines, page.OldestLine)
	}
	earlier := terminal.readScreen("one", page.FirstLine).Lines
	if earlier.LastLine != page.FirstLine-1 || !strings.HasSuffix(earlier.Text, fmt.Sprintf("line %d", earlier.LastLine)) {
		t.Errorf("earlier page ends at %d, want right before %d", earlier.LastLine, page.FirstLine)
	}
}

func TestTheScreenHidesTheSecretsOfTheTerminal(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := terminal.runTo(t)
	terminal.receive([]byte(run.id + " " + terminal.key + "\r\n" + "after\r\n"))
	want := "*** ***\nafter"
	terminal.expectScreen(t, CommandStillRunning, "rm x\n"+want)
	if report := terminal.report(run, 0); report.Output.Text != want {
		t.Errorf("report = %q, want %q", report.Output.Text, want)
	}
}

// What follows the prompt of sudo stands for the password, whatever it is, also
// when the user took over right at the prompt.
func TestNothingAfterTheSudoPromptIsReadable(t *testing.T) {
	for name, feedback := range map[string]string{
		"nothing": "", "asterisks": "*****", "asterisks erased": "*****" + strings.Repeat("\b \b", 5),
		"spaces": strings.Repeat(" ", 17), "letters": "hunter2", "over the prompt": "\r***\x1b[3G****\x1b[K**",
		"tabs, colours and a title": "\t\x1b[31m*\x1b[0m\x1b]0;*****", "a long line": strings.Repeat("x", maxSecretColumns-1),
		"not even text": "\x00\xff\x1b\x7f\x18\u2022\u2022",
	} {
		t.Run(name, func(t *testing.T) {
			for _, isTakenOver := range []bool{false, true} {
				terminal, _ := agentTerminal(phaseIdle)
				run := terminal.runTo(t)
				for _, char := range []byte("first\r\n" + terminal.sudoPrompt) {
					terminal.receive([]byte{char})
				}
				if isTakenOver {
					press(t, terminal, "h")
				}
				terminal.receive([]byte(feedback))
				if isTakenOver {
					press(t, terminal, "\r")
				}
				terminal.receive([]byte("\r\nroot\r\n" + terminal.sudoPrompt + feedback + "\r\nlast\r\n"))
				terminal.prints("D;0", run.id)
				terminal.prints("A;1", terminal.key)
				if isTakenOver {
					terminal.handBackAfterCtrlC(t)
				}
				prompt := terminal.sudoPrompt
				rest := "\nroot\n" + prompt + "\nlast"
				terminal.expectScreen(t, CommandCompleted, "rm x\nfirst\n"+prompt+rest)
				output, turn := "first\n"+prompt+rest, ""
				if isTakenOver {
					output, turn = "first\n"+prompt, rest
				}
				if got := terminal.report(run, 0).Output.Text; got != output {
					t.Errorf("output = %q, want %q", got, output)
				}
				if got := terminal.readTurn(t.Context()).Text; got != turn {
					t.Errorf("readTurn() = %q, want %q", got, turn)
				}
			}
		})
	}
}

// The user takes over while the agent reads, at another step of it each time.
func TestAReadScreenNeverHasWhatTheUserTypedMeanwhile(t *testing.T) {
	for range 2000 {
		terminal, _ := agentTerminal(phaseIdle)
		done := make(chan struct{})
		go func() {
			defer close(done)
			_ = terminal.typeAsUser([]byte("k"))
			terminal.receive([]byte("private\r\n"))
		}()
		if report := terminal.readScreen("one", 0); strings.Contains(report.Lines.Text, "private") {
			t.Fatalf("readScreen() = %+v, want nothing of the user", report)
		}
		<-done
	}
}

// A command may print for hours, with or without line ends.
func TestWhatIsKeptOfALongCommandIsBounded(t *testing.T) {
	for name, printed := range map[string]string{
		"lines": strings.Repeat("a line of a log\r\n", 2000), "blank lines": strings.Repeat("\n", 32*1024),
		"no line end": strings.Repeat("x", 32*1024), "sequence without end": "\x1b]0;" + strings.Repeat("x", 32*1024),
	} {
		t.Run(name, func(t *testing.T) {
			terminal, _ := agentTerminal(phaseIdle)
			run := terminal.runTo(t)
			for range 150 {
				terminal.receive([]byte(printed))
			}
			for _, recorded := range []*recording{&run.recording, &terminal.shown} {
				output := &recorded.output
				if len(recorded.raw) != 0 || output.keptBytes > maxKeptBytes || len(output.lines) > maxKeptLines ||
					cap(output.lines) > 4*maxKeptLines || len(output.cells) > maxLineRunes || len(output.escapes.parameters) > maxParameters {
					t.Errorf("kept %d raw and %d bytes in %d lines of %d", len(recorded.raw), output.keptBytes, len(output.lines), cap(output.lines))
				}
			}
		})
	}
}
