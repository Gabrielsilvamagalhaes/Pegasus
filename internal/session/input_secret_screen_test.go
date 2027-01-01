package session

import (
	"errors"
	"testing"
)

func TestWhatAFullScreenProgramAsksFor(t *testing.T) {
	key, letter, text := AgentInput{Keys: "down"}, AgentInput{Text: "q"}, AgentInput{Text: "hunter2"}
	const hides, edits = "\x1b[?25l", editorOn
	for name, tc := range map[string]struct {
		screen string
		// What is refused of a key, of one letter and of a text.
		key, letter, text bool
	}{
		"a dialog":               {"Password for ann\r\n\u2502        \u2502\x1b[2;3H", true, true, true},
		"a question in its line": {"Passphrase: ", true, true, true},
		"another question":       {"Delete a file with a password?\r\nName: ", false, false, false},
		"a list with the word":   {hides + "812 www password-store\r\n\r\n", false, false, true},
		"a pager at its sign":    {"the password is kept\r\n:", false, false, true},
		"a file in vim":          {edits + "password rules\x1b[1;5H", false, false, false},
		"a secret in a file":     {edits + "password: \r\nx\x1b[1;11H", false, false, true},
		"the last row of vim":    {edits + "a file\x1b[24;1HEnter encryption key: ", true, true, true},
	} {
		asking := newAskingTerminal(t)
		asking.shows(takesScreen + tc.screen)
		seen := asking.look(t)
		for _, want := range []struct {
			input     AgentInput
			isRefused bool
		}{{key, tc.key}, {letter, tc.letter}, {text, tc.text}} {
			if got := seen.asksForSecret(want.input); got != want.isRefused {
				t.Errorf("%s: asksForSecret(%+v) = %t, want %t", name, want.input, got, want.isRefused)
			}
		}
		asking.shown.drawn.turnOff()
	}
}

func TestOneLetterIsAKeyOnlyOnAFullScreen(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	asking.server.answer = menuShown
	quit := AgentInput{Text: "q"}
	if err := asking.types(t.Context(), quit, asking.look(t)); !errors.Is(err, ErrSecretAsked) {
		t.Errorf("error = %v at a line that hides what is typed, want ErrSecretAsked", err)
	}
	asking.shows(takesScreen + "\x1b[?25l" + "812 www nginx")
	for _, input := range []AgentInput{{Text: "qq"}, {Text: "q", Keys: "enter"}, {Text: "/"}} {
		if err := asking.types(t.Context(), input, asking.look(t)); !errors.Is(err, ErrSecretAsked) {
			t.Errorf("error = %v for %+v, want ErrSecretAsked", err, input)
		}
	}
	if err := asking.types(t.Context(), quit, asking.look(t)); err != nil {
		t.Errorf("error = %v on a full screen", err)
	}
	asking.expectTyped(t, "q")
}

func TestTheProofOfALetterOnAFullScreen(t *testing.T) {
	asking := newAskingTerminal(t)
	t.Cleanup(asking.shown.drawn.turnOff)
	asking.shows(takesScreen + "a file\x1b[1;1H")
	before := asking.look(t)
	asking.shows("\x1b[24;1H:")
	if shown := asking.look(t); !shown.isEchoOf(before, ":") || shown.isEchoOf(before, "w") {
		t.Error("the sign that vim shows in its last row proves nothing, or too much")
	}
	if line := asking.look(t).lastLine(); line != ":" {
		t.Errorf("lastLine() = %q, want what is left of the cursor", line)
	}
}
