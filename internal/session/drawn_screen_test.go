package session

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const (
	takesScreen  = "\x1b[?1049h\x1b[H\x1b[2J"
	leavesScreen = "\x1b[?1049l"
)

func drawnBy(t *testing.T, outputs ...string) *drawnScreen {
	t.Helper()
	drawn := newDrawnScreen()
	t.Cleanup(drawn.turnOff)
	for _, output := range outputs {
		drawn.write([]byte(output))
	}
	return drawn
}

func TestWhatCountsAsAFullScreen(t *testing.T) {
	for name, tc := range map[string]struct {
		outputs []string
		want    string
	}{
		"a screen of its own":          {[]string{"old\r\n" + takesScreen + "vim"}, "vim"},
		"among other modes":            {[]string{"\x1b[?25;1049hvim"}, "vim"},
		"a sequence in two chunks":     {[]string{"old\x1b[?10", "49hvim"}, "vim"},
		"one byte at a time":           {strings.Split(takesScreen+"vim", ""), "vim"},
		"one that was left":            {[]string{takesScreen + "vim", leavesScreen + "done"}, ""},
		"left in the same chunk":       {[]string{takesScreen + "vim" + leavesScreen}, ""},
		"another after it":             {[]string{takesScreen + "vim" + leavesScreen, takesScreen + "less"}, "less"},
		"top, on that of the shell":    {[]string{"\x1b[H\x1b[2Jtop - 1\x1b[3;1HPID", "\x1b[Htop - 2"}, "top - 2\n\nPID"},
		"the command clear":            {[]string{"\x1b[H\x1b[2J\x1b[3Ja file\r\n"}, ""},
		"a log after clear":            {[]string{"\x1b[H\x1b[2J" + strings.Repeat("line\r\n", 30) + "\x1b[1;1H"}, ""},
		"a place without clear":        {[]string{"a\x1b[5;5Hb"}, ""},
		"an escape in the text of one": {[]string{"[?1049h"}, ""},
	} {
		got, picture := "", drawnBy(t, tc.outputs...).picture()
		if picture != nil {
			got = picture.Text()
		}
		if got != tc.want || (picture != nil) != (tc.want != "") {
			t.Errorf("%s: the screen is %q, want %q", name, got, tc.want)
		}
	}
}

func TestADrawnScreenHasTheSizeOfTheWindow(t *testing.T) {
	drawn := drawnBy(t)
	drawn.resize(ssh.WindowSize{Columns: 30, Rows: 5})
	drawn.write([]byte(takesScreen + "\x1b[99;1Hlast"))
	drawn.resize(ssh.WindowSize{Columns: 40, Rows: 9})
	if picture := drawn.picture(); picture.Columns != 40 || picture.Rows != 9 || picture.RowText(5) != "last" {
		t.Errorf("the picture is %d by %d with %q in row 5", picture.Columns, picture.Rows, picture.RowText(5))
	}
}

func TestNothingIsDrawnAfterTheSession(t *testing.T) {
	drawn := drawnBy(t, takesScreen+"vim")
	drawn.turnOff()
	if drawn.write([]byte(takesScreen + "vim")); drawn.isDrawing.Load() || drawn.screen != nil {
		t.Error("a program draws in a session that ended")
	}
}

func TestTheAgentReadsTheWholeScreen(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	asking.shows(takesScreen + "1 one\r\n\x1b[7m2 two\x1b[0m\r\n\x1b[24;1H:")
	report := asking.readScreen("one", 0)
	if report.State != CommandStillRunning || report.Picture == nil || report.Lines != (OutputPage{}) {
		t.Fatalf("readScreen() = %+v, want the picture alone", report)
	}
	if got := report.Picture.Text(); got != "1 one\n2 two"+strings.Repeat("\n", 22)+":" {
		t.Errorf("the screen reads %q", got)
	}
	if lines := asking.readScreen("one", 2); lines.Picture != nil || lines.Lines.Text == "" {
		t.Errorf("readScreen() = %+v before a line, want what was printed", lines)
	}
	if command := asking.report(asking.run, 0); !command.IsFullScreen {
		t.Error("the report of the command does not tell of the full screen")
	}
	press(t, asking.commandTerminal, "j")
	if taken := asking.readScreen("one", 0); taken.State != CommandTakenOver || taken.Picture != nil {
		t.Errorf("readScreen() = %+v while the user is in control, want nothing", taken)
	}
}

func TestAScreenOfAnotherCommandIsNone(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	asking.shows(takesScreen + "vim")
	asking.prints("D;0", asking.run.id)
	if report := asking.readScreen("one", 0); report.Picture != nil {
		t.Errorf("the screen of a command that ended reads %q", report.Picture.Text())
	}
	asking.prints("A", asking.key)
	asking.startsCommand(t)
	asking.shows("plain\r\n")
	if report := asking.readScreen("one", 0); report.Picture != nil || !strings.Contains(report.Lines.Text, "plain") {
		t.Errorf("readScreen() = %+v, want the lines of the next command", report)
	}
}

func TestAPasswordIsHiddenOnTheWholeScreen(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	const password = "correct horse"
	asking.typed.add(vault.Secret(password))
	asking.shows(takesScreen + strings.Repeat("x", 75) + password + " " + asking.key)
	picture := asking.readScreen("one", 0).Picture
	if text := strings.ReplaceAll(picture.Text(), "\n", ""); strings.Contains(text, password) || strings.Contains(text, asking.key) {
		t.Errorf("the screen has a secret: %q", text)
	}
}
