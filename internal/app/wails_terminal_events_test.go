package app

import (
	"slices"
	"testing"
)

func TestWailsTerminalEventsUseRegisteredNames(t *testing.T) {
	var names []string
	events := wailsTerminalEvents{emit: func(name string, _ ...any) bool {
		names = append(names, name)
		return false
	}}
	events.outputProduced(TerminalOutput{})
	events.sessionEnded(TerminalEnded{})
	if want := []string{"terminal:output", "terminal:ended"}; !slices.Equal(names, want) {
		t.Errorf("emitted %v, want %v", names, want)
	}
}
