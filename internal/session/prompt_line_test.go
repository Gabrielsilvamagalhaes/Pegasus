package session

import (
	"errors"
	"testing"
)

func TestALineIsEnteredOnlyAtAnEmptyPromptOfTheUser(t *testing.T) {
	const clean = "<A;1"
	cases := map[string]struct {
		phase   terminalPhase
		isAgent bool
		steps   []string
		isTyped bool
	}{
		"an empty prompt":           {phaseIdle, false, nil, true},
		"after a line that ended":   {phaseIdle, false, []string{"ls\r", "<S", clean}, true},
		"half a line":               {phaseIdle, false, []string{"ls"}, false},
		"a line that runs":          {phaseIdle, false, []string{"ls\r", "<S"}, false},
		"the terminal of the agent": {phaseIdle, true, nil, false},
		"a shell that starts":       {phaseOpening, false, nil, false},
		"no shell integration":      {phaseUnavailable, false, nil, false},
	}
	for name, tc := range cases {
		terminal, shell := agentTerminal(tc.phase)
		if !tc.isAgent {
			terminal.control.take()
		}
		terminal.play(t, tc.steps...)
		before := shell.Typed()
		err := terminal.enterAtPrompt("cd '/a'")
		if isTyped := shell.Typed() == before+"cd '/a'\r"; isTyped != tc.isTyped || errors.Is(err, ErrNotAtPrompt) == tc.isTyped {
			t.Errorf("%s: typed %q, error = %v; want typed: %t", name, shell.Typed(), err, tc.isTyped)
		}
		if tc.isAgent && terminal.control.isUser() {
			t.Errorf("%s: the user has it now, want it left with the agent", name)
		}
	}
}
