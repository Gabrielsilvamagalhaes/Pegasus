package session

import (
	"slices"
	"testing"
	"time"
)

func TestTheLineThatInputsMakeTogether(t *testing.T) {
	for name, tc := range map[string]struct {
		inputs []AgentInput
		want   AgentLine
	}{
		"nothing":              {nil, AgentLine{}},
		"two halves":           {[]AgentInput{{Text: "su"}, {Text: "do id"}}, AgentLine{Text: "sudo id"}},
		"a line that ended":    {[]AgentInput{{Text: "ls"}, {Text: "x", Keys: "enter"}, {Text: "y"}}, AgentLine{Text: "y"}},
		"one that was dropped": {[]AgentInput{{Text: "ls", Keys: "up ctrl+c"}}, AgentLine{}},
		"the end of the input": {[]AgentInput{{Text: "sud", Keys: "ctrl+d"}}, AgentLine{Text: "sud", IsEdited: true}},
		"a line that goes on":  {[]AgentInput{{Text: `sud\\`, Keys: "enter"}, {Text: "o id"}}, AgentLine{Text: "sudo id"}},
		"one that may go on":   {[]AgentInput{{Text: `\sud`, Keys: "left enter"}}, AgentLine{Text: `\sud`, IsEdited: true}},
		"one dropped then":     {[]AgentInput{{Text: `sud\`, Keys: "enter ctrl+c"}}, AgentLine{}},
		"keys that change it":  {[]AgentInput{{Text: "su", Keys: "tab"}}, AgentLine{Text: "su", IsEdited: true}},
		"keys after the end":   {[]AgentInput{{Text: "su", Keys: "enter up"}}, AgentLine{IsEdited: true}},
		"Escape":               {[]AgentInput{{Text: "su", Keys: "escape"}}, AgentLine{Text: "su", IsEdited: true}},
	} {
		line := AgentLine{}
		for _, input := range tc.inputs {
			line.note(input)
		}
		if line != tc.want {
			t.Errorf("%s: line = %+v, want %+v", name, line, tc.want)
		}
	}
}

func TestEnterAfterKeysThatChangeTheLine(t *testing.T) {
	edited := AgentLine{IsEdited: true}
	for _, tc := range []struct {
		input AgentInput
		line  AgentLine
		want  bool
	}{
		{AgentInput{Keys: "up enter"}, AgentLine{}, true}, {AgentInput{Text: "su", Keys: "Tab Enter"}, AgentLine{}, true},
		{AgentInput{Text: "x", Keys: "enter"}, edited, true}, {AgentInput{Keys: "left enter"}, edited, true},
		{AgentInput{Keys: "enter"}, edited, false}, {AgentInput{Keys: "enter up"}, edited, false}, {AgentInput{Keys: "up"}, edited, false},
		{AgentInput{Text: "ls", Keys: "enter"}, AgentLine{Text: "x"}, false}, {AgentInput{Text: "ls"}, edited, false},
		{AgentInput{Keys: "enter up enter"}, AgentLine{}, true}, {AgentInput{Keys: "enter enter"}, edited, false}, {AgentInput{Text: "x", Keys: "ctrl+c enter"}, edited, false},
	} {
		if got := tc.input.EntersEdited(tc.line); got != tc.want {
			t.Errorf("%+v.EntersEdited(%+v) = %t, want %t", tc.input, tc.line, got, tc.want)
		}
	}
}

// Enter alone counts too: only the screen tells what it hands over.
func TestEnterThatHandsOverAnEditedLine(t *testing.T) {
	edited := AgentLine{IsEdited: true}
	for _, tc := range []struct {
		input AgentInput
		line  AgentLine
		want  bool
	}{
		{AgentInput{Keys: "enter"}, edited, true}, {AgentInput{Text: "x", Keys: "enter"}, edited, true}, {AgentInput{Keys: "down enter"}, AgentLine{}, true},
		{AgentInput{Keys: "enter ctrl+d enter"}, AgentLine{}, true}, {AgentInput{Text: "x", Keys: "enter"}, AgentLine{Text: "y"}, false},
		{AgentInput{Text: "x", Keys: "tab"}, edited, false}, {AgentInput{Keys: "ctrl+c enter"}, edited, false},
	} {
		if got := tc.input.HandsOverEdited(tc.line); got != tc.want {
			t.Errorf("%+v.HandsOverEdited(%+v) = %t, want %t", tc.input, tc.line, got, tc.want)
		}
	}
}

// FakeInputObserver counts what it hears.
type FakeInputObserver struct{ left int }

func (f *FakeInputObserver) InputLeftToShell() { f.left++ }

// enters types a line for an observer of its own.
func (a *askingTerminal) enters(t *testing.T, input AgentInput) *FakeInputObserver {
	t.Helper()
	observer := &FakeInputObserver{}
	if _, err := a.typeInput(WithInputObserver(t.Context(), observer), "one", input, a.look(t)); err != nil {
		t.Fatal(err)
	}
	return observer
}

func (a *askingTerminal) endsCommand() {
	a.prints("D;0", a.run.id)
	a.prints("A;1", a.key)
}

func expectLeft(t *testing.T, observers []*FakeInputObserver, want ...int) {
	t.Helper()
	got := []int{}
	for _, observer := range observers {
		got = append(got, observer.left)
	}
	if !slices.Equal(got, want) {
		t.Errorf("the shell got %v of the inputs, want %v", got, want)
	}
}

// Issue #21: the shell runs what the program did not read, which is the end of all that
// was typed.
func TestAnInputThatTheShellTookIsTold(t *testing.T) {
	asking := newAskingTerminal(t)
	observers := []*FakeInputObserver{asking.enters(t, yes), asking.enters(t, AgentInput{Text: "half"}), asking.enters(t, yes), asking.enters(t, yes)}
	if view := asking.look(t); view.line != (AgentLine{}) {
		t.Errorf("line = %+v after Enter, want none", view.line)
	}
	asking.prints("S", asking.key) // not of the shell: the command runs
	asking.endsCommand()
	asking.reportEndings()
	expectLeft(t, observers, 0, 0, 0, 0)
	asking.prints("S", asking.key)
	asking.reportEndings()
	expectLeft(t, observers, 0, 0, 0, 1)
	if !asking.control.isUser() {
		t.Error("the agent still has the terminal")
	}
	asking.prints("A;0", asking.key)
	asking.prints("S", asking.key)
	asking.reportEndings()
	expectLeft(t, observers, 0, 0, 1, 1)
	press(t, asking.commandTerminal, "ls\r")
	asking.prints("A;1", asking.key)
	asking.prints("S", asking.key)
	asking.reportEndings()
	expectLeft(t, observers, 0, 0, 1, 1)
}

// A shell that asks for the next command is past them.
func TestAnInputOfAnEarlierCommandIsNotTold(t *testing.T) {
	asking := newAskingTerminal(t)
	observer := asking.enters(t, yes)
	asking.endsCommand()
	asking.startsCommand(t)
	asking.endsCommand()
	asking.prints("S", asking.key)
	asking.reportEndings()
	expectLeft(t, []*FakeInputObserver{observer}, 0)
}

func TestAnInputWithoutAnObserverIsLeftQuietly(t *testing.T) {
	asking := newAskingTerminal(t)
	if err := asking.types(t.Context(), yes, asking.look(t)); err != nil {
		t.Fatal(err)
	}
	asking.endsCommand()
	asking.prints("S", asking.key)
	asking.reportEndings()
	if !asking.control.isUser() {
		t.Error("the agent still has the terminal")
	}
}

// Both can be left when sudo ended early and an input followed: the last is the input.
func TestAnInputIsLeftBeforeAPassword(t *testing.T) {
	desk := newSudoDesk(t, asIs)
	desk.runApproved(t)
	desk.output(desk.sudoPrompt)
	desk.typesPassword(t)
	desk.awaitDelivered(t)
	desk.output("\r\n")
	seen, err := desk.seeInputScreen(t.Context(), "one")
	if err != nil {
		t.Fatal(err)
	}
	observer := &FakeInputObserver{}
	if _, err := desk.typeInput(WithInputObserver(t.Context(), observer), "one", yes, seen); err != nil {
		t.Fatal(err)
	}
	report := desk.ends(t)
	desk.prints("S", desk.key)
	time.Sleep(time.Millisecond)
	desk.reportEndings()
	if again, _ := desk.lastReport(t.Context(), "one", 0); observer.left != 1 || report.State != CommandCompleted || again.State != CommandCompleted {
		t.Errorf("the shell got the input %d times and the report is %+v, want once and nothing about the password", observer.left, again)
	}
}
