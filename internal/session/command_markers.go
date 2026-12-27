package session

import (
	"fmt"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// receive takes output of the shell in and returns what the user is shown, in
// memory of its own.
func (t *commandTerminal) receive(chunk []byte) []byte {
	shown, run, turn := t.take(chunk)
	if run != nil {
		t.readOutput(run)
	}
	if turn != nil {
		t.digest(&turn.recording, func() {})
	}
	return shown
}

func (t *commandTerminal) take(chunk []byte) (shown []byte, run *commandRun, turn *userTurn) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastOutput = time.Now()
	if t.phase == phaseOpening {
		t.screen.note(chunk)
		t.wake()
	}
	shown = t.recordTurn(t.late)
	t.late = nil
	for _, piece := range t.parser.Parse(chunk) {
		shown = append(shown, t.recordTurn(t.draw(piece))...)
	}
	return shown, t.run, t.turn
}

// draw returns what the user sees of a piece of output.
func (t *commandTerminal) draw(piece osc133.Piece) []byte {
	if piece.Marker != nil {
		if drawn, isOurs := t.obey(*piece.Marker); isOurs {
			return drawn
		}
	}
	return t.show(piece.Raw)
}

// show also records the output of the running command, up to where the user took
// the terminal: the agent does not read what they type. A marker that is not
// from the integration is output as any other.
func (t *commandTerminal) show(raw []byte) []byte {
	if t.phase == phaseRunning && !t.control.isUser() {
		t.run.raw = append(t.run.raw, raw...)
	}
	if t.phase == phaseBusy && t.ahead.pending {
		t.ahead.noteOutput(raw)
	}
	if !t.hiding {
		return raw
	}
	t.hidden = append(t.hidden, raw...)
	t.noteTaken()
	if t.phase == phaseUnavailable {
		return t.endLoadEcho()
	}
	if len(t.hidden) <= maxHidden {
		return nil
	}
	shown := withoutTraces(t.hidden)
	t.hiding, t.hidden = false, nil
	return shown
}

// obey acts on a marker of the integration and returns what to draw in its
// place. Only the shell knows the IDs, so output cannot forge one: a marker
// without the right ID, or at the wrong time, is not ours.
func (t *commandTerminal) obey(marker osc133.Marker) (drawn []byte, isOurs bool) {
	switch {
	case marker.Kind == osc133.InputWanted && marker.ID == t.loadID && !t.load.isAnswered:
		t.giveScript()
		return nil, true
	case marker.ID == t.key:
		return t.obeyShell(marker)
	case t.run != nil && marker.ID == t.run.id:
		return t.obeyCommand(marker)
	default:
		return nil, false
	}
}

// obeyShell acts on the markers that belong to no command.
func (t *commandTerminal) obeyShell(marker osc133.Marker) (drawn []byte, isOurs bool) {
	switch marker.Kind {
	case osc133.InputWanted:
		t.giveCommand()
	case osc133.PromptLines:
		t.promptLines = min(marker.Number, maxPromptLines)
	case osc133.LoadRefused:
		drawn = t.refuseLoad()
	case osc133.PromptStart:
		drawn = t.reachPrompt()
	default:
		return nil, false
	}
	return drawn, true
}

// obeyCommand acts on the two markers of a command, once each.
func (t *commandTerminal) obeyCommand(marker osc133.Marker) (drawn []byte, isOurs bool) {
	switch {
	case marker.Kind == osc133.OutputStart && t.run.sent && !t.run.hasStarted():
		return t.startOutput(), true
	case marker.Kind == osc133.CommandEnd && t.phase == phaseRunning && marker.HasNumber:
		t.run.end(marker.Number, true)
		t.enter(phaseSettling)
		return nil, true
	default:
		return nil, false
	}
}

// giveCommand answers a shell that waits for a command. When nobody wants one
// anymore, an empty one brings the shell back to its prompt.
func (t *commandTerminal) giveCommand() {
	if t.phase != phaseSending || t.run.sent || t.run.withdrawn {
		t.typeSoon(abortPayload)
		return
	}
	t.run.sent = true
	t.typeForAgent(commandPayload(t.run.id, t.run.command))
}

func (t *commandTerminal) startOutput() []byte {
	t.enter(phaseRunning)
	close(t.run.started)
	t.releaseHeld()
	return t.replaceHidden(drawCommand(t.run.command))
}

func (t *commandTerminal) reachPrompt() []byte {
	if t.phase == phaseUnavailable {
		// Too late: what the user typed since then may start something.
		return nil
	}
	if t.run != nil && !isClosed(t.run.ended) {
		// The shell is free and never told how the command ended.
		t.run.end(0, false)
	}
	drawn := []byte(nil)
	if t.hiding {
		drawn = t.replaceHidden(t.erasePrompt())
	}
	next := phaseIdle
	if t.ahead.pending {
		next = phaseBusy
	}
	t.ahead.notePrompt()
	t.enter(next)
	t.releaseHeld()
	return drawn
}

// maxPromptLines is more than any prompt has, whatever the shell says.
const maxPromptLines = 10

// erasePrompt clears the prompt that Pegasus typed at, because the shell shows
// it again.
func (t *commandTerminal) erasePrompt() string {
	up := ""
	if t.promptLines > 0 {
		up = fmt.Sprintf("\x1b[%dA", t.promptLines)
	}
	return "\r" + up + "\x1b[J"
}
