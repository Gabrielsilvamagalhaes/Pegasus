package session

import "bytes"

// takeOutbox returns what is typed next. A command whose call ended meanwhile
// is taken out of it: the panic button of issue #17 cancels the calls, and
// nothing of theirs may be typed after that. It runs under the typing lock, so
// this is the last look before the keys leave.
func (t *commandTerminal) takeOutbox() []byte {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.run != nil && t.run.isCalledOff() && t.phase == phaseSending {
		t.dropCalledOff()
	}
	keys := t.outbox
	t.outbox = nil
	return keys
}

// dropCalledOff runs under the mutex. A queued command becomes the empty one,
// which brings the shell back to its prompt. A queued trigger is left out, and
// the terminal is the user's again.
func (t *commandTerminal) dropCalledOff() {
	if t.run.sent {
		command := []byte(commandPayload(t.run.id, t.run.command))
		if bytes.Contains(t.outbox, command) {
			t.outbox = bytes.Replace(t.outbox, command, []byte(abortPayload), 1)
			t.run.sent = false
		}
		return
	}
	if !bytes.Contains(t.outbox, []byte(triggerKeys)) {
		return
	}
	t.outbox = bytes.Replace(t.outbox, []byte(triggerKeys), nil, 1)
	t.run.end(0, false)
	t.enter(phaseIdle)
	t.stopHiding()
	t.releaseHeld()
}
