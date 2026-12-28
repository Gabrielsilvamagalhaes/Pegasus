package session

// This file is what sharing does to a session of the user. Such a session has a
// terminalControl from the start, in the state it has after an agent left: the user
// is in control and there is nobody to hand the terminal to.

// newUnsharedControl is for a session of the user.
func newUnsharedControl(control *terminalControl) *terminalControl {
	control.isNeverShared = true
	control.state = ControlState{Controller: ControllerUser, AgentGone: true}
	control.announced = control.state
	return control
}

// share gives the terminal an agent, and leaves it to the user.
func (c *terminalControl) share(block HandBackBlock) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.isNeverShared = false
	c.state = ControlState{SessionID: c.state.SessionID, Controller: ControllerUser, Blocked: block}
}

// hasAgent tells whether an agent may read the terminal, now or after a hand-back.
func (c *terminalControl) hasAgent() bool { return c != nil && !c.current().AgentGone }

// isListed leaves out the sessions that never had an agent.
func (c *terminalControl) isListed() bool {
	if c == nil {
		return false
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return !c.isNeverShared
}

func (l *liveSession) checkShare() error {
	if l.terminal == nil || l.control == nil {
		return &ShareError{ShareNoIntegration}
	}
	l.terminal.mutex.Lock()
	defer l.terminal.mutex.Unlock()
	return l.terminal.checkShare()
}

// isBusy tells whether a command runs, or is about to.
func (l *liveSession) isBusy() bool {
	if l.terminal == nil {
		return false
	}
	l.terminal.mutex.Lock()
	defer l.terminal.mutex.Unlock()
	block := l.terminal.handBackBlock()
	return block == BlockCommandRunning || block == BlockOtherPrompt || block == BlockLineWaiting
}

// share starts what the agent may read. What the terminal showed before stays out,
// also what it draws again: a new size makes a shell repeat the line that the user
// was typing, and a program its whole screen. So the agent sees nothing until the
// shell is at a clean prompt.
func (l *liveSession) share() error {
	if l.terminal == nil || l.control == nil {
		return &ShareError{ShareNoIntegration}
	}
	defer l.control.announce()
	return l.terminal.share()
}

// share begins as leaveToUser does. The agent that had the terminal until a moment
// ago may still have a command on its way: leaveToUser comes after this then, and
// leaves the new agent alone.
func (t *commandTerminal) share() error {
	t.shown.reading.Lock()
	defer t.shown.reading.Unlock()
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if err := t.checkShare(); err != nil {
		return err
	}
	t.control.take()
	t.yieldToUser()
	t.forgetAgent()
	t.shown.output = newShownOutput()
	t.turn = &userTurn{}
	isEmptyPrompt := t.phase == phaseIdle && t.handBackBlock() == NotBlocked
	t.isUnseen = !isEmptyPrompt || len(t.late) > 0
	t.control.share(t.handBackBlock())
	return nil
}

// checkShare runs under the mutex.
func (t *commandTerminal) checkShare() error {
	switch t.phase {
	case phaseUnavailable:
		return &ShareError{ShareNoIntegration}
	case phaseOpening, phaseLoading:
		return &ShareError{ShareNotReady}
	default:
		return nil
	}
}

// forgetAgent keeps everything of the agent that had the terminal from the next
// one, and from the same one if it gets the terminal again.
func (t *commandTerminal) forgetAgent() {
	t.turn, t.shown.raw = nil, nil
	t.delivery.ofShown, t.delivery.ofTurn = nil, nil
	if t.run != nil {
		t.run.owner = ""
	}
}

// leaveToUser is for an agent that disconnected, or that the user does not share the
// terminal with anymore. It never waits for what is being typed: a server that hangs
// would keep the agent in, here and in every tab after this one. What left Pegasus
// already may still arrive, and nothing follows it for the agent.
func (t *commandTerminal) leaveToUser() {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.control.abandon() {
		t.yieldToUser()
	}
	t.forgetAgent()
}
