package session

import "slices"

// OnControlChanged calls listener whenever a terminal of an agent changes hands
// from now on. What it is told last is how things are. No terminal waits for it.
//
//	agentSessions.OnControlChanged(func(changed session.ControlState) { showBanner(changed) })
func (a *AgentSessions) OnControlChanged(listener func(ControlState)) {
	lane := &newsLane[ControlState]{sessionOf: func(changed ControlState) ID { return changed.SessionID }, tell: listener}
	a.registry.sessions.addLane(lane)
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.controlListeners = append(a.controlListeners, lane)
}

// Controls returns who controls each live session that an agent opened, or that the
// user shared at some time, oldest first.
//
//	for _, control := range agentSessions.Controls() { showBanner(control) }
func (a *AgentSessions) Controls() []ControlState {
	controls := []ControlState{}
	for _, entry := range a.registry.List() {
		live, err := a.registry.sessions.find(entry.SessionID)
		if err == nil && live.control.isListed() {
			controls = append(controls, live.control.current())
		}
	}
	return controls
}

// HandBack returns the terminal of a session to the agent. It is for a gesture
// of the user in the interface alone: no tool may reach it, or the agent could
// take back what the user took. It fails with a *HandBackError while the terminal
// shows no clean prompt, with ErrUnknownSession, or with ErrNoAgentInSession when
// there is no agent to give the terminal to. sudo forgets the user before the agent
// types anything, see OnSudoPrompt for when it cannot.
//
//	err := agentSessions.HandBack(id)
func (a *AgentSessions) HandBack(id ID) error {
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return err
	}
	if live.terminal != nil {
		a.serveSudo(live.terminal, id)
	}
	return live.handBack()
}

func (a *AgentSessions) newControl() *terminalControl {
	control := newTerminalControl(a.announceControl)
	control.waiting, control.notices = a.announceWaiting, &a.notices
	return control
}

func (a *AgentSessions) announceControl(changed ControlState) {
	a.mutex.Lock()
	lanes := slices.Clone(a.controlListeners)
	a.mutex.Unlock()
	for _, lane := range lanes {
		lane.post(changed)
	}
}

// controlOf returns the user for a session that ended meanwhile: nobody types in it
// for the agent.
func (a *AgentSessions) controlOf(id ID) (controller Controller, handBacks int) {
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return ControllerUser, 0
	}
	// First: a hand-back after this makes a call outdated, and never too new.
	handBacks = live.control.handBacksSoFar()
	if live.control.current().Controller != ControllerAgent {
		return ControllerUser, handBacks
	}
	return ControllerAgent, handBacks
}

// leaveToUser gives the user the terminals that no client owns anymore.
func (a *AgentSessions) leaveToUser(ids []ID) {
	for _, id := range ids {
		if live, err := a.registry.sessions.find(id); err == nil {
			a.leaveLiveToUser(id, live)
		}
	}
}

// leaveLiveToUser waits for a Share in progress. One that came after the owner was
// dropped has given the session to a client anew, and that stands.
func (a *AgentSessions) leaveLiveToUser(id ID, live *liveSession) {
	live.sharing.Lock()
	defer live.sharing.Unlock()
	if !a.isOwned(id) {
		live.leaveToUser()
	}
}
