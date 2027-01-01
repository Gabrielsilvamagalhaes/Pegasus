package session

import (
	"context"
	"slices"
)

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
// take back what the user took. Only openInTabOfUser calls it for a tab that no agent
// had until then. It fails with a *HandBackError while the terminal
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

// ReturnTo is HandBack for a user who approved a command of owner while they were in
// control: their approval is the gesture. RunCommand with the context it returns types
// that command, unless the user takes the terminal again first. It fails as HandBack
// does, and as Find.
//
//	ctx, err := agentSessions.ReturnTo(ctx, owner, id)
//	report, err := agentSessions.RunCommand(ctx, owner, id, approved)
func (a *AgentSessions) ReturnTo(ctx context.Context, owner OwnerID, id ID) (context.Context, error) {
	if _, err := a.Find(ctx, owner, id); err != nil {
		return ctx, err
	}
	if err := a.HandBack(id); err != nil {
		return ctx, err
	}
	found, err := a.Find(ctx, owner, id)
	return WithHandBacks(ctx, found.HandBacks), err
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

// controlOf fails for a session that ended meanwhile. To say that the user controls it
// would tell the agent that they took it.
func (a *AgentSessions) controlOf(id ID) (controller Controller, handBacks int, err error) {
	live, err := a.registry.sessions.find(id)
	if err != nil {
		return "", 0, err
	}
	// First: a hand-back after this makes a call outdated, and never too new.
	handBacks = live.control.handBacksSoFar()
	if live.control.current().Controller != ControllerAgent {
		return ControllerUser, handBacks, nil
	}
	return ControllerAgent, handBacks, nil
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
