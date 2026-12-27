package session

import (
	"errors"
	"fmt"
	"sync"
)

// Reasons to do with who controls a terminal that callers branch on with
// errors.Is.
var (
	// ErrUserInControl means that the user holds the terminal, and that nothing
	// was typed for the agent or will be.
	ErrUserInControl = errors.New("the user is in control of the terminal")
	// ErrHandedBack means that the user took the terminal after the call was made
	// and handed it back since. Nothing was typed: the command was meant for a
	// terminal that they may have changed.
	ErrHandedBack = errors.New("the user had the terminal since the call was made")
	// ErrNoAgentInSession means that there is nobody to hand the terminal back
	// to: the user does not share the session, or the agent has disconnected.
	ErrNoAgentInSession = errors.New("no agent works in the session")
)

// ControlState tells who controls the terminal of a session that an agent opened,
// or that the user shared with one. It is the payload of the event
// "session:control-changed".
//
//	agentSessions.OnControlChanged(func(changed session.ControlState) { emit("session:control-changed", changed) })
type ControlState struct {
	SessionID  ID         `json:"sessionId"`
	Controller Controller `json:"controller"`
	// AgentGone is set when the agent disconnected, or when the user stopped
	// sharing the session. The user is in control then, and cannot hand the
	// terminal back, until they share the session of theirs again.
	AgentGone bool `json:"agentGone"`
	// Blocked is why the user cannot hand the terminal back now, or empty.
	Blocked HandBackBlock `json:"blocked"`
}

// terminalControl is who controls the terminal of one session. It is nil when
// there are no agents, and then never in anybody's way.
//
// In a session with a commandTerminal it only changes under the mutex of that,
// which is also held to decide what is typed for the agent. So no key of the
// user can come between the look at who controls and the command.
type terminalControl struct {
	// announcing is held while listener runs, so that the last thing it is told
	// is how things are. It is taken before mutex.
	announcing sync.Mutex
	listener   func(ControlState)
	// waiting hears of the commands that may wait for input.
	waiting func(CommandWaiting)
	// notices is what all sessions of agents may notify the user of.
	notices *noticeBudget

	mutex sync.Mutex
	state ControlState
	// announced is what the listener was told last.
	announced ControlState
	handBacks int
	queries   cursorQueries
	// isNeverShared is set in a session of the user until they share it.
	isNeverShared bool
}

func newTerminalControl(listener func(ControlState)) *terminalControl {
	state := ControlState{Controller: ControllerAgent}
	return &terminalControl{listener: listener, state: state, announced: state}
}

// current returns the zero value without agents.
func (c *terminalControl) current() ControlState {
	if c == nil {
		return ControlState{}
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.state
}

// isUser tells whether the user took the terminal from an agent.
func (c *terminalControl) isUser() bool { return c.current().Controller == ControllerUser }

// take gives the terminal to the user and tells whether the agent had it.
func (c *terminalControl) take() (wasAgents bool) {
	return c.change(func(state *ControlState) { state.Controller = ControllerUser })
}

// abandon is take for an agent that will not come back.
func (c *terminalControl) abandon() (wasAgents bool) {
	return c.change(func(state *ControlState) {
		*state = ControlState{SessionID: state.SessionID, Controller: ControllerUser, AgentGone: true}
	})
}

// giveBack does nothing when the agent already has the terminal.
func (c *terminalControl) giveBack() error {
	c.change(func(state *ControlState) {
		if !state.AgentGone {
			if state.Controller == ControllerUser {
				c.handBacks++
			}
			state.Controller, state.Blocked = ControllerAgent, NotBlocked
		}
	})
	if state := c.current(); c == nil || state.AgentGone {
		return fmt.Errorf("hand back session %q: %w", state.SessionID, ErrNoAgentInSession)
	}
	return nil
}

// noteBlock is only news to a user who can hand the terminal back.
func (c *terminalControl) noteBlock(block HandBackBlock) {
	c.change(func(state *ControlState) {
		if state.Controller == ControllerUser && !state.AgentGone {
			state.Blocked = block
		}
	})
}

func (c *terminalControl) handBacksSoFar() int {
	if c == nil {
		return 0
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.handBacks
}

// endForAgent calls end only if the agent has the terminal. The user cannot take
// it in between.
func (c *terminalControl) endForAgent(end func()) (isEnded bool) {
	if c == nil {
		return false
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.state.Controller != ControllerAgent {
		return false
	}
	end()
	return true
}

func (c *terminalControl) change(apply func(state *ControlState)) (wasAgents bool) {
	if c == nil {
		return false
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	before := c.state.Controller
	apply(&c.state)
	return before == ControllerAgent
}

// announce tells the listener about a change nobody told it yet. No other lock
// may be held.
func (c *terminalControl) announce() {
	if c == nil {
		return
	}
	c.announcing.Lock()
	defer c.announcing.Unlock()
	c.mutex.Lock()
	state, isChanged := c.state, c.state != c.announced
	c.announced = state
	c.mutex.Unlock()
	if isChanged {
		c.listener(state)
	}
}

// isTyped tells whether keys come from the user, and not from the terminal
// emulator by itself.
func (c *terminalControl) isTyped(keys []byte) bool {
	if c == nil {
		return len(keys) > 0 && !terminalReply.Match(keys)
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.queries.isTyped(keys)
}

// noteShown takes in what the terminal emulator is about to draw, and answer.
func (c *terminalControl) noteShown(output []byte) {
	if c == nil {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.queries.note(output)
}

// useControl is called before the session starts.
func (l *liveSession) useControl(control *terminalControl) {
	if control == nil {
		return
	}
	control.state.SessionID, control.announced.SessionID = l.id, l.id
	l.control = control
	if l.terminal != nil {
		l.terminal.control = control
		l.terminal.watching.announce, l.terminal.watching.notices = control.waiting, control.notices
	}
}

// typeAsUser passes on what came from the terminal emulator of the user. The
// first key takes the terminal from the agent, before it is typed.
func (l *liveSession) typeAsUser(keys []byte) error {
	defer l.control.announce()
	if l.terminal != nil {
		return l.terminal.typeAsUser(keys)
	}
	if l.control.isTyped(keys) {
		l.control.take()
	}
	_, err := l.shell.Write(keys)
	return err
}

// closeForAgent refuses while the user has the terminal, decided at the moment the
// session starts to end.
func (l *liveSession) closeForAgent() error {
	if !l.control.endForAgent(l.cancel) {
		return ErrUserInControl
	}
	l.close()
	return nil
}

func (l *liveSession) handBack() error {
	defer l.control.announce()
	if l.terminal != nil {
		return l.terminal.handBack()
	}
	return l.control.giveBack()
}

// leaveToUser tells the interface, and whoever waits for the terminal, before it
// waits for what is being typed: a server that hangs can keep that for minutes.
func (l *liveSession) leaveToUser() {
	if l.terminal == nil {
		l.control.abandon()
		l.control.announce()
		return
	}
	l.terminal.leaveToUser()
	l.control.announce()
	l.terminal.awaitTyped()
}
