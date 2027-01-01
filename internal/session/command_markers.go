package session

import (
	"fmt"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/osc133"
)

// markedOutput is what the user is shown, and the marks of the shell in it.
type markedOutput struct {
	shown []byte
	marks []Mark
}

func (m *markedOutput) isEmpty() bool { return len(m.shown) == 0 && len(m.marks) == 0 }

// receiveMarked takes output of the shell in and returns what the user is shown, in
// memory of its own.
func (t *commandTerminal) receiveMarked(chunk []byte) markedOutput {
	output, run, turn := t.take(chunk)
	if run != nil {
		t.readOutput(run)
	}
	if turn != nil {
		t.digest(&turn.recording, func() {})
	}
	t.digest(&t.shown, func() {})
	t.noteFullScreen()
	return output
}

func (t *commandTerminal) take(chunk []byte) (output markedOutput, run *commandRun, turn *userTurn) {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.lastOutput = time.Now()
	if t.phase == phaseOpening {
		t.screen.note(chunk)
		t.wake()
	}
	output.shown = t.recordLate()
	for _, piece := range t.parser.Parse(chunk) {
		output.shown = append(output.shown, t.recordShown(t.draw(piece))...)
		// A marker can end the hiding, and what was hidden came before it.
		output.shown = append(output.shown, t.recordLate()...)
		t.placeMark(&output)
	}
	return output, t.run, t.turn
}

// placeMark puts the mark of the last marker behind what is shown so far.
func (t *commandTerminal) placeMark(output *markedOutput) {
	if t.noted == nil {
		return
	}
	t.noted.Offset = len(output.shown)
	output.marks, t.noted = append(output.marks, *t.noted), nil
}

// recordLate returns the output that turned out not to be for hiding.
func (t *commandTerminal) recordLate() []byte {
	late := t.recordShown(t.late)
	t.late = nil
	return late
}

// draw returns what the user sees of a piece of output.
func (t *commandTerminal) draw(piece osc133.Piece) []byte {
	if piece.Marker != nil {
		if drawn, isOurs := t.obey(*piece.Marker); isOurs {
			return drawn
		}
	}
	return t.showWatched(piece.Raw)
}

// show also records the output of the running command, up to where the user took
// the terminal: the agent does not read what they type. A marker that is not
// from the integration is output as any other.
func (t *commandTerminal) show(raw []byte) []byte {
	if t.phase == phaseRunning && !t.control.isUser() {
		t.recordOfRun(t.run.passwordLine.readable(raw))
		t.noteCommandOutput()
		t.run.redraws.noteOutput(t.run.lastOutput, t.shown.drawn.isDrawing.Load())
	}
	t.noteOtherPrompt(raw)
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
	case osc133.LineStart:
		t.noteLeftLine()
		t.noteLineStart()
	case osc133.LoadRefused:
		drawn = t.refuseLoad()
	case osc133.PromptStart:
		drawn = t.reachPrompt(marker)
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
		t.endRun(t.run, marker.Number, true)
		t.enter(phaseSettling)
		t.noted = &Mark{Kind: MarkCommandEnded, ExitCode: marker.Number, HasExitCode: true}
		return nil, true
	default:
		return nil, false
	}
}

// giveCommand answers a shell that waits for a command. When nobody wants one
// anymore, an empty one brings the shell back to its prompt.
//
// A shell that asks in time got the keys that announce the command, and so all
// that the user typed before them. One that asks late may still have lines of the
// user ahead, but its next prompt is not about any of them.
func (t *commandTerminal) giveCommand() {
	if t.phase != phaseSending || t.run.isAsked {
		t.lines.isTaken = true
		t.typeSoon(abortPayload)
		return
	}
	t.run.isAsked, t.lines = true, userLines{}
	t.forgetTypedLines()
	if t.run.withdrawn {
		t.typeSoon(abortPayload)
		return
	}
	t.run.sent = true
	t.typeForAgent(commandPayload(t.run.id, t.run.command))
}

func (t *commandTerminal) startOutput() []byte {
	t.enter(phaseRunning)
	t.noted = &Mark{Kind: MarkCommandStarted}
	close(t.run.started)
	t.shown.noteStart()
	t.run.lastOutput = t.watching.clock.Now()
	t.wake()
	t.releaseHeld()
	return t.replaceHidden(drawCommand(t.run.command))
}

func (t *commandTerminal) reachPrompt(marker osc133.Marker) []byte {
	if t.phase == phaseUnavailable {
		// Too late: what the user typed since then may start something.
		return nil
	}
	if t.phase == phaseSending && !t.run.isAsked {
		// The answer to an empty line of the user. The shell gets to the keys that
		// announce the command next.
		return nil
	}
	if t.run != nil && !isClosed(t.run.ended) {
		// The shell is free and never told how the command ended.
		t.endRun(t.run, 0, false)
	}
	drawn := []byte(nil)
	if t.hiding {
		drawn = t.replaceHidden(t.erasePrompt())
	}
	t.notePrompt(marker)
	mark := promptMark(marker)
	t.noted = &mark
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
