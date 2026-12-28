package session

import (
	"strings"
	"testing"
)

// played feeds steps to a new filter: "<" starts what the user types, and anything
// else is what the terminal shows. All of that at once or byte by byte must make no
// difference.
func played(t *testing.T, steps ...string) string {
	t.Helper()
	whole, cut := sudoFilter{prompt: []byte(promptOfSudo)}, sudoFilter{prompt: []byte(promptOfSudo)}
	got, pieces := strings.Builder{}, strings.Builder{}
	for _, step := range steps {
		if keys, isTyped := strings.CutPrefix(step, "<"); isTyped {
			whole.noteKeys([]byte(keys))
			cut.noteKeys([]byte(keys))
			continue
		}
		got.Write(whole.readable([]byte(step)))
		for _, char := range []byte(step) {
			pieces.Write(cut.readable([]byte{char}))
		}
	}
	if pieces.String() != got.String() {
		t.Errorf("readable() = %q at once and %q in pieces", got.String(), pieces.String())
	}
	return got.String()
}

// Issue #22: a program with a prompt of its own shows its signs in many ways. The
// steps after the prompt are what each shows for "pw", or another password.
func TestNoSignForAPasswordReachesTheAgentHoweverItIsDrawn(t *testing.T) {
	const prompt = "Password: "
	for name, steps := range map[string][]string{
		"plain":                    {"<p", "*", "<w", "*", "<\r", "\r\n"},
		"after an escape":          {"<p", "\x1b[?25l*\x1b[?25h", "<w", "\x1b[?25l*\x1b[?25h", "<\r", "\r\n"},
		"coloured":                 {"<p", "\x1b[1;31m*\x1b[0m", "<w", "\x1b[1;31m*\x1b[0m", "<\r", "\r\n"},
		"the line drawn again":     {"<p", "\r\x1b[KPassword: *", "<w", "\r\x1b[KPassword: **", "<\r", "\r\n"},
		"drawn again from its end": {"<p", "\x1b[2K\x1b[11G*\x1b[1GPassword: ", "<w", "\x1b[12G*", "<\r", "\r\n"},
		"it starts like the text":  {"<P", "\r\x1b[KPassword: *", "<w", "\r\x1b[KPassword: **", "<\r", "\r\n"},
		"it starts with the sign":  {"<*", "*", "<w", "*", "<\r", "\r\n"},
		"it is only signs":         {"<***", "***", "<\r", "\r\n"},
		"it starts with a blank":   {"< ", "*", "<w", "*", "<\r", "\r\n"},
		"bullets after an escape":  {"<p", "\x1b[0m\u2022", "<w", "\x1b[0m\u2022", "<\r", "\r\n"},
		"wiped at the end":         {"<pw", "**", "<\r", "\b \b\b \b\r\n"},
		"typed before any answer":  {"<pw\r", "**\r\n"},
		"pasted":                   {"<\x1b[200~pw\x1b[201~", "**", "<\r", "\r\n"},
		"corrected":                {"<p", "*", "<\x7f", "\b \b", "<q", "*", "<\r", "\r\n"},
		"a dialog":                 {"<p", "\x1b[12;20H*", "<w", "\x1b[12;21H*\x1b[12;22H", "<\r", "\x1b[14;1H"},
		"a dialog drawn again":     {"<p", "\x1b[5;1H*", "<\r", "\x1b[4;1HLogin\r\n> *\r\n"},
		"rows above drawn again":   {"<p", "\x1b[1A\r\x1b[2KLogin\r\n\x1b[2KPassword: *", "<\r", "\x1b[1A\r\x1b[2KLogin\r\n\x1b[2KPassword: *\r\n"},
		"a form drawn again":       {"<p", "\x1b[1G\x1b[JLogin\r\nPassword: *\r\nOK\x1b[2A", "<w", "\x1b[1G\x1b[JLogin\r\nPassword: **\r\nOK\x1b[2A", "<\r", "\r\n"},
		"more than one row under":  {"<p", "*\r\n(hint)\x1b[1A\x1b[12G", "<w", "\x1b[1G> **\r\n(hint)\x1b[1A", "<\r", "\r\n"},
	} {
		t.Run(name, func(t *testing.T) {
			got := played(t, append([]string{prompt}, steps...)...)
			if !strings.HasPrefix(got, prompt) || strings.ContainsAny(got, feedbackSigns) || strings.Count(got, "Login") > 1 {
				t.Errorf("readable() = %q, want no sign after the prompt, nor how often it was drawn", got)
			}
		})
	}
}

func TestWhatTheUserTypesWithTheEchoOnIsRead(t *testing.T) {
	for name, tc := range map[string]struct {
		steps []string
		want  string
	}{
		"a pattern":              {[]string{"<l", "l", "<s", "s", "< ", " ", "<*", "*", "<\r", "\r\n* one\r\n"}, "ls *\r\n* one\r\n"},
		"coloured by the shell":  {[]string{"<l", "l\b\x1b[32ml", "<s *", "s *", "<\r", "\r\n"}, "l\b\x1b[32mls *\r\n"},
		"faster than the answer": {[]string{"<ls *\r", "ls *\r\n* one\r\n"}, "ls *\r\n* one\r\n"},
		"letters of any kind":    {[]string{"<\u00fc", "\u00fc", "<*", "*", "<\r", "\r\n"}, "\u00fc*\r\n"},
		"from the history":       {[]string{"<\x1b[A", "rm *.log", "<\r", "\r\n* gone\r\n"}, "rm *.log\r\n* gone\r\n"},
		"no answer, then output": {[]string{"<p", "<\r", "\r\n* first\r\n"}, "\r\n* first\r\n"},
		"nothing typed":          {[]string{"* first\r\n", "<\r", "* second\r\n"}, "* first\r\n* second\r\n"},
		"keys of a program":      {[]string{"<j", "\r\x1b[Kline two\r\n", "<k", "\r\x1b[Kline one\r\n"}, "\r\x1b[Kline two\r\n\r\x1b[Kline one\r\n"},
		"a program that is over": {[]string{"<p", "\x1b[3;1H* a", "\x1b[?1049l* b\r\n"}, "\x1b[3;1H\n* b\r\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := played(t, tc.steps...); got != tc.want {
				t.Errorf("readable() = %q, want %q", got, tc.want)
			}
		})
	}
}

// What was typed before the tab was shared is not for the agent, also when it waited.
func TestTheLineHeldAtTheFirstCleanPromptIsFromBeforeIt(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.control = newUnsharedControl(newTerminalControl(func(ControlState) {}))
	press(t, terminal, "export TOKEN=before")
	if err := terminal.share(); err != nil {
		t.Fatal(err)
	}
	terminal.receive([]byte("\r$ export TOKEN=before"))
	terminal.handBackAfterCtrlC(t)
	if got := terminal.readScreen("one", 0).Lines.Text; got != "" {
		t.Errorf("readScreen() = %q, want nothing of the line from before", got)
	}
}

// The password is typed before the line that asks for it is there.
func TestThePasswordTypedAheadOfItsPromptLeavesNoSign(t *testing.T) {
	got := played(t, "$ ", "<login\rpw\r", "login\r\n", "Password: **\r\n", "* welcome\r\n")
	if want := "$ login\r\nPassword: \n* welcome\r\n"; got != want {
		t.Errorf("readable() = %q, want %q", got, want)
	}
}

// A line longer than any password is no secret, and what waited for it is read.
func TestALongLineIsNotHeldBack(t *testing.T) {
	long := strings.Repeat("x", maxSecretColumns+9)
	if got := played(t, "<p", "\r"+long); got != "\r"+long[:maxSecretColumns+1] {
		t.Errorf("readable() returns %d bytes, want %d", len(got), maxSecretColumns+2)
	}
}

// The next prompt of the shell ends what a program left open.
func TestACleanPromptEndsTheWatchOverTheKeys(t *testing.T) {
	for shown, want := range map[string]string{"\x1b[5;1H* half": "\x1b[5;1H\n", "half": "half"} {
		filter := sudoFilter{prompt: []byte(promptOfSudo)}
		filter.noteKeys([]byte("q"))
		got := string(filter.readable([]byte(shown)))
		got += string(filter.pass())
		got += string(filter.readable([]byte("$ * and more")))
		if got != want+"$ * and more" {
			t.Errorf("readable() = %q after %q, want %q", got, shown, want+"$ * and more")
		}
	}
}

func TestAPasswordTypedInATakenTerminalLeavesNoSignOnTheScreen(t *testing.T) {
	for name, answers := range map[string][2]string{
		"escape first": {"\x1b[?25l*", "\x1b[?25l*"}, "drawn again": {"\r\x1b[KPassword: *", "\r\x1b[KPassword: **"},
	} {
		t.Run(name, func(t *testing.T) {
			terminal, _ := agentTerminal(phaseIdle)
			terminal.play(t, "read-password\r", "<S")
			terminal.receive([]byte("read-password\r\nPassword: "))
			press(t, terminal, "*")
			terminal.receive([]byte(answers[0]))
			press(t, terminal, "w")
			terminal.receive([]byte(answers[1]))
			press(t, terminal, "\r")
			terminal.receive([]byte("\r\n* done\r\n"))
			terminal.prints("A;1", terminal.key)
			terminal.handBackAfterCtrlC(t)
			for _, read := range []string{terminal.readScreen("one", 0).Lines.Text, terminal.readTurn(t.Context()).Text} {
				if !strings.Contains(read, "Password: \n") || strings.Count(read, "*") != 1 || !strings.Contains(read, "* done") {
					t.Errorf("the agent reads %q, want nothing on the line of the password", read)
				}
			}
		})
	}
}
