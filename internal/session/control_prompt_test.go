package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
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
	if err := t.handBack(); !errors.As(err, &refused) || refused.Block != want || !errors.Is(err, ErrPromptNotClean) {
		test.Errorf("handBack() error = %v, want the block %q", err, want)
	}
}

func (t *commandTerminal) expectHandedBack(test *testing.T) {
	test.Helper()
	t.expectBlocked(test, NotBlocked)
	if err := t.handBack(); err != nil {
		test.Errorf("handBack() error = %v, want the terminal handed back", err)
	}
}

// handBackAfterCtrlC is the user who typed something at the prompt, leaves the
// line and hands the terminal back.
func (t *commandTerminal) handBackAfterCtrlC(test *testing.T) {
	test.Helper()
	press(test, t, interruptKey)
	t.prints("A;1", t.key)
	if err := t.handBack(); err != nil {
		test.Fatalf("handBack() error = %v, want the terminal handed back", err)
	}
}

// play has the user type and the shell answer. A step that starts with "<" is a
// marker of the shell, one with "|" is output, and any other is keys.
func (t *commandTerminal) play(test *testing.T, steps ...string) {
	test.Helper()
	for _, step := range steps {
		switch {
		case step == "<forged":
			t.prints("A;1", "guess")
		case strings.HasPrefix(step, "<"):
			t.prints(step[1:], t.key)
		case strings.HasPrefix(step, "|"):
			t.receive([]byte(step[1:]))
		default:
			press(test, t, step)
		}
	}
}

func TestTheTerminalGoesBackAtAPromptThatIsPastTheUserOnly(t *testing.T) {
	const clean, waiting, unknown = "<A;1", "<A;0", "<A;2"
	const running, outdated = BlockCommandRunning, BlockPromptOutdated
	cases := map[string]struct {
		phase terminalPhase
		steps []string
		want  HandBackBlock
	}{
		// At a prompt with nothing on its way.
		"half a line":                      {phaseIdle, []string{"ls"}, outdated},
		"half a line that was left":        {phaseIdle, []string{"ls", "\x03", clean}, NotBlocked},
		"a line that is left right now":    {phaseIdle, []string{"ls\x03"}, outdated},
		"a line":                           {phaseIdle, []string{"ls\r"}, running},
		"a line that runs":                 {phaseIdle, []string{"ls\r", "<S"}, running},
		"a line that ended":                {phaseIdle, []string{"ls\r", "<S", clean}, NotBlocked},
		"an empty line":                    {phaseIdle, []string{"\r", clean}, NotBlocked},
		"an empty line on its way":         {phaseIdle, []string{"\r"}, running},
		"a line without a command":         {phaseIdle, []string{"# note\r", clean}, outdated},
		"a line without a command, left":   {phaseIdle, []string{"# note\r", clean, "\x03", clean}, NotBlocked},
		"a prompt before the line":         {phaseIdle, []string{"\x07", "cat > f\r", clean}, outdated},
		"more prompts before the line":     {phaseIdle, []string{"\x07", "cat > f\r", clean, "\r", clean, "\r", clean}, outdated},
		"the line after those prompts":     {phaseIdle, []string{"\x07", "cat > f\r", clean, "\r", clean, "<S"}, running},
		"the end of that line, at last":    {phaseIdle, []string{"\x07", "cat > f\r", clean, "<S", clean}, NotBlocked},
		"two lines at once":                {phaseIdle, []string{"sleep 1\rcat > f\r", "<S", waiting}, BlockLineWaiting},
		"two lines, a slow network":        {phaseIdle, []string{"sleep 1\rcat > f\r", "<S", clean}, outdated},
		"the second of two lines":          {phaseIdle, []string{"sleep 1\rcat > f\r", "<S", waiting, "<S"}, running},
		"after the second of two lines":    {phaseIdle, []string{"sleep 1\rcat > f\r", "<S", waiting, "<S", clean}, NotBlocked},
		"a key bound to a program":         {phaseIdle, []string{"\x12", "\r", "\x03"}, running},
		"a line that ended the input":      {phaseIdle, []string{"ls\x0f"}, running},
		"the start of a command":           {phaseIdle, []string{"touch x &&\r", "|" + editorOff + editorOn + "> "}, running},
		"the start of a command, left":     {phaseIdle, []string{"touch x &&\r", "\x03", clean}, NotBlocked},
		"a marker of a program":            {phaseIdle, []string{"cat log\r", "<S", "<forged"}, running},
		"a line typed under a program":     {phaseIdle, []string{"cat\r", "<S", "one\r", "\x04", clean}, outdated},
		"what the program took, accounted": {phaseIdle, []string{"cat\r", "<S", "one\r", "\x04", clean, "\x03", clean, "\x03", clean}, NotBlocked},
		// While a command of the agent ends.
		"under a command of the agent":           {phaseRunning, []string{"yes"}, running},
		"stopping a command of the agent":        {phaseRunning, []string{"\x03", clean}, NotBlocked},
		"a password for a command of the agent":  {phaseRunning, []string{"pw\r", clean}, outdated},
		"the empty line after that":              {phaseRunning, []string{"pw\r", clean, "\r", clean}, outdated},
		"Ctrl+D for a command of the agent":      {phaseRunning, []string{"\x04", clean}, outdated},
		"the empty line after that, on its way":  {phaseRunning, []string{"pw\r", clean, "\r"}, running},
		"Ctrl+C after that":                      {phaseRunning, []string{"pw\r", clean, "\x03", clean}, NotBlocked},
		"a line ahead of a command of the agent": {phaseRunning, []string{"cat > f\r", waiting}, BlockLineWaiting},
		"half a line ahead":                      {phaseRunning, []string{"cat > f", clean}, outdated},
		"a line that was still on its way":       {phaseRunning, []string{"cat > f\r", clean, "<S"}, running},
		"the end of that line":                   {phaseRunning, []string{"cat > f\r", clean, "<S", clean}, NotBlocked},
		"empty lines ahead of a line":            {phaseRunning, []string{"\r", "\r", "cat > f\r", clean, clean, clean}, outdated},
		"a prompt too many":                      {phaseRunning, []string{"\r", "\r", "cat > f\r", clean, clean, clean, clean}, outdated},
		"half a line left after a line":          {phaseRunning, []string{"pw\r", "ab\x03", clean, clean, clean}, NotBlocked},
		"many empty lines, then Ctrl+C":          {phaseRunning, []string{"pw\r", "\r\r\r\r\r\r", "\x03", clean, clean}, NotBlocked},
		"an empty line too early":                {phaseRunning, []string{"\r", "cat > f\r", clean, "\r", clean}, outdated},
		"the start of a command ahead":           {phaseRunning, []string{"touch x &&\r", clean, "|$ touch x &&\r\n> "}, outdated},
		"an empty line in that command":          {phaseRunning, []string{"touch x &&\r", clean, "\r"}, running},
		"before the prompt after a command":      {phaseSettling, []string{"\x04", waiting}, BlockLineWaiting},
		"a dirty prompt before a first line":     {phaseSettling, []string{"k", waiting}, BlockLineWaiting},
		// When the shell cannot tell.
		"the hooks were changed":                {phaseIdle, []string{"PS0=x\r", "<S", unknown}, BlockPromptUnknown},
		"the prompt after that":                 {phaseIdle, []string{"PS0=x\r", "<S", unknown, "\r", clean}, NotBlocked},
		"a prompt that says nothing":            {phaseIdle, []string{"ls\r", "<A"}, BlockPromptUnknown},
		"another shell in place of this one":    {phaseIdle, []string{"exec bash\r", "|" + editorOff, "<S", "|" + editorOn + "$ "}, BlockOtherPrompt},
		"the same, by a command of the agent":   {phaseRunning, []string{"|" + editorOn + "$ ", "k"}, BlockOtherPrompt},
		"a shell without its prompt hook":       {phaseIdle, []string{"PROMPT_COMMAND=\r", "<S", "ls\r", "<S"}, BlockOtherPrompt},
		"the shell after another one":           {phaseIdle, []string{"bash\r", "<S", "|" + editorOn, "exit\r", clean, "\x03", clean}, NotBlocked},
		"a program after another shell":         {phaseIdle, []string{"bash\r", "<S", "|" + editorOn, clean, "ls\r", "<S"}, running},
		"after the prompt of another shell":     {phaseIdle, []string{"bash\r", "<S", "|" + editorOn, clean, "\r"}, running},
		"a line that no key ended":              {phaseIdle, []string{"<S", unknown}, BlockPromptUnknown},
		"no line since a clean prompt":          {phaseIdle, []string{"ls\r", "<S", clean, "\x03", unknown}, NotBlocked},
		"a session without the integration":     {phaseUnavailable, []string{"ls\r"}, NotBlocked},
		"a line of a shell that answers a call": {phaseIdle, []string{"x\r", "<R", clean}, outdated},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			terminal, _ := agentTerminal(tc.phase)
			terminal.run = newCommandRun("id", "one", "ls")
			terminal.play(t, tc.steps...)
			if tc.want == NotBlocked {
				terminal.expectHandedBack(t)
				return
			}
			terminal.expectBlocked(t, tc.want)
		})
	}
}

// A program can take any number of lines. The user is not to press Ctrl+C once for
// each of them.
func TestAFewCtrlCAreEnoughAfterALongProgram(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.play(t, "vim\r", "<S", strings.Repeat("word\r", 500), "<A;1")
	for range maxPendingLines {
		terminal.expectBlocked(t, BlockPromptOutdated)
		terminal.play(t, "\x03", "<A;1")
	}
	terminal.expectHandedBack(t)
}

// The other prompt can come in pieces, and one from before the line is no news.
func TestAnotherPromptIsFoundInPiecesAfterTheLineOnly(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.play(t, "ls\r", "<S", "|"+editorOn[:4], "<A;1", "ls\r", "<S", "|"+editorOn[4:])
	terminal.expectBlocked(t, BlockCommandRunning)
	terminal.play(t, "<A;1", "|"+editorOn, "exec zsh\r", "<S")
	for _, char := range []byte(editorOn) {
		terminal.expectBlocked(t, BlockCommandRunning)
		terminal.receive([]byte{char})
	}
	terminal.expectBlocked(t, BlockOtherPrompt)
}

// f64: the line reaches the shell after the prompt that Pegasus saw. The agent is
// out from then on, at whatever step its command is.
func TestALineThatStartsAfterTheHandBackKeepsTheAgentOut(t *testing.T) {
	for name, tc := range map[string]struct {
		until func(*commandTerminal)
		typed string
	}{
		"before a command":        {func(*commandTerminal) {}, ""},
		"with nothing typed yet":  {func(terminal *commandTerminal) { beginCommand(t, terminal) }, ""},
		"with the command called": {func(terminal *commandTerminal) { beginCommand(t, terminal); terminal.typeOutbox() }, triggerKeys},
	} {
		t.Run(name, func(t *testing.T) {
			terminal, shell := agentTerminal(phaseIdle)
			tc.until(terminal)
			terminal.receive([]byte("hidden"))
			terminal.prints("S", terminal.key)
			terminal.receive([]byte(" output"))
			terminal.typeOutbox()
			if terminal.expectBlocked(t, BlockCommandRunning); shell.Typed() != tc.typed || terminal.hiding {
				t.Errorf("typed %q with the output hidden: %v; want %q", shell.Typed(), terminal.hiding, tc.typed)
			}
			if terminal.run != nil && !errors.Is(terminal.startOf(terminal.run), ErrUserInControl) {
				t.Errorf("startOf() error = %v, want ErrUserInControl", terminal.startOf(terminal.run))
			}
			press(t, terminal, "mine")
			if !strings.HasSuffix(shell.Typed(), "mine") {
				t.Errorf("typed %q, want the keys of the user to get through", shell.Typed())
			}
			if _, err := terminal.begin(t.Context(), "one", "ls"); !errors.Is(err, ErrUserInControl) {
				t.Errorf("begin() error = %v, want ErrUserInControl", err)
			}
		})
	}
}

// The keys that wait for the shell to read a command go to the line instead.
func TestTheKeysHeldForACommandGoToTheLineThatStarted(t *testing.T) {
	terminal, shell := agentTerminal(phaseIdle)
	beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.play(t, "k")
	if shell.Typed() != triggerKeys {
		t.Fatalf("typed %q, want the key held", shell.Typed())
	}
	terminal.play(t, "<S")
	terminal.typeOutbox()
	if want := triggerKeys + "k"; shell.Typed() != want {
		t.Errorf("typed %q, want %q", shell.Typed(), want)
	}
}

// In a session of the user nobody takes control, and the command is dropped too.
func TestALineThatStartsDropsACommandWithoutAControl(t *testing.T) {
	terminal, shell := agentTerminal(phaseIdle)
	terminal.control = nil
	run := beginCommand(t, terminal)
	terminal.play(t, "<S")
	terminal.typeOutbox()
	if err := terminal.startOf(run); !errors.Is(err, ErrCommandNotStarted) || shell.Typed() != "" {
		t.Errorf("startOf() error = %v after %q, want ErrCommandNotStarted and nothing typed", err, shell.Typed())
	}
}

func TestAShellThatReadsTheCommandStartsNoLineOfTheUser(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.play(t, "<R", "<S")
	terminal.prints("C", run.id)
	if !run.hasStarted() || terminal.control.isUser() {
		t.Error("the command was dropped after the shell asked for it")
	}
}

func TestAShellThatNeverAskedIsBusyAndNotOutdated(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.play(t, "k", "<A;1")
	terminal.expectBlocked(t, BlockPromptOutdated)
	terminal.handBackAfterCtrlC(t)
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	if err := terminal.startOf(run); !errors.Is(err, ErrCommandNotStarted) {
		t.Errorf("startOf() error = %v, want ErrCommandNotStarted", err)
	}
	terminal.play(t, "k")
	terminal.expectBlocked(t, BlockCommandRunning)
}

// The shell gets to the keys of the agent after the line of the user. Its next
// prompt accounts for those keys and not for another line.
func TestAShellThatAsksTooLateGetsNoCommand(t *testing.T) {
	terminal, shell := agentTerminal(phaseIdle)
	beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.play(t, "<S", "cat > f\r", "<R")
	terminal.typeOutbox()
	if want := triggerKeys + "cat > f\r" + abortPayload; shell.Typed() != want {
		t.Errorf("typed %q, want %q", shell.Typed(), want)
	}
	terminal.play(t, "<A;1")
	terminal.expectBlocked(t, BlockPromptOutdated)
}

// All that the user typed before the keys of the agent was taken before them.
func TestAShellThatAsksIsPastTheUser(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.play(t, "\r", "\r", "<A;1", "<A;1", "\x03", "<A;1", "\x03", "\x03")
	if err := terminal.handBack(); err != nil {
		t.Fatal(err)
	}
	run := beginCommand(t, terminal)
	terminal.typeOutbox()
	terminal.play(t, "<A;1") // one for both Ctrl+C, which came together
	if isClosed(run.ended) || terminal.phase != phaseSending {
		t.Error("the command was given up at the prompt of an empty line")
	}
	terminal.play(t, "<R")
	terminal.typeOutbox()
	terminal.prints("C", run.id)
	terminal.prints("D;0", run.id)
	terminal.play(t, "cat > f\r", "<A;1", "\x03", "<A;1")
	terminal.expectHandedBack(t)
}

func TestAPromptIsCleanForTheAgentWhileTheUserTypedNothing(t *testing.T) {
	for _, marker := range []string{"A;0", "A;1", "A;2", "A"} {
		terminal, _ := agentTerminal(phaseIdle)
		run := beginCommand(t, terminal)
		terminal.typeOutbox()
		terminal.prints("R", terminal.key)
		terminal.prints("C", run.id)
		terminal.prints("D;0", run.id)
		terminal.prints(marker, terminal.key)
		if terminal.phase != phaseIdle || !isClosed(run.ended) {
			t.Errorf("phase = %d after %s, want the terminal free", terminal.phase, marker)
		}
	}
}

// A key that is on its way to the server comes before what follows the hand-back.
func TestTheHandBackWaitsForAKeyThatIsBeingTyped(t *testing.T) {
	terminal, _ := agentTerminal(phaseIdle)
	terminal.control.take()
	terminal.typing.Lock()
	handedBack := make(chan error, 1)
	go func() { handedBack <- terminal.handBack() }()
	select {
	case err := <-handedBack:
		t.Errorf("handBack() = %v while a key is being typed, want it to wait", err)
	case <-time.After(20 * time.Millisecond):
	}
	terminal.typing.Unlock()
	if err := <-handedBack; err != nil || terminal.control.isUser() {
		t.Errorf("handBack() error = %v, want the terminal handed back", err)
	}
}

func TestABlockIsOnlyToldToAUserWithAnAgent(t *testing.T) {
	control := newTerminalControl(func(ControlState) {})
	control.noteBlock(BlockCommandRunning)
	if got := control.current().Blocked; got != NotBlocked {
		t.Errorf("block = %q while the agent has the terminal, want none", got)
	}
	control.take()
	control.noteBlock(BlockCommandRunning)
	if err := control.giveBack(); err != nil || control.current().Blocked != NotBlocked {
		t.Errorf("control = %+v, %v after the hand-back; want no block", control.current(), err)
	}
	control.take()
	control.noteBlock(BlockCommandRunning)
	control.abandon()
	control.noteBlock(BlockLineWaiting)
	if got := control.current().Blocked; got != NotBlocked {
		t.Errorf("block = %q without an agent, want none", got)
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
	types := func(keys string) {
		if err := live.typeAsUser([]byte(keys)); err != nil {
			t.Fatal(err)
		}
	}
	marker := func(kind string) {
		live.relayChunk(observer, []byte("\x1b]133;"+kind+";aid="+terminal.key+"\x07"))
	}
	marker("A;1")
	types("l")
	types("s\r")
	marker("S")
	marker("A;0")
	marker("A;1")
	types("k")
	want := "user prompt_outdated,user command_running,user line_waiting,user ,user prompt_outdated"
	if got := strings.Join(heard, ","); got != want {
		t.Errorf("heard %q, want %q", got, want)
	}
}

// FakeSilentObserver ignores everything.
type FakeSilentObserver struct{ Observer }

func (FakeSilentObserver) SessionOutput(_ context.Context, _ ID, _ []byte) {}
