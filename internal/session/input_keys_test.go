package session

import (
	"errors"
	"strings"
	"testing"
)

func TestWhatAnInputTypes(t *testing.T) {
	for name, tc := range map[string]struct {
		input         AgentInput
		hasCursorKeys bool
		want          string
	}{
		"text alone":             {AgentInput{Text: "y"}, false, "y"},
		"text and Enter":         {AgentInput{Text: "ação ✓", Keys: "enter"}, false, "ação ✓\r"},
		"every arrow":            {AgentInput{Keys: "up down left right"}, false, "\x1b[A\x1b[B\x1b[D\x1b[C"},
		"arrows of a program":    {AgentInput{Keys: "up down left right enter"}, true, "\x1bOA\x1bOB\x1bOD\x1bOC\r"},
		"the others":             {AgentInput{Keys: "tab backspace ctrl+d ctrl+c escape"}, false, "\t\x7f\x04\x03\x1b"},
		"Home and End":           {AgentInput{Keys: "home end"}, false, "\x1b[H\x1b[F"},
		"those of a program":     {AgentInput{Keys: "home end"}, true, "\x1bOH\x1bOF"},
		"pages and Delete":       {AgentInput{Keys: "page_up page_down delete"}, true, "\x1b[5~\x1b[6~\x1b[3~"},
		"function keys":          {AgentInput{Keys: "f1 f4 f5 f6 f10"}, false, "\x1bOP\x1bOS\x1b[15~\x1b[17~\x1b[21~"},
		"capitals and blanks":    {AgentInput{Keys: "  Down\tENTER "}, false, "\x1b[B\r"},
		"text that hides":        {AgentInput{Text: "a\u202eb"}, false, "a\u202eb"},
		"a text like a sequence": {AgentInput{Text: "[A"}, false, "[A"},
	} {
		if err := tc.input.validate(); err != nil {
			t.Errorf("%s: validate() error = %v", name, err)
		}
		if got := tc.input.typed(tc.hasCursorKeys); got != tc.want {
			t.Errorf("%s: typed() = %q, want %q", name, got, tc.want)
		}
	}
}

func TestAnInputThatCannotBeTyped(t *testing.T) {
	for name, input := range map[string]AgentInput{
		"empty": {}, "blank keys": {Keys: "  "}, "a line end": {Text: "y\n"}, "a carriage return": {Text: "y\r"},
		"a tab": {Text: "\t"}, "Escape in the text": {Text: "\x1b[A"}, "Ctrl+C in the text": {Text: "\x03"},
		"Delete": {Text: "\x7f"}, "a control of eight bits": {Text: "\u009b31m"}, "NUL": {Text: "a\x00"},
		"no UTF-8": {Text: "\xff"}, "too long": {Text: strings.Repeat("x", MaxInputTextBytes+1)},
		"an unknown key": {Keys: "f11"}, "Ctrl+Z": {Keys: "ctrl+z"}, `Ctrl+\`: {Keys: `ctrl+\`}, "a sequence for a key": {Keys: "\x1b[A"},
		"keys in one word": {Keys: "downenter"}, "a key after Escape": {Keys: "escape enter"},
		"too many": {Keys: strings.Repeat("up ", MaxInputKeys+1)}, "known and unknown": {Text: "y", Keys: "enter hunter2"},
	} {
		err := input.validate()
		if !errors.Is(err, ErrInvalidInput) {
			t.Errorf("%s: validate() error = %v, want ErrInvalidInput", name, err)
			continue
		}
		if strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%s: the error quotes the input: %v", name, err)
		}
	}
}

func TestOnlyCtrlCAloneIsAnInterrupt(t *testing.T) {
	for input, want := range map[AgentInput]bool{
		{Keys: "ctrl+c"}: true, {Keys: " Ctrl+C "}: true, {Text: "y", Keys: "ctrl+c"}: false, {Text: " ", Keys: "ctrl+c"}: false,
		{Keys: "ctrl+c ctrl+c"}: false, {Keys: "ctrl+c enter"}: false, {Keys: "ctrl+d"}: false, {Text: "\x03"}: false,
		{Text: "ctrl+c"}: false, {}: false,
	} {
		if got := input.IsInterrupt(); got != want {
			t.Errorf("%+v.IsInterrupt() = %t, want %t", input, got, want)
		}
	}
}

func TestKeysAreKnownOnlyWhenAllAre(t *testing.T) {
	for keys, want := range map[string]bool{"enter": true, "": true, "up up": true, "hunter2": false, "enter hunter2": false} {
		if got := (AgentInput{Keys: keys}).HasKnownKeys(); got != want {
			t.Errorf("HasKnownKeys(%q) = %t, want %t", keys, got, want)
		}
	}
}

// The names the agent reads are the ones that work.
func TestEveryNameIsAKey(t *testing.T) {
	names := strings.Split(InputKeyNames, ", ")
	if len(names) != len(inputKeyBytes)+len(cursorLetters) {
		t.Errorf("%d names for %d keys", len(names), len(inputKeyBytes)+len(cursorLetters))
	}
	for _, name := range names {
		if err := (AgentInput{Keys: name}).validate(); err != nil {
			t.Errorf("%s: validate() error = %v", name, err)
		}
	}
}
