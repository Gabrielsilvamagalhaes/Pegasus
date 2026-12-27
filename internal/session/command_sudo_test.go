package session

import (
	"strings"
	"testing"
)

const promptOfSudo = "[pegasus sudo X] password: "

// filtered feeds output to a new filter at once and byte by byte, which must make
// no difference.
func filtered(t *testing.T, output string) string {
	t.Helper()
	whole := &sudoFilter{prompt: []byte(promptOfSudo)}
	got := string(whole.readable([]byte(output)))
	cut, pieces := &sudoFilter{prompt: []byte(promptOfSudo)}, strings.Builder{}
	for _, char := range []byte(output) {
		pieces.Write(cut.readable([]byte{char}))
	}
	if pieces.String() != got {
		t.Errorf("readable(%q) = %q at once and %q in pieces", output, got, pieces.String())
	}
	return got
}

// f87: a program that prints the prompt of the session hides its own line at most.
func TestWhatHidesAfterTheSudoPromptEndsWithItsLine(t *testing.T) {
	for name, leave := range map[string]string{
		"line end": "\n", "vertical tab": "\v", "form feed": "\f", "next line": "\x1bE", "index": "\x1bD", "reverse index": "\x1bM",
		"next line of CSI": "\x1b[E", "line up": "\x1b[2F", "up": "\x1b[A", "down": "\x1b[3B", "position": "\x1b[5;1H", "row": "\x1b[7d",
		"other screen": "\x1b[?1049h", "scroll": "\x1b[S", "restored cursor": "\x1b[u", "reset": "\x1bc",
		"next line in UTF-8": "\u0085", "after an open title": "\x1b]0;x\x1bE", "more than a line": strings.Repeat("*", maxSecretColumns-3),
	} {
		t.Run(name, func(t *testing.T) {
			if got, want := filtered(t, promptOfSudo+"***"+leave+"next"), promptOfSudo+"\nnext"; !strings.HasSuffix(got, "next") ||
				strings.Trim(got, "*") != want {
				t.Errorf("readable() = %q, want %q", got, want)
			}
		})
	}
	for name, stay := range map[string]string{
		"wiped": "***\b \b\b \b\b \b", "coloured": "\x1b[1;31m***\x1b[0m\x1b[K", "moved": "\r***\x1b[3G**\x1b[2D*\x1b[C*",
		"a title": "\x1b]0;x\x07***\x1b]0;y\x1b\\*", "modes": "\x1b[?2004l*\x1b[?25h*", "character set": "\x1b(B*", "letters": "h\u00fcnter\u20ac",
	} {
		if got := filtered(t, promptOfSudo+stay); got != promptOfSudo {
			t.Errorf("%s: readable() = %q, want only the prompt", name, got)
		}
	}
}

// f87: "sudo -p" has a prompt of its own, and so has every other program.
func TestTheSignsForAPasswordAreHiddenWhateverAskedForIt(t *testing.T) {
	const erased = "\b \b\b \b"
	for name, tc := range map[string]struct {
		keys, shown []string
		want        string
	}{
		"letter by letter": {[]string{"p", "w", "\r"}, []string{"*", "*", erased + "\r\nroot\r\n"}, "\nroot\r\n"},
		"faster than the terminal": {
			[]string{"p", "w", "\r"}, []string{"", "", "**" + erased + "\r\nroot\r\n"}, "\nroot\r\n",
		},
		"pasted":  {[]string{"pw\r"}, []string{"**" + erased + "\r\nroot\r\n"}, "\nroot\r\n"},
		"bullets": {[]string{"p", "w"}, []string{"\u2022", "\u2022"}, ""},
		"echo on": {[]string{"l", "*", "\r"}, []string{"l", "*", "\r\n*** a banner ***\r\n"}, "l*\r\n*** a banner ***\r\n"},
		"echo off, no sign": {
			[]string{"p", "\r"}, []string{"", "\r\n* first\r\n"}, "\r\n* first\r\n",
		},
	} {
		t.Run(name, func(t *testing.T) {
			filter, got := &sudoFilter{prompt: []byte(promptOfSudo)}, strings.Builder{}
			for index, keys := range tc.keys {
				filter.noteKeys([]byte(keys))
				got.Write(filter.readable([]byte(tc.shown[index])))
			}
			if got.String() != tc.want {
				t.Errorf("readable() = %q, want %q", got.String(), tc.want)
			}
		})
	}
}

func TestAPasswordForAnotherPromptLeavesNoTraceOnTheScreen(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := terminal.runTo(t)
	terminal.receive([]byte("password: "))
	for range 17 {
		press(t, terminal, "x")
		terminal.receive([]byte("*"))
	}
	press(t, terminal, "\r")
	terminal.receive([]byte(strings.Repeat("\b \b", 17) + "\r\n"))
	terminal.prints("D;0", run.id)
	terminal.prints("A;1", terminal.key)
	terminal.handBackAfterCtrlC(t)
	terminal.expectScreen(t, CommandCompleted, "rm x\npassword: ")
	if got := terminal.readTurn(t.Context()).Text; strings.Trim(got, "\n") != "" {
		t.Errorf("readTurn() = %q, want nothing of the password", got)
	}
}
