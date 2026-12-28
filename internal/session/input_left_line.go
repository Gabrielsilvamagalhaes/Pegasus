package session

// noteLeftLine is for a line that the shell takes and the user did not type: Pegasus
// typed it for the last command of the agent, which ended without reading it. It is the
// end of the last input, or else the sudo password. It runs under the mutex, before
// noteLineStart gives the terminal to the user.
func (t *commandTerminal) noteLeftLine() {
	isWaiting := t.phase == phaseIdle || t.phase == phaseBusy || t.phase == phaseSending && !t.run.isAsked
	if !isWaiting || !t.lines.arePast() {
		return
	}
	if t.delivery.run != nil {
		t.misdirectPassword()
	}
}
