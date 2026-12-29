package session

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// marksIn has the terminal take the chunks in and returns the marks, each with the
// output before it since the last one, and the output after the last.
func (t *commandTerminal) marksIn(chunks ...string) []string {
	shown, marks := []byte(nil), []Mark(nil)
	for _, chunk := range chunks {
		output := t.receiveMarked([]byte(chunk))
		for _, mark := range output.marks {
			mark.Offset += len(shown)
			marks = append(marks, mark)
		}
		shown = append(shown, output.shown...)
	}
	described, before := []string{}, 0
	for _, mark := range marks {
		described = append(described, fmt.Sprintf("%q %s", shown[before:mark.Offset], describeMark(mark)))
		before = mark.Offset
	}
	return append(described, fmt.Sprintf("%q", shown[before:]))
}

func describeMark(mark Mark) string {
	described := string(mark.Kind)
	if mark.HasExitCode {
		described += fmt.Sprintf(" %d", mark.ExitCode)
	}
	if mark.Directory != "" {
		described += " in " + mark.Directory
	}
	return described
}

func expectMarks(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Errorf("marks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func markerText(marker, id string) string { return "\x1b]133;" + marker + ";aid=" + id + "\x07" }

func TestMarksOfALineOfTheUser(t *testing.T) {
	play := func(cut func(stream string) []string) []string {
		terminal, _ := agentTerminal(phaseIdle)
		key := terminal.key
		return terminal.marksIn(cut("ls x\r\n" + markerText("S", key) + "no x\r\n" +
			markerText("A;1;exit=2;dir=/srv/%C3%A9", key) + "$ ")...)
	}
	want := []string{`"ls x\r\n" line_started`, `"no x\r\n" prompt 2 in /srv/é`, `"$ "`}
	expectMarks(t, play(func(stream string) []string { return []string{stream} }), want...)
	expectMarks(t, play(func(stream string) []string { return strings.Split(stream, "") }), want...)
	for cut := range 120 {
		expectMarks(t, play(func(stream string) []string {
			at := min(cut, len(stream))
			return []string{stream[:at], stream[at:]}
		}), want...)
	}
}

// What Pegasus types is hidden, and the marks go where the user sees them.
func TestMarksOfACommandOfTheAgent(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := beginCommand(t, terminal)
	key := terminal.key
	terminal.promptLines = 1
	got := terminal.marksIn("echo of the keys"+markerText("R", key), "echo of the payload"+markerText("C", run.id)+"gone",
		"\r\n"+markerText("D;4", run.id)+"\x1b[?2004l"+markerText("A;1;exit=4;dir=/", key)+"$ ")
	expectMarks(t, got, `"rm x\r\n" command_started`, `"gone\r\n" command_ended 4`, `"\x1b[?2004l" prompt 4 in /`, `"$ "`)
}

func TestAPromptDrawnAgainIsMarkedWhereItGoes(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.withdrawRun(run)
	key := terminal.key
	got := terminal.marksIn(markerText("R", key) + "hidden" + markerText("A;1;exit=0;dir=/", key) + "$ ")
	expectMarks(t, got, `"\r\x1b[J" prompt 0 in /`, `"$ "`)
}

func (t *commandTerminal) withdrawRun(run *commandRun) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	run.withdrawn = true
}

// The line of the user crossed the keys that announce a command, and its echo was
// held back. It comes before the mark of its output, and before that output.
func TestAMarkComesAfterTheOutputThatWasHeldBackBeforeIt(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	beginCommand(t, terminal)
	terminal.typeOutbox()
	got := terminal.marksIn("uptime\r\n" + markerText("S", terminal.key) + "up 3 days\r\n")
	expectMarks(t, got, `"uptime\r\n" line_started`, `"up 3 days\r\n"`)
}

// A program can print any marker. Without the ID of the session, or of the command
// that runs, it is output like any other, and marks nothing.
func TestNothingThatAProgramPrintsIsAMark(t *testing.T) {
	forged := ""
	for _, marker := range []string{"A;1;exit=0;dir=/evil", "S", "C", "D;0", "R"} {
		forged += markerText(marker, "guess") + "\x1b]133;" + marker + "\x07"
	}
	terminal, _ := agentTerminal(phaseIdle)
	expectMarks(t, terminal.marksIn(forged), fmt.Sprintf("%q", forged))
	run := beginCommand(t, terminal)
	terminal.marksIn(markerText("R", terminal.key) + markerText("C", run.id))
	expectMarks(t, terminal.marksIn(forged), fmt.Sprintf("%q", forged))
	// A marker of the session at the wrong time marks nothing either.
	expectMarks(t, terminal.marksIn(markerText("S", terminal.key)+markerText("C", run.id)),
		fmt.Sprintf("%q", markerText("C", run.id)))
}

func TestASessionWithoutIntegrationHasNoMarks(t *testing.T) {
	terminal := newCommandTerminal("s", sshtest.NewFakeShell(), nil, CommandLimits{})
	terminal.phase = phaseUnavailable
	got := terminal.marksIn("$ ", markerText("S", terminal.key), markerText("A;1;exit=0;dir=/", terminal.key), "$ ")
	expectMarks(t, got, `"$ $ "`)
}

func TestTheInterfaceNeverGetsTheIDOfTheSession(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	output := terminal.receiveMarked([]byte(markerText("A;1;exit=0;dir=/", terminal.key) + "$ "))
	if seen := fmt.Sprintf("%+v %s", output.marks, output.shown); strings.Contains(seen, terminal.key) {
		t.Errorf("the interface gets %q, want nothing of the ID", seen)
	}
}

func TestReadableDirectory(t *testing.T) {
	for name, want := range map[string]string{
		"/srv/My files/é漢": "/srv/My files/é漢",
		"/a\x1b]0;x\a\nb":  "/a\uFFFD]0;x\uFFFD\uFFFDb",
		"/\u202egnp.exe":   "/\uFFFDgnp.exe",
		"/\xff":            "/\uFFFD",
		"":                 "",
	} {
		if got := readableDirectory(name); got != want {
			t.Errorf("readableDirectory(%q) = %q, want %q", name, got, want)
		}
	}
}

// A prompt is only clean where the shell says so: 0 has input waiting, 2 cannot tell.
func TestMarkOfAPromptTellsOfInputBeforeIt(t *testing.T) {
	for state, want := range map[string]bool{"0": true, "1": false, "2": true} {
		terminal, _ := agentTerminal(phaseIdle)
		output := terminal.receiveMarked([]byte(markerText("A;"+state+";exit=0;dir=/", terminal.key)))
		if len(output.marks) != 1 || output.marks[0].MayHaveInput != want {
			t.Errorf("state %s: marks = %+v, want MayHaveInput %t", state, output.marks, want)
		}
	}
}
