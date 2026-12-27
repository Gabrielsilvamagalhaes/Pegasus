package session

import (
	"errors"
	"strings"
	"testing"
)

// expectBlocked checks what the interface is told and what HandBack answers.
func (t *commandTerminal) expectBlocked(test *testing.T, want HandBackBlock) {
	test.Helper()
	if state := t.control.current(); state.Controller != ControllerUser || state.Blocked != want {
		test.Errorf("control = %+v, want the user with the block %q", state, want)
	}
	if want == NotBlocked {
		return
	}
	var refused *HandBackError
	if err := t.handBack(hasArrived); !errors.As(err, &refused) || refused.Block != want || !errors.Is(err, ErrPromptNotClean) {
		test.Errorf("handBack() error = %v, want the block %q", err, want)
	}
}

func (t *commandTerminal) expectHandedBack(test *testing.T) {
	test.Helper()
	t.expectBlocked(test, NotBlocked)
	if err := t.handBack(hasArrived); err != nil {
		test.Errorf("handBack() error = %v, want the terminal handed back", err)
	}
}

func TestTheTerminalGoesBackAtACleanPromptOnly(t *testing.T) {
	const clean, waiting, unknown = "A;1", "A;0", "A;2"
	cases := map[string]struct {
		phase   terminalPhase
		keys    string
		markers []string
		want    HandBackBlock
	}{
		"half a line":                              {phaseIdle, "ls", nil, NotBlocked},
		"a line":                                   {phaseIdle, "ls\r", nil, BlockCommandRunning},
		"a line that runs":                         {phaseIdle, "ls\r", []string{"S"}, BlockCommandRunning},
		"a line that ended":                        {phaseIdle, "ls\r", []string{"S", clean}, NotBlocked},
		"an empty line":                            {phaseIdle, "\r", []string{clean}, NotBlocked},
		"two lines at once":                        {phaseIdle, "sleep 1\rcat > f\r", []string{"S", waiting}, BlockLineWaiting},
		"the second of two lines":                  {phaseIdle, "sleep 1\rcat > f\r", []string{"S", waiting, "S"}, BlockCommandRunning},
		"under a command of the agent":             {phaseRunning, "yes", nil, BlockCommandRunning},
		"a password for a command of the agent":    {phaseRunning, "pw\r", []string{clean}, NotBlocked},
		"a line ahead of a command of the agent":   {phaseRunning, "cat > f\r", []string{waiting}, BlockLineWaiting},
		"before the prompt after a command":        {phaseSettling, "\x04", []string{waiting}, BlockLineWaiting},
		"a line that was still on its way":         {phaseRunning, "cat > f\r", []string{clean, "S"}, BlockCommandRunning},
		"the hooks were changed":                   {phaseIdle, "PS0=x\r", []string{unknown}, BlockPromptUnknown},
		"the prompt after that":                    {phaseIdle, "PS0=x\r\r", []string{unknown, clean}, NotBlocked},
		"a prompt that says nothing":               {phaseIdle, "ls\r", []string{"A"}, BlockPromptUnknown},
		"a marker of a program":                    {phaseIdle, "cat log\r", []string{"S", "forged"}, BlockCommandRunning},
		"a dirty prompt without a line of theirs":  {phaseSettling, "k", []string{waiting}, NotBlocked},
		"a session without the shell integration":  {phaseUnavailable, "ls\r", nil, NotBlocked},
		"a second line at a prompt that was clean": {phaseIdle, "ls\r", []string{clean, "S"}, BlockCommandRunning},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			terminal, _ := agentTerminal(tc.phase)
			press(t, terminal, tc.keys)
			for _, marker := range tc.markers {
				if marker == "forged" {
					terminal.prints(clean, "guess")
					continue
				}
				terminal.prints(marker, terminal.key)
			}
			if tc.want == NotBlocked {
				terminal.expectHandedBack(t)
				return
			}
			terminal.expectBlocked(t, tc.want)
		})
	}
}

// The line reaches the shell after the prompt that Pegasus saw, and after the
// user handed the terminal back. Nothing of the agent follows it.
func TestALineThatStartsAfterTheHandBackKeepsTheAgentOut(t *testing.T) {
	terminal, shell := agentTerminal(phaseRunning)
	press(t, terminal, "cat > f\r")
	terminal.prints("A;1", terminal.key)
	terminal.expectHandedBack(t)
	terminal.prints("S", terminal.key)
	if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrUserInControl) || shell.Typed() != "cat > f\r" {
		t.Errorf("begin() error = %v after %q, want ErrUserInControl and nothing typed", err, shell.Typed())
	}
	terminal.expectBlocked(t, BlockCommandRunning)
	terminal.prints("A;1", terminal.key)
	terminal.expectHandedBack(t)
	if _, err := terminal.begin(t.Context(), "one", "ls"); err != nil {
		t.Errorf("begin() error = %v at the next clean prompt", err)
	}
}

// Such a line starts nothing yet, and the shell shows no prompt of its own.
func TestTheFirstLineOfACommandTypedAheadIsSeenToo(t *testing.T) {
	terminal, _ := agentTerminal(phaseRunning)
	press(t, terminal, "echo 'abc\r")
	terminal.prints("A;1", terminal.key)
	terminal.receive([]byte(editorOn + "$ "))
	terminal.expectHandedBack(t)
	for _, char := range []byte("echo 'abc\r\n" + editorOff + editorOn + "> ") {
		terminal.receive([]byte{char})
	}
	terminal.expectBlocked(t, BlockCommandRunning)
	terminal.prints("A;1", terminal.key)
	press(t, terminal, "ls\r")
	terminal.prints("A;1", terminal.key)
	terminal.expectHandedBack(t)
	terminal.receive([]byte("a job says " + editorOff))
	if terminal.control.isUser() {
		t.Error("a program in the background took the terminal, and no line was ahead")
	}
}

// The start of the line that runs a command of the agent is not the user's.
func TestTheLineOfTheAgentIsNoLineOfTheUser(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	for _, marker := range []string{"S", "R"} {
		terminal.prints(marker, terminal.key)
	}
	terminal.prints("C", run.id)
	terminal.prints("D;0", run.id)
	terminal.prints("A;0", terminal.key)
	if terminal.phase != phaseIdle || !isClosed(run.ended) {
		t.Errorf("phase = %d, want the terminal free: the user typed nothing", terminal.phase)
	}
}

// The round trip ends with the server having every key that was typed before.
func TestALineTypedAheadIsAwaitedOnTheServerFirst(t *testing.T) {
	terminal, _ := agentTerminal(phaseRunning)
	press(t, terminal, "cat > f\r")
	terminal.prints("A;1", terminal.key)
	lineArrives := func() error { terminal.prints("S", terminal.key); return nil }
	if err := terminal.handBack(lineArrives); !errors.Is(err, ErrPromptNotClean) {
		t.Errorf("handBack() error = %v, want ErrPromptNotClean", err)
	}
	terminal.prints("A;1", terminal.key)
	gone := errors.New("connection lost")
	if err := terminal.handBack(func() error { return gone }); !errors.Is(err, gone) || !terminal.control.isUser() {
		t.Errorf("handBack() error = %v, want the failure and the user in control", err)
	}
	terminal.expectHandedBack(t)
	press(t, terminal, "ls\r")
	terminal.prints("A;1", terminal.key)
	if err := terminal.handBack(func() error { return gone }); err != nil {
		t.Errorf("handBack() error = %v, want no round trip for a line typed at the prompt", err)
	}
}

func TestTheInterfaceHearsWhenThePromptIsClean(t *testing.T) {
	heard := []string{}
	terminal, _ := agentTerminal(phaseIdle)
	terminal.control = newTerminalControl(func(state ControlState) {
		heard = append(heard, string(state.Controller)+" "+string(state.Blocked))
	})
	live := &liveSession{shell: terminal.shell, terminal: terminal, control: terminal.control}
	observer := FakeSilentObserver{}
	marker := func(kind string) {
		live.relayChunk(observer, []byte("\x1b]133;"+kind+";aid="+terminal.key+"\x07"))
	}
	marker("A;1")
	if err := live.typeAsUser([]byte("ls\r")); err != nil {
		t.Fatal(err)
	}
	marker("S")
	marker("A;0")
	marker("A;1")
	want := "user command_running,user line_waiting,user "
	if got := strings.Join(heard, ","); got != want {
		t.Errorf("heard %q, want %q", got, want)
	}
}

// FakeSilentObserver ignores everything.
type FakeSilentObserver struct{ Observer }
