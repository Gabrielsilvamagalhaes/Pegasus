package session

// This file is what the change of hands does to a commandTerminal. Whether a
// command, or the integration, is typed is decided under the same mutex, and
// what was decided and not typed yet can be taken back, because the keys of the
// user wait for the lock that typing holds.

// yieldToUser stops all that Pegasus does in the terminal for the agent. What
// the shell already waits for is answered with nothing, which only brings it
// back to its prompt. It runs under the mutex, right after the user took over.
func (t *commandTerminal) yieldToUser() {
	t.turn = &recording{}
	t.yieldCommand()
	t.yieldLoad()
	t.enter(t.phase) // wakes the calls that wait for the prompt
}

func (t *commandTerminal) yieldCommand() {
	run := t.run
	if run == nil || isClosed(run.ended) {
		return
	}
	run.seize()
	t.dropCommand()
}

func (t *commandTerminal) yieldLoad() {
	const reason = "the user took control first"
	if t.phase == phaseOpening {
		t.giveUp(reason)
	}
	if t.phase != phaseLoading {
		return
	}
	isTyped := !t.takeBack()
	switch {
	case isTyped:
		t.load.isAbandoned = true
	case t.load.isAnswered:
		t.typeSoon(undoScript())
		t.giveUp(reason)
	default:
		t.load = loadProgress{}
		t.stopHiding()
		t.giveUp(reason)
	}
}

// handBack lets the agent type again, and read what the terminal showed since
// the user took over.
func (t *commandTerminal) handBack() error {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	return t.control.giveBack()
}

// leaveToUser is for an agent that disconnected.
func (t *commandTerminal) leaveToUser() {
	t.typing.Lock()
	defer t.typing.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.control.abandon() {
		t.yieldToUser()
	}
}

// recordTurn keeps what the terminal shows from the first key of the user on.
// After they hand it back, a command of the agent that still runs records its
// own output again.
func (t *commandTerminal) recordTurn(shown []byte) []byte {
	if t.turn != nil && (t.control.isUser() || t.phase != phaseRunning) {
		t.turn.raw = append(t.turn.raw, shown...)
	}
	return shown
}

// readableTurn returns nil while the user is in control: nothing of what they
// do leaves before they say so.
func (t *commandTerminal) readableTurn() *recording {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.control.isUser() {
		return nil
	}
	return t.turn
}
