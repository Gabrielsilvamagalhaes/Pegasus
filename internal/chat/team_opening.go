package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
)

// Why an agent cannot open another one, beside ErrTooManyAgents.
var (
	// ErrOpeningOff means that the user keeps that to themselves.
	ErrOpeningOff = errors.New("the user does not let agents open others")
	// ErrOpenedAgent means that it was itself opened by an agent. Without this, agents
	// could go on opening others that the user never asked for.
	ErrOpenedAgent = errors.New("an agent that was opened by another one opens none")
	// ErrAgentClosed means that the user closed the agent.
	ErrAgentClosed = errors.New("the user closed the agent")
)

// NewAgent is an agent that another one wants to open.
//
//	chat.NewAgent{Work: "Compare with web-prod-2", Message: "How long does /checkout take there?"}
type NewAgent struct {
	// Work is what the user sees of it, and the title of its chat. When it is empty the
	// message gives the title.
	Work string
	// Message is its first work.
	Message string
	// Engine is nil for the one of the user.
	Engine *Engine
}

// OpenedAgent is an agent that another one opened.
//
//	tellNumber(opened.Number)
type OpenedAgent struct {
	Number   AgentNumber
	Delivery Delivery
}

// CanOpen tells whether the agent can ever open others. The user can still have it off.
//
//	if colleague.CanOpen() { offerOpenAgent() }
func (c *Colleague) CanOpen() bool { return c.seat.openedBy == 0 }

// UserEngine returns what the user chose for every agent without an engine of its own.
//
//	model := colleague.UserEngine().Model
func (c *Colleague) UserEngine() Engine {
	c.team.mu.Lock()
	defer c.team.mu.Unlock()
	return c.team.engine
}

// Open adds an agent and gives it work, and returns at once. The user stays at the agent
// they look at. It waits for nothing the user does, as closing an agent waits for its
// calls.
//
//	opened, err := colleague.Open(chat.NewAgent{Work: "Compare", Message: "Which release has web-prod-2?"})
func (c *Colleague) Open(asked NewAgent) (OpenedAgent, error) {
	if err := checkLetter(asked.Message); err != nil {
		return OpenedAgent{}, err
	}
	if asked.Engine != nil {
		if err := asked.Engine.check(); err != nil {
			return OpenedAgent{}, err
		}
	}
	opened, err := c.team.openFor(c.seat, asked)
	if err == nil {
		c.team.onAgents()
		c.team.wake()
	}
	return opened, err
}

func (t *Team) openFor(from *seat, asked NewAgent) (OpenedAgent, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.mayOpen(from); err != nil {
		return OpenedAgent{}, err
	}
	s, err := t.addSeat()
	if err != nil {
		return OpenedAgent{}, err
	}
	s.openedBy = from.number
	s.have(asked.Engine)
	s.chats.open.summary.Title = titleOf(asked.Work)
	s.shown.Title = s.chats.open.summary.Title
	noteWritten(from, s, false)
	t.put(s, letter{from: from.number, chat: from.shown.ID, text: asked.Message, wantsAnswer: true})
	return OpenedAgent{Number: s.number, Delivery: t.delivery(s)}, nil
}

// mayOpen runs under mu.
func (t *Team) mayOpen(from *seat) error {
	switch {
	case from.openedBy != 0:
		return ErrOpenedAgent
	case !t.canOpen:
		return ErrOpeningOff
	case t.isHalted || t.seatOf(from.number) != from:
		return ErrAgentStopped
	default:
		return nil
	}
}

// have gives an agent that nobody knows yet an engine of its own, or none.
func (s *seat) have(own *Engine) {
	if own != nil {
		s.own, s.chats.engine = own, *own
	}
}

// addSeat runs under mu and adds an agent with nothing started.
func (t *Team) addSeat() (*seat, error) {
	if !t.isSeveral {
		return nil, ErrOneAgentOnly
	}
	number := t.freeNumber()
	if number == 0 {
		return nil, fmt.Errorf("%w: expected at most %d", ErrTooManyAgents, MaxAgents)
	}
	s := t.newSeat(number)
	t.sit(s)
	return s, nil
}

// sit runs under mu and gives the agent its place.
func (t *Team) sit(s *seat) {
	delete(t.closed, s.number)
	t.seats = append(t.seats, s)
	slices.SortFunc(t.seats, func(a, b *seat) int { return int(a.number - b.number) })
}

// freeNumber runs under mu and returns 0 when there is none. The number of an agent that
// the user can bring back goes last: messages to that one still name it.
func (t *Team) freeNumber() AgentNumber {
	var ofClosed AgentNumber
	for number := AgentNumber(1); number <= MaxAgents; number++ {
		if t.seatOf(number) != nil {
			continue
		}
		if _, isClosed := t.closed[number]; !isClosed {
			return number
		}
		if ofClosed == 0 {
			ofClosed = number
		}
	}
	return ofClosed
}

// SetOpening lets agents open others, or keeps that to the user. Each hears of it before
// its next answer.
//
//	team.SetOpening(false)
func (t *Team) SetOpening(canOpen bool) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.mu.Lock()
	isNews := t.canOpen != canOpen
	t.canOpen = canOpen
	all := slices.Clone(t.seats)
	t.mu.Unlock()
	if !isNews {
		return
	}
	for _, s := range all {
		s.chats.restartBeforeNext()
	}
	t.noteAgents()
}

// closedSeat is what it takes to bring an agent back.
type closedSeat struct {
	id       ID
	openedBy AgentNumber
	own      *Engine
}

// noteClosed runs under mu. An agent that never began a turn leaves nothing to come back
// to, also when it was opened with a title.
func (t *Team) noteClosed(s *seat) {
	if s.shown.Title != "" && s.shown.Revision > 0 {
		t.closed[s.number] = closedSeat{id: s.shown.ID, openedBy: s.openedBy, own: s.own}
	}
}

func (t *Team) forgetClosed(id ID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for number, closed := range t.closed {
		if closed.id == id {
			delete(t.closed, number)
		}
	}
}

// whyMissing runs under mu.
func (t *Team) whyMissing(number AgentNumber) error {
	if _, isClosed := t.closed[number]; isClosed {
		return ErrAgentClosed
	}
	return ErrUnknownAgent
}

// ReopenAgent brings back an agent that the user closed, with its chat, its number and
// its engine, and brings it to the front. It does nothing until somebody writes to it.
//
//	snapshot, err := team.ReopenAgent(ctx, 2)
func (t *Team) ReopenAgent(ctx context.Context, number AgentNumber) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.mu.Lock()
	closed, isClosed := t.closed[number]
	t.mu.Unlock()
	if !isClosed {
		return Snapshot{}, fmt.Errorf("agent %d: %w", number, ErrUnknownAgent)
	}
	if holder := t.holderOf(closed.id); holder != nil {
		return t.bringToFront(holder), nil
	}
	s, err := t.bringBack(ctx, number, closed)
	if err != nil {
		return Snapshot{}, err
	}
	return t.bringToFront(s), nil
}

func (t *Team) bringBack(ctx context.Context, number AgentNumber, closed closedSeat) (*seat, error) {
	t.mu.Lock()
	s := t.newSeat(number)
	t.mu.Unlock()
	s.openedBy = closed.openedBy
	s.have(closed.own)
	snapshot, err := s.chats.Open(ctx, closed.id)
	if err != nil {
		return nil, err
	}
	s.shown = snapshot
	s.shown.Items = nil
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.seatOf(number) != nil {
		// An agent opened another one meanwhile, which got the number.
		return nil, fmt.Errorf("agent %d: %w", number, ErrTooManyAgents)
	}
	t.sit(s)
	return s, nil
}
