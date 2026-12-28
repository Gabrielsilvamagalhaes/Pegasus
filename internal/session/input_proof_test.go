package session

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

// What the server says while sudo runs a command in a terminal of its own, or in the one
// of the session, and while it still asks.
const (
	rawTerminal    = settingsMark + "\n-isig -icanon -echo;\n"
	sudoLeads      = processesMark + "\n 90 90 100 1000 bash -bash\n100 100 100 0 sudo sudo apt upgrade\n"
	commandInOther = rawTerminal + sudoLeads + terminalsMark + "\n 90 80 pts/0\n100 90 pts/0\n101 100 pts/1\n102 101 pts/1\n103 1 ?\n"
	commandInSame  = rawTerminal + sudoLeads + terminalsMark + "\n 90 80 pts/0\n100 90 pts/0\n101 100 pts/0\n102 101 pts/1\n"
)

func TestSudoThatRunsItsCommandInAnotherTerminal(t *testing.T) {
	for name, tc := range map[string]struct {
		answer string
		want   bool
	}{
		"in another":             {commandInOther, true},
		"in the same":            {commandInSame, false},
		"no child yet":           {strings.Replace(commandInOther, "101 100 pts/1\n", "", 1), false},
		"a child without one":    {strings.Replace(commandInOther, "101 100 pts/1", "101 100 ?", 1), false},
		"not in front":           {strings.Replace(commandInOther, "100 100 100 0", "100 100 90 0", 1), false},
		"without root":           {strings.Replace(commandInOther, "100 100 100 0", "100 100 100 1000", 1), false},
		"another program":        {strings.ReplaceAll(commandInOther, "sudo sudo", "ssh ssh"), false},
		"its terminal is hidden": {strings.Replace(commandInOther, "100 90 pts/0\n", "", 1), false},
		"no list":                {rawTerminal + sudoLeads, false},
	} {
		if got := echoInAnswer(tc.answer); got.isRelayed != tc.want || !got.isKnown || got.isOn || got.hasLines {
			t.Errorf("%s: echo = %+v, want isRelayed %t of a raw terminal", name, got, tc.want)
		}
	}
}

func TestWhatNeedsAProof(t *testing.T) {
	text, keys := AgentInput{Text: "y", Keys: "enter"}, AgentInput{Keys: "down enter"}
	for name, tc := range map[string]struct {
		echo      terminalEcho
		input     AgentInput
		isEditing bool
		want      echoVerdict
		wantErr   error
	}{
		"text under sudo":            {terminalEcho{isKnown: true, isRelayed: true}, text, false, echoToProve, nil},
		"keys under sudo":            {terminalEcho{isKnown: true, isRelayed: true}, keys, false, echoShown, nil},
		"a shell under sudo":         {terminalEcho{isKnown: true, isRelayed: true}, text, true, echoShown, nil},
		"a shell in the shell":       {terminalEcho{isKnown: true}, text, true, echoShown, nil},
		"a menu":                     {terminalEcho{isKnown: true}, text, false, echoRefused, ErrSecretAsked},
		"a password in a shell":      {terminalEcho{isKnown: true, hasLines: true}, text, true, echoRefused, ErrSecretAsked},
		"a password, sudo in front":  {terminalEcho{isKnown: true, hasLines: true, isRelayed: true}, text, false, echoRefused, ErrSecretAsked},
		"a server that tells nought": {terminalEcho{isRelayed: true}, text, true, echoRefused, ErrEchoUnknown},
	} {
		if got, err := tc.echo.judge(tc.input, tc.isEditing); got != tc.want || !errors.Is(err, tc.wantErr) {
			t.Errorf("%s: judge() = %d, %v; want %d, %v", name, got, err, tc.want, tc.wantErr)
		}
	}
}

// answers is the program under sudo: it reacts once to what was typed.
func (a *askingTerminal) answers(typed string, react func()) {
	for !strings.HasSuffix(a.shell.Typed(), typed) {
		time.Sleep(time.Millisecond)
	}
	react()
}

func newRelayedTerminal(t *testing.T) *askingTerminal {
	t.Helper()
	asking := newAskingTerminal(t)
	asking.server.says(commandInOther)
	return asking
}

func TestTheRestFollowsTheFirstLetterOnceThatIsShown(t *testing.T) {
	for _, tc := range []struct {
		question string
		input    AgentInput
		first    string
		typed    string
	}{
		{question, yes, "y", "y\r"}, {question, AgentInput{Text: "ção", Keys: "enter"}, "ç", "ção\r"}, {question, AgentInput{Text: "y"}, "y", "y"},
		{"Go on?\r\n", yes, "y", "y\r"},
	} {
		synctest.Test(t, func(t *testing.T) {
			asking := newRelayedTerminal(t)
			asking.shows("\r\n" + tc.question)
			seen := asking.look(t)
			go asking.answers(tc.first, func() { asking.shows(tc.first) })
			if err := asking.types(t.Context(), tc.input, seen); err != nil {
				t.Errorf("%q: error = %v, want it typed", tc.typed, err)
			}
			asking.expectTyped(t, tc.typed)
		})
	}
}

// The letter counts as shown only where the cursor was, and with the cursor right after it:
// a program can draw the same line and wait somewhere else.
func TestTheEchoOfALetterIsWhereTheCursorWas(t *testing.T) {
	run := &commandRun{}
	asked := inputScreen{run: run, lines: "Menu\nGo on? ", column: 7}
	below := inputScreen{run: run, lines: "Go on?", column: 0}
	for name, tc := range map[string]struct {
		before, now inputScreen
		want        bool
	}{
		"right after it":        {asked, inputScreen{run: run, lines: "Menu\nGo on? y", column: 8}, true},
		"on an empty line":      {below, inputScreen{run: run, lines: "Go on?\ny", column: 1}, true},
		"the cursor stays":      {asked, inputScreen{run: run, lines: "Menu\nGo on? y", column: 7}, false},
		"the cursor goes on":    {asked, inputScreen{run: run, lines: "Menu\nGo on? y", column: 9}, false},
		"the cursor goes back":  {asked, inputScreen{run: run, lines: "Menu\nGo on? y", column: 0}, false},
		"stays on an empty one": {below, inputScreen{run: run, lines: "Go on?\ny", column: 0}, false},
		"behind the text":       {below, inputScreen{run: run, lines: "Go on?y", column: 1}, false},
		"another command":       {asked, inputScreen{run: &commandRun{}, lines: "Menu\nGo on? y", column: 8}, false},
	} {
		if got := tc.now.isEchoOf(tc.before, "y"); got != tc.want {
			t.Errorf("%s: isEchoOf() = %t, want %t", name, got, tc.want)
		}
	}
}

func expectFirstKey(t *testing.T, err error, want FirstKeyError) {
	t.Helper()
	if first := (*FirstKeyError)(nil); !errors.As(err, &first) || *first != want {
		t.Errorf("error = %v, want %+v", err, want)
	}
}

// Issue #21: a program that reads one key acts on it and ends, which is no reason to say
// that nothing was typed.
func TestAProgramThatEndsOnTheFirstKeyGotIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newRelayedTerminal(t)
		seen := asking.look(t)
		go asking.answers("q", func() { asking.prints("D;0", asking.run.id) })
		expectFirstKey(t, asking.types(t.Context(), AgentInput{Text: "quit", Keys: "enter"}, seen), FirstKeyError{Key: "q"})
		asking.expectTyped(t, "q")
	})
}

// Issue #21: a password asked for in a command of sudo. The terminal says nothing of it.
func TestAProgramUnderSudoThatHidesTheAnswerGetsOneLetterAndNoLine(t *testing.T) {
	for name, react := range map[string]func(*askingTerminal){
		"nothing is shown":       func(*askingTerminal) {},
		"another sign":           func(a *askingTerminal) { a.shows("*") },
		"another question":       func(a *askingTerminal) { a.shows("\r\nPassword: ") },
		"the letter on its own":  func(a *askingTerminal) { a.shows("\r\ny") },
		"the letter and more":    func(a *askingTerminal) { a.shows("y!") },
		"the line starts to run": func(a *askingTerminal) { a.shows("\ry") },
	} {
		synctest.Test(t, func(t *testing.T) {
			asking := newRelayedTerminal(t)
			seen := asking.look(t)
			go asking.answers("y", func() { react(asking) })
			err := asking.types(t.Context(), yes, seen)
			expectFirstKey(t, err, FirstKeyError{Key: "y", IsErased: true})
			asking.expectTyped(t, "y"+eraseLineKey)
			if line := asking.look(t).line; line != (AgentLine{Text: "y", IsEdited: true}) {
				t.Errorf("%s: line = %+v, want it kept: a program can ignore Ctrl+U", name, line)
			}
		})
	}
}

func TestTheUserComesBetweenTheFirstLetterAndTheRest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newRelayedTerminal(t)
		seen := asking.look(t)
		go asking.answers("y", func() { press(t, asking.commandTerminal, "k"); asking.shows("yk") })
		expectFirstKey(t, asking.types(t.Context(), yes, seen), FirstKeyError{Key: "y"})
		asking.expectTyped(t, "yk")
	})
}

// The first letter of a call that was stopped is taken back all the same.
func TestACallThatEndsAfterTheFirstLetterLeavesNoneBehind(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		asking := newRelayedTerminal(t)
		ctx, stop := context.WithCancel(t.Context())
		seen := asking.look(t)
		go asking.answers("y", stop)
		expectFirstKey(t, asking.types(ctx, yes, seen), FirstKeyError{Key: "y", IsErased: true})
		asking.expectTyped(t, "y"+eraseLineKey)
	})
}

// A line editor ends without a trace on the screen, and a program that hides follows.
func TestTheEndOfALineEditorEndsTheApproval(t *testing.T) {
	asking := newAskingTerminal(t)
	asking.server.says(menuRuns)
	asking.shows("\r\n" + editorOn + "nested$ ")
	seen := asking.look(t)
	if !seen.isEditing {
		t.Fatal("the line editor is not noticed")
	}
	asking.shows(editorOff[:4])
	asking.shows(editorOff[4:])
	if err := asking.types(t.Context(), yes, seen); !errors.Is(err, ErrScreenChanged) {
		t.Errorf("error = %v, want ErrScreenChanged", err)
	}
	asking.shows(editorOn)
	if err := asking.types(t.Context(), yes, seen); err != nil {
		t.Errorf("error = %v, want it typed into the editor", err)
	}
	asking.expectTyped(t, "y\r")
}
