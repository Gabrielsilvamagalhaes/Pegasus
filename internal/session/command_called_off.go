package session

import "strings"

// takeOutbox returns what is typed next. A command whose call ended meanwhile
// is taken out of it: the panic button of issue #17 cancels the calls, and
// nothing of theirs may be typed after that. It runs under the typing lock, so
// this is the last look before the keys leave.
func (t *commandTerminal) takeOutbox() string {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.run != nil && t.run.isCalledOff() {
		t.dropCommand()
	}
	keys := strings.Builder{}
	for _, waiting := range t.outbox {
		keys.WriteString(waiting.keys)
	}
	t.outbox = nil
	return keys.String()
}

// dropCommand keeps a command that is on its way from the shell, as far as it
// was not typed yet. It is the one way back for a call that was cancelled and
// for a user who took the terminal over (issues #17 and #19). It runs under the
// mutex.
//
// A queued command becomes the empty one, which brings the shell back to its
// prompt. A queued trigger is left out, and the terminal is free again.
func (t *commandTerminal) dropCommand() {
	if t.phase != phaseSending {
		return
	}
	isTyped := !t.takeBack()
	switch {
	case isTyped:
		t.run.withdrawn = !t.run.sent
	case t.run.sent:
		t.run.sent, t.run.withdrawn = false, true
		t.typeSoon(abortPayload)
	default:
		// The shell never heard of the command.
		t.endRun(t.run, 0, false)
		t.enter(phaseIdle)
		t.stopHiding()
		t.releaseHeld()
	}
}
