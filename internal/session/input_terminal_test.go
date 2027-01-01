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

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

var yes = AgentInput{Text: "y", Keys: "enter"}

const question = "Continue? [y/N] "

// askingTerminal is the terminal of an agent whose command asks the question.
type askingTerminal struct {
	*commandTerminal
	shell  *sshtest.FakeShell
	server *FakeTerminalAsker
	// before is what was typed to get here.
	before string
}

func newAskingTerminal(t *testing.T) *askingTerminal {
	t.Helper()
	terminal, shell := agentTerminal(phaseIdle)
	asking := &askingTerminal{commandTerminal: terminal, shell: shell, server: newFakeTerminalAsker()}
	asking.server.answer, terminal.server = linesShown, asking.server
	asking.startsCommand(t)
	asking.shows(question)
	return asking
}

func (a *askingTerminal) startsCommand(t *testing.T) {
	t.Helper()
	run := beginCommand(t, a.commandTerminal)
	a.typeOutbox()
	a.prints("R", a.key)
	a.typeOutbox()
	a.prints("C", run.id)
	a.before = a.shell.Typed()
}

func (a *askingTerminal) shows(text string) { a.receive([]byte(text)) }

func (a *askingTerminal) look(t *testing.T) inputScreen {
	t.Helper()
	seen, err := a.seeInputScreen(t.Context(), "one")
	if err != nil {
		t.Fatalf("seeInputScreen() error = %v", err)
	}
	return seen
}

// types is what AgentSessions.TypeInput does in one terminal.
func (a *askingTerminal) types(ctx context.Context, input AgentInput, approved inputScreen) error {
	verdict, err := a.confirmInput(ctx, "one", input, approved)
	if err != nil {
		return err
	}
	_, err = a.typerFor(verdict)(ctx, "one", input, approved)
	return err
}

func (a *askingTerminal) expectTyped(t *testing.T, want string) {
	t.Helper()
	if got := strings.TrimPrefix(a.shell.Typed(), a.before); got != want {
		t.Errorf("typed %q, want %q", got, want)
	}
}

func TestAnInputReachesTheProgramThatAsked(t *testing.T) {
	asking := newAskingTerminal(t)
	seen := asking.look(t)
	if seen.lines != "rm x\n"+question {
		t.Errorf("lines = %q, want the command and the question", seen.lines)
	}
	if err := asking.types(t.Context(), yes, seen); err != nil {
		t.Fatalf("typeInput() error = %v", err)
	}
	asking.expectTyped(t, "y\r")
}

// Issue #21: each of these can come after the user approved, or while Pegasus looks
// whether the program hides what is typed.
func TestWhatHappensAfterTheApprovalKeepsTheInputBack(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*testing.T, *askingTerminal, context.CancelFunc)
		want   error
	}{
		"the program asks something else": {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) {
			a.shows("\r\nDelete everything? [y/N] ")
		}, ErrScreenChanged},
		"it asks the same again": {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.shows("\r\n" + question) }, ErrScreenChanged},
		"only the line ended":    {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.shows("\r\n") }, ErrScreenChanged},
		"only the cursor moved":  {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.shows("\r") }, ErrScreenChanged},
		"the command ended":      {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.prints("D;0", a.run.id) }, ErrNothingRunning},
		"the shell is at its prompt": {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) {
			a.prints("D;0", a.run.id)
			a.prints("A;1", a.key)
		}, ErrNothingRunning},
		"another command asks the same": {func(t *testing.T, a *askingTerminal, _ context.CancelFunc) {
			a.prints("D;0", a.run.id)
			a.prints("A;1", a.key)
			a.startsCommand(t)
			a.shows(question)
		}, ErrScreenChanged},
		"the user took over": {func(t *testing.T, a *askingTerminal, _ context.CancelFunc) {
			press(t, a.commandTerminal, "\x1b[A")
			a.before = a.shell.Typed()
		}, ErrUserInControl},
		"the agent left":        {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.leaveToUser() }, ErrUserInControl},
		"the agent was stopped": {func(_ *testing.T, _ *askingTerminal, stop context.CancelFunc) { stop() }, context.Canceled},
		"the session ended":     {func(_ *testing.T, a *askingTerminal, _ context.CancelFunc) { a.close() }, ErrUnknownSession},
	} {
		for _, isMeanwhile := range []bool{false, true} {
			t.Run(name, func(t *testing.T) {
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				asking := newAskingTerminal(t)
				seen := asking.look(t)
				if isMeanwhile {
					asking.server.meanwhile = func() { tc.change(t, asking, stop) }
				} else {
					tc.change(t, asking, stop)
				}
				if err := asking.types(ctx, yes, seen); !errors.Is(err, tc.want) {
					t.Errorf("error = %v, want %v (while the server is asked: %t)", err, tc.want, isMeanwhile)
				}
				asking.expectTyped(t, "")
			})
		}
	}
}

func TestAPromptOfSudoThatComesMeanwhileGetsNoInput(t *testing.T) {
	asking := newAskingTerminal(t)
	seen := asking.look(t)
	asking.server.meanwhile = func() { asking.shows(asking.sudoPrompt) }
	if err := asking.types(t.Context(), yes, seen); !errors.Is(err, ErrAnsweringSudo) {
		t.Errorf("error = %v, want ErrAnsweringSudo", err)
	}
	asking.expectTyped(t, "")
}

func TestAnInputFromBeforeAHandBackIsNotTyped(t *testing.T) {
	asking := newAskingTerminal(t)
	ctx, seen := WithHandBacks(t.Context(), 0), asking.look(t)
	asking.control.take()
	if err := asking.control.giveBack(); err != nil {
		t.Fatal(err)
	}
	if err := asking.types(ctx, yes, seen); !errors.Is(err, ErrHandedBack) {
		t.Errorf("error = %v, want ErrHandedBack", err)
	}
	asking.expectTyped(t, "")
}

func TestAProgramThatHidesTheAnswerGetsNone(t *testing.T) {
	asking := newAskingTerminal(t)
	seen := asking.look(t)
	asking.server.says(linesHidden)
	if err := asking.types(t.Context(), yes, seen); !errors.Is(err, ErrSecretAsked) {
		t.Errorf("error = %v, want ErrSecretAsked", err)
	}
	asking.expectTyped(t, "")
}

// Issue #21: Enter was approved with [No] marked, and typed with [Yes].
func TestAnotherEntryThatIsMarkedEndsTheApproval(t *testing.T) {
	asking := newAskingTerminal(t)
	asking.server.says(menuRuns)
	asking.shows("\r\n\x1b[7m[No]\x1b[0m [Yes]")
	seen := asking.look(t)
	if !slices.Equal(seen.marked, []string{"[No]"}) {
		t.Errorf("marked = %q, want the first entry", seen.marked)
	}
	asking.shows("\r[No] \x1b[7m[Yes]\x1b[0m")
	now := asking.look(t)
	if now.lines != seen.lines || now.column != seen.column || now.total != seen.total {
		t.Fatalf("now = %+v, want the same text as in %+v", now, seen)
	}
	if err := asking.types(t.Context(), AgentInput{Keys: "enter"}, seen); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("error = %v, want ErrScreenChanged", err)
	}
	asking.expectTyped(t, "")
}

// A style nothing is drawn with, titles and questions to the terminal emulator change
// nothing one can see.
func TestOutputThatShowsNothingKeepsTheApproval(t *testing.T) {
	asking := newAskingTerminal(t)
	seen := asking.look(t)
	asking.server.meanwhile = func() { asking.shows("\x1b[1m\x1b]0;title\x07\x1b[6n") }
	if err := asking.types(t.Context(), yes, seen); err != nil {
		t.Fatalf("error = %v, want it typed", err)
	}
	asking.expectTyped(t, "y\r")
}

func TestArrowsHaveTheFormTheProgramChose(t *testing.T) {
	asking := newAskingTerminal(t)
	asking.server.says(menuRuns)
	asking.shows("\x1b[?1h\x1b=")
	if err := asking.types(t.Context(), AgentInput{Keys: "down enter"}, asking.look(t)); err != nil {
		t.Fatal(err)
	}
	asking.expectTyped(t, "\x1bOB\r")
	if err := asking.types(t.Context(), yes, asking.look(t)); !errors.Is(err, ErrSecretAsked) {
		t.Errorf("text for a menu: error = %v, want ErrSecretAsked", err)
	}
}

// The tail of the prompt is what sudo can draw for the letters of a password. Not even
// Ctrl+C is typed then: it would leave a password that is on its way to the shell.
func TestThePromptOfSudoTakesNoInput(t *testing.T) {
	for _, tail := range []string{"", "***"} {
		asking := newAskingTerminal(t)
		seen := asking.look(t)
		asking.shows("\r\n" + asking.sudoPrompt + tail)
		if _, err := asking.seeInputScreen(t.Context(), "one"); !errors.Is(err, ErrAnsweringSudo) {
			t.Errorf("seeInputScreen() error = %v, want ErrAnsweringSudo", err)
		}
		for _, input := range []AgentInput{yes, {Keys: "ctrl+c"}} {
			if err := asking.types(t.Context(), input, seen); !errors.Is(err, ErrAnsweringSudo) {
				t.Errorf("%+v: error = %v, want ErrAnsweringSudo", input, err)
			}
			// The last look has a guard of its own.
			if _, err := asking.typeInput(t.Context(), "one", input, seen); !errors.Is(err, ErrAnsweringSudo) {
				t.Errorf("%+v: typeInput() error = %v, want ErrAnsweringSudo", input, err)
			}
		}
		if asking.expectTyped(t, ""); asking.server.asked != 0 {
			t.Error("the server was asked about the echo for nothing")
		}
		asking.shows("\r\nSorry.\r\n")
		if err := asking.types(t.Context(), AgentInput{Keys: "ctrl+c"}, inputScreen{}); err != nil {
			t.Errorf("Ctrl+C after the prompt: error = %v, want it typed", err)
		}
		asking.expectTyped(t, "\x03")
	}
}

// Ctrl+C is not asked about, so all else about it is checked.
func TestCtrlCGoesOnlyToARunningCommandOfTheAgent(t *testing.T) {
	interrupt := AgentInput{Keys: "ctrl+c"}
	asking := newAskingTerminal(t)
	if err := asking.types(t.Context(), interrupt, inputScreen{}); err != nil {
		t.Fatal(err)
	}
	if err := asking.types(t.Context(), interrupt, inputScreen{}); !errors.Is(err, ErrInterruptedJustNow) {
		t.Errorf("a second one: error = %v, want ErrInterruptedJustNow", err)
	}
	asking.expectTyped(t, "\x03")
	for name, tc := range map[string]struct {
		change func(*askingTerminal)
		owner  OwnerID
		want   error
	}{
		"the command ended":         {func(a *askingTerminal) { a.prints("D;0", a.run.id) }, "one", ErrNothingRunning},
		"the user is in control":    {func(a *askingTerminal) { a.control.take() }, "one", ErrUserInControl},
		"it is of another client":   {func(*askingTerminal) {}, "two", ErrNothingRunning},
		"a session of the user":     {func(a *askingTerminal) { a.control = nil }, "one", ErrUserInControl},
		"no shell integration":      {func(a *askingTerminal) { a.phase = phaseUnavailable }, "one", ErrNoShellIntegration},
		"the shell is not told yet": {func(a *askingTerminal) { a.phase = phaseSending }, "one", ErrNothingRunning},
	} {
		asking := newAskingTerminal(t)
		tc.change(asking)
		for _, input := range []AgentInput{interrupt, yes} {
			if _, err := asking.typeInput(t.Context(), tc.owner, input, inputScreen{}); !errors.Is(err, tc.want) {
				t.Errorf("%s: error = %v, want %v", name, err, tc.want)
			}
		}
		asking.expectTyped(t, "")
	}
}

// The look before this one refuses all of these too. Each comes right after it.
func TestTheLastLookHasGuardsOfItsOwn(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*askingTerminal, *inputScreen, context.CancelFunc)
		want   error
	}{
		"another command with the same screen": {func(_ *askingTerminal, seen *inputScreen, _ context.CancelFunc) {
			seen.run = newCommandRun("id", "one", "rm x")
		}, ErrScreenChanged},
		"the command ended, and the phase is not told": {func(a *askingTerminal, _ *inputScreen, _ context.CancelFunc) {
			a.run.end(0, true)
		}, ErrNothingRunning},
		"the agent was stopped": {func(_ *askingTerminal, _ *inputScreen, stop context.CancelFunc) { stop() }, context.Canceled},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			asking := newAskingTerminal(t)
			seen := asking.look(t)
			tc.change(asking, &seen, stop)
			if run, err := asking.typeInputAt(ctx, "one", yes, seen); run != nil || !errors.Is(err, tc.want) {
				t.Errorf("typeInputAt() = %v, %v; want %v", run, err, tc.want)
			}
			asking.expectTyped(t, "")
		})
	}
}

// Ctrl+C has no screen to compare, so only these guards are left for it.
func TestCtrlCOfAStoppedAgentIsNotTyped(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	stop()
	asking := newAskingTerminal(t)
	if err := asking.types(ctx, AgentInput{Keys: "ctrl+c"}, inputScreen{}); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	asking.expectTyped(t, "")
}

// The keys of the user, and the sudo password, hold the same lock.
func TestAnInputWaitsForTheKeysBeingTyped(t *testing.T) {
	asking := newAskingTerminal(t)
	seen, typed := asking.look(t), make(chan error, 1)
	asking.typing.Lock()
	go func() {
		_, err := asking.typeInput(t.Context(), "one", yes, seen)
		typed <- err
	}()
	select {
	case err := <-typed:
		t.Errorf("typeInput() returned %v while something else is typed", err)
	case <-time.After(20 * time.Millisecond):
	}
	asking.expectTyped(t, "")
	asking.typing.Unlock()
	if err := <-typed; err != nil {
		t.Errorf("typeInput() error = %v", err)
	}
	asking.expectTyped(t, "y\r")
}

func TestEveryPartOfTheScreenCounts(t *testing.T) {
	seen := inputScreen{run: newCommandRun("id", "one", "rm x"), revision: 3, lines: "a", total: 7, column: 1, look: "0", isEditing: true}
	same := seen
	same.revision = 9
	if !same.isSame(seen) {
		t.Error("output that nobody sees is a change")
	}
	for name, change := range map[string]func(*inputScreen){
		"the command": func(s *inputScreen) { s.run = newCommandRun("id", "one", "rm x") }, "the text": func(s *inputScreen) { s.lines = "b" },
		"the number of lines": func(s *inputScreen) { s.total++ }, "the cursor": func(s *inputScreen) { s.column++ },
		"the look": func(s *inputScreen) { s.look = "1" }, "the line editor": func(s *inputScreen) { s.isEditing = false },
	} {
		other := seen
		if change(&other); other.isSame(seen) {
			t.Errorf("a change of %s goes unseen", name)
		}
	}
}

// A line like the ones before it moves them up, and all twelve read the same.
func TestTheSameLineOnceMoreEndsTheApproval(t *testing.T) {
	asking := newAskingTerminal(t)
	asking.shows(strings.Repeat("\r\nmore? ", 2*inputScreenLines))
	seen := asking.look(t)
	asking.shows("\r\nmore? ")
	if now := asking.look(t); now.lines != seen.lines {
		t.Fatalf("lines = %q, want them as they were", now.lines)
	}
	if err := asking.types(t.Context(), yes, seen); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("error = %v, want ErrScreenChanged", err)
	}
	asking.expectTyped(t, "")
}

func TestAnInputWithoutAnApprovedScreenIsNotTyped(t *testing.T) {
	asking := newAskingTerminal(t)
	if _, err := asking.typeInput(t.Context(), "one", yes, inputScreen{}); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("error = %v, want ErrScreenChanged", err)
	}
	asking.expectTyped(t, "")
}

// The key of the user, or the next question, comes at any moment around the input.
func TestAnInputAndWhatOutrunsItAtTheSameTime(t *testing.T) {
	for range 200 {
		asking := newAskingTerminal(t)
		seen, both, failure := asking.look(t), sync.WaitGroup{}, error(nil)
		both.Go(func() { failure = asking.types(t.Context(), yes, seen) })
		both.Go(func() { press(t, asking.commandTerminal, "k") })
		both.Wait()
		switch typed := strings.TrimPrefix(asking.shell.Typed(), asking.before); {
		case failure == nil && typed != "y\rk", failure != nil && (typed != "k" || !errors.Is(failure, ErrUserInControl)):
			t.Fatalf("typed %q with the error %v, want nothing of the agent after the key", typed, failure)
		}
		asking = newAskingTerminal(t)
		seen = asking.look(t)
		both.Go(func() { failure = asking.types(t.Context(), yes, seen) })
		both.Go(func() { asking.shows("\r\nDelete everything? ") })
		both.Wait()
		if typed := strings.TrimPrefix(asking.shell.Typed(), asking.before); (typed == "y\r") != (failure == nil) || failure != nil && !errors.Is(failure, ErrScreenChanged) {
			t.Fatalf("typed %q with the error %v", typed, failure)
		}
	}
}

func TestAProgramThatKeepsPrintingIsNotAskedAbout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newAskingTerminal(t)
		stop, stopped := make(chan struct{}), make(chan struct{})
		go func() {
			defer close(stopped)
			for {
				select {
				case <-time.After(100 * time.Millisecond):
					asking.shows(".")
				case <-stop:
					return
				}
			}
		}()
		started := time.Now()
		if _, err := asking.seeStillInputScreen(t.Context(), "one"); !errors.Is(err, ErrScreenChanged) {
			t.Errorf("error = %v, want ErrScreenChanged", err)
		}
		if took := time.Since(started); took < stillPatience || took > stillPatience+time.Second {
			t.Errorf("it took %s, want %s", took, stillPatience)
		}
		close(stop)
		<-stopped
		if _, err := asking.seeStillInputScreen(t.Context(), "one"); err != nil {
			t.Errorf("error = %v once the screen stands still", err)
		}
	})
}

func TestAnOutdatedScreenIsNoticed(t *testing.T) {
	for name, tc := range map[string]struct {
		change func(*testing.T, *askingTerminal)
		want   bool
	}{
		"another question":  {func(_ *testing.T, a *askingTerminal) { a.shows("x") }, true},
		"the end":           {func(_ *testing.T, a *askingTerminal) { a.prints("D;0", a.run.id) }, true},
		"a key of the user": {func(t *testing.T, a *askingTerminal) { press(t, a.commandTerminal, "k") }, true},
		"a closed session":  {func(_ *testing.T, a *askingTerminal) { a.close() }, true},
		"only colours":      {func(_ *testing.T, a *askingTerminal) { a.shows("\x1b[1m") }, false},
	} {
		t.Run(name, func(t *testing.T) {
			asking := newAskingTerminal(t)
			ctx, stop := context.WithTimeout(t.Context(), 5*time.Second)
			defer stop()
			seen, outdated := asking.look(t), make(chan bool, 1)
			go func() { outdated <- asking.awaitOtherScreen(ctx, "one", seen, nil) }()
			time.Sleep(5 * time.Millisecond)
			tc.change(t, asking)
			if !tc.want {
				time.Sleep(3 * changeSpacing)
				stop()
			}
			if got := <-outdated; got != tc.want {
				t.Errorf("awaitOtherScreen() = %t, want %t", got, tc.want)
			}
		})
	}
}

// Only the end of a long line is shown, and all of it counts.
func TestALongScreenIsCutAtItsStart(t *testing.T) {
	asking := newAskingTerminal(t)
	for range 20 {
		asking.shows("\r\nline")
	}
	if lines := asking.look(t).lines; strings.Count(lines, "\n") != inputScreenLines-1 {
		t.Errorf("lines = %q, want the last %d", lines, inputScreenLines)
	}
	asking.shows("\r\n" + strings.Repeat("a", 2*maxInputScreenBytes) + "Continue? ")
	seen := asking.look(t)
	if shown := seen.readable(); !strings.HasPrefix(shown, cutScreenMark+"a") || !strings.HasSuffix(shown, "Continue? ") || len(shown) != len(cutScreenMark)+maxInputScreenBytes {
		t.Errorf("%d bytes are shown, from %.10q", len(shown), shown)
	}
	asking.shows("\rb\x1b[" + "9000C")
	if asking.look(t).isSame(seen) {
		t.Error("a change in the part that is not shown goes unseen")
	}
}

// A program that takes commands could get a second sudo to run.
func TestNoSavedPasswordIsTypedAfterAnInput(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output("$ ")
	seen, err := desk.seeInputScreen(t.Context(), "one")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := desk.typeInput(t.Context(), "one", AgentInput{Text: "sudo rm x", Keys: "enter"}, seen); err != nil {
		t.Fatal(err)
	}
	desk.output("sudo rm x\r\n" + desk.sudoPrompt)
	desk.expectState(t, SudoNotApproved)
	desk.expectNoPassword(t)
	if desk.reads.Load() != 0 {
		t.Error("the saved password was read")
	}
}
