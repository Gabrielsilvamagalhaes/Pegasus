package session

import (
	"context"
	"slices"
)

// The keys that change a line that is being typed, or put another in its place, in ways
// that its text does not tell.
var editingKeys = []string{"tab", "backspace", "up", "down", "left", "right"}

// The keys that hand a line over, or drop it.
var lineEndKeys = []string{enterName, interruptName, "ctrl+d"}

// AgentLine is what an agent typed into a command and did not end with Enter yet. The
// next input goes on with it.
//
//	line := view.Line.Text + input.Text
type AgentLine struct {
	Text string
	// IsEdited is set when keys changed it, so that only the screen shows what it is.
	IsEdited bool
}

// note takes in what was typed.
func (l *AgentLine) note(input AgentInput) {
	l.Text += input.Text
	for _, name := range input.KeyNames() {
		switch {
		case slices.Contains(lineEndKeys, name):
			*l = AgentLine{}
		case slices.Contains(editingKeys, name):
			l.IsEdited = true
		}
	}
}

// EntersEdited tells whether Enter would end a line that nobody saw as it is by then:
// it was changed by keys, and Enter does not come alone.
//
//	session.AgentInput{Keys: "up enter"}.EntersEdited(session.AgentLine{}) // true
func (i AgentInput) EntersEdited(line AgentLine) bool {
	names := i.KeyNames()
	enter := slices.Index(names, enterName)
	if enter < 0 || i.Text == "" && enter == 0 {
		return false
	}
	return line.IsEdited || slices.ContainsFunc(names[:enter], func(name string) bool { return slices.Contains(editingKeys, name) })
}

// InputObserver hears what became of an input after it was typed.
//
//	typed, err := agentSessions.TypeInput(session.WithInputObserver(ctx, entry), owner, id, input, view)
type InputObserver interface {
	// InputLeftToShell means that the command ended without reading the input, and that
	// the shell took it for a line of its own and ran it (issue #21). It may write to a
	// disk.
	InputLeftToShell()
}

type inputObserverKey struct{}

// WithInputObserver has observer hear about the input that TypeInput types with this
// ctx, also after the call returned.
//
//	ctx = session.WithInputObserver(ctx, entry)
func WithInputObserver(ctx context.Context, observer InputObserver) context.Context {
	return context.WithValue(ctx, inputObserverKey{}, observer)
}

// noteAgentInput runs under the mutex, right before the keys leave. Only a line that has
// ended can start something in the shell.
func (t *commandTerminal) noteAgentInput(ctx context.Context, input AgentInput) {
	t.run.line.note(input)
	if !slices.Contains(input.KeyNames(), enterName) {
		return
	}
	observer, _ := ctx.Value(inputObserverKey{}).(InputObserver)
	t.enteredInputs = append(t.enteredInputs, observer)
}

// noteLeftLine is for a line that the shell takes and the user did not type: Pegasus
// typed it for the last command of the agent, which ended without reading it. It is the
// last input that ended a line, or else the sudo password. It runs under the mutex, before
// noteLineStart gives the terminal to the user.
func (t *commandTerminal) noteLeftLine() {
	isWaiting := t.phase == phaseIdle || t.phase == phaseBusy || t.phase == phaseSending && !t.run.isAsked
	if !isWaiting || !t.lines.arePast() {
		return
	}
	if last := len(t.enteredInputs) - 1; last >= 0 {
		t.leftInputs = append(t.leftInputs, t.enteredInputs[last])
		t.enteredInputs = t.enteredInputs[:last]
		t.wake()
		return
	}
	if t.delivery.run != nil {
		t.misdirectPassword()
	}
}

// forgetTypedLines is for a shell that is past everything typed for the last command.
func (t *commandTerminal) forgetTypedLines() { t.enteredInputs, t.delivery.run = nil, nil }

// reportLeftInputs runs without a lock held.
func (t *commandTerminal) reportLeftInputs() {
	t.mutex.Lock()
	left := t.leftInputs
	t.leftInputs = nil
	t.mutex.Unlock()
	for _, observer := range left {
		if observer != nil {
			observer.InputLeftToShell()
		}
	}
}
