package chat

import (
	"context"
	"fmt"
	"slices"
)

// The chat of the agent in front. Each of these is what Conversations does by the same
// name, for that agent.

func (t *Team) inFront() *seat {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.front
}

// Current returns the chat of the agent in front.
//
//	snapshot := team.Current()
func (t *Team) Current() Snapshot { return t.inFront().chats.Current() }

// Send asks the agent in front. It also lets agents that were paused or stopped with all
// others write to each other again.
//
//	err := team.Send(ctx, chat.Message{Text: "The disk is full."})
func (t *Team) Send(ctx context.Context, message Message) error {
	if err := checkMessage(message); err != nil {
		return err
	}
	t.choose(message.Engine)
	t.mu.Lock()
	s := t.front
	s.isStopped, t.isHalted = false, false
	s.sending++
	t.mu.Unlock()
	defer t.noteSent(s)
	t.GoOn()
	return t.sendAsked(s, message.Place.HostName, func() error { return s.chats.Send(ctx, message) })
}

// noteSent lets letters reach the agent again. Without the wait, those that were held
// while it was stopped or paused could begin a turn first, and the message of the user
// was refused with ErrAnswering (seen in the CI of PR 122).
func (t *Team) noteSent(s *seat) {
	t.mu.Lock()
	s.sending--
	t.mu.Unlock()
	t.wake()
}

// TakeBack takes back a message that an agent did not read.
//
//	message, err := team.TakeBack(ctx, snapshot.Waiting[0].ID)
func (t *Team) TakeBack(ctx context.Context, id WaitingID) (Message, error) {
	return t.awaitedBy(id).chats.TakeBack(ctx, id)
}

// SendNow interrupts an agent with a message that waits for it.
//
//	err := team.SendNow(snapshot.Waiting[0].ID)
func (t *Team) SendNow(id WaitingID) error { return t.awaitedBy(id).chats.SendNow(id) }

// awaitedBy returns the agent the message waits for, who can have left the front since the
// user saw it, or the one in front when it waits no more.
func (t *Team) awaitedBy(id WaitingID) *seat {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.seats {
		if slices.ContainsFunc(s.shown.Waiting, func(w WaitingMessage) bool { return w.ID == id }) {
			return s
		}
	}
	return t.front
}

// GoOn lets agents that sent each other MaxUnattendedMessages send as many again.
//
//	team.GoOn()
func (t *Team) GoOn() {
	t.mu.Lock()
	t.unattended, t.isPaused = 0, false
	t.mu.Unlock()
	t.noteAgents()
	t.wake()
}

// Stop ends the answer of the agent in front. The others go on, and cannot wake it.
//
//	team.Stop()
func (t *Team) Stop() {
	t.mu.Lock()
	s := t.front
	s.isStopped = s.isStopped || s.shown.Turn != TurnIdle
	t.mu.Unlock()
	s.chats.Stop()
}

// StopAll ends the answers of all agents, and what they wrote to each other is not
// delivered anymore. It returns at once.
//
//	team.StopAll()
func (t *Team) StopAll() {
	t.mu.Lock()
	// Nothing is left that would go on.
	t.isHalted, t.isPaused = true, false
	for _, s := range t.seats {
		s.inbox = nil
		clear(s.awaits)
		clear(s.owes)
		s.asked = request{}
	}
	all := slices.Clone(t.seats)
	t.mu.Unlock()
	for _, s := range all {
		s.chats.Stop()
	}
	t.noteAgents()
}

// List returns the chats the user can go on with, the latest first.
//
//	earlier, err := team.List(ctx)
func (t *Team) List(ctx context.Context) ([]Summary, error) { return t.inFront().chats.List(ctx) }

// Skills returns the skills the user can choose, which are the same for every agent.
//
//	skills, err := team.Skills(ctx)
func (t *Team) Skills(ctx context.Context) ([]Skill, error) { return t.inFront().chats.Skills(ctx) }

// New leaves the chat of the agent in front and begins an empty one.
//
//	snapshot := team.New()
func (t *Team) New() Snapshot {
	t.serial.Lock()
	defer t.serial.Unlock()
	s := t.inFront()
	return t.showing(s, s.leaving(t, func() Snapshot { return s.chats.New() }))
}

// Open goes on with an earlier chat. One that another agent has open brings that agent
// to the front: two processes must not go on with the same chat.
//
//	snapshot, err := team.Open(ctx, earlier[0].ID)
func (t *Team) Open(ctx context.Context, id ID) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	if holder := t.holderOf(id); holder != nil {
		return t.bringToFront(holder), nil
	}
	s := t.inFront()
	var err error
	snapshot := s.leaving(t, func() (opened Snapshot) {
		if opened, err = s.chats.Open(ctx, id); err != nil {
			return s.chats.Current()
		}
		return opened
	})
	t.showing(s, snapshot)
	return snapshot, err
}

// Delete forgets a chat, also one that an agent has open, and returns the one in front.
//
//	snapshot, err := team.Delete(ctx, id)
func (t *Team) Delete(ctx context.Context, id ID) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.forgetClosed(id)
	s := t.holderOf(id)
	if s == nil {
		return t.inFront().chats.Delete(ctx, id)
	}
	var err error
	left := s.leaving(t, func() (left Snapshot) {
		if left, err = s.chats.Delete(ctx, id); err != nil {
			return s.chats.Current()
		}
		return left
	})
	t.showing(s, left)
	return t.Current(), err
}

func (t *Team) holderOf(id ID) *seat {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.seats {
		if s.shown.ID == id {
			return s
		}
	}
	return nil
}

// leaving replaces the chat of an agent. The others hear that no answer comes. Twice, as
// its last call may still ask for one while its process ends.
func (s *seat) leaving(t *Team, replace func() Snapshot) Snapshot {
	const reason = "The user ended the conversation of %s, so no answer comes from it."
	t.forget(s, reason)
	snapshot := replace()
	t.forget(s, reason)
	return snapshot
}

// showing notes a chat that no change told of.
func (t *Team) showing(s *seat, snapshot Snapshot) Snapshot {
	t.mu.Lock()
	s.shown, s.isStopped, s.isResting, s.asked = snapshot, false, false, request{}
	s.shown.Items = nil
	t.mu.Unlock()
	t.noteAgents()
	return snapshot
}

// SetSeveral lets the user open more agents, or closes all but the one in front. The
// process of that one is started anew before its next answer.
//
//	team.SetSeveral(true)
func (t *Team) SetSeveral(isSeveral bool) {
	t.serial.Lock()
	defer t.serial.Unlock()
	others, isNews := t.reseat(isSeveral)
	if !isNews {
		return
	}
	t.inFront().chats.restartBeforeNext()
	t.dismiss(others)
	t.noteAgents()
}

// reseat leaves the agent in front alone and returns the others.
func (t *Team) reseat(isSeveral bool) (others []*seat, isNews bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.isSeveral == isSeveral {
		return nil, false
	}
	others = slices.DeleteFunc(slices.Clone(t.seats), func(s *seat) bool { return s == t.front })
	t.seats, t.isSeveral = []*seat{t.front}, isSeveral
	t.unattended, t.isPaused = 0, false
	clear(t.closed)
	return others, true
}

// OpenAgent adds an agent and brings it to the front. Its process starts with the first
// message.
//
//	snapshot, err := team.OpenAgent()
func (t *Team) OpenAgent() (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.mu.Lock()
	s, err := t.addSeat()
	t.mu.Unlock()
	if err != nil {
		return Snapshot{}, err
	}
	return t.bringToFront(s), nil
}

// SelectAgent brings an agent to the front and returns its chat.
//
//	snapshot, err := team.SelectAgent(2)
func (t *Team) SelectAgent(number AgentNumber) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.mu.Lock()
	s := t.seatOf(number)
	t.mu.Unlock()
	if s == nil {
		return Snapshot{}, fmt.Errorf("agent %d: %w", number, ErrUnknownAgent)
	}
	return t.bringToFront(s), nil
}

func (t *Team) bringToFront(s *seat) Snapshot {
	t.mu.Lock()
	t.front = s
	t.mu.Unlock()
	t.noteAgents()
	return s.chats.Current()
}

// CloseAgent ends an agent and waits for its process. Its chat stays among the earlier
// ones. It returns the chat in front, of the agent beside it when that was the one.
//
//	snapshot, err := team.CloseAgent(2)
func (t *Team) CloseAgent(number AgentNumber) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	s, err := t.unseat(number)
	if err != nil {
		return Snapshot{}, err
	}
	t.dismiss([]*seat{s})
	t.noteAgents()
	return t.Current(), nil
}

func (t *Team) unseat(number AgentNumber) (*seat, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	s := t.seatOf(number)
	if s == nil {
		return nil, fmt.Errorf("agent %d: %w", number, ErrUnknownAgent)
	}
	if len(t.seats) == 1 {
		return nil, ErrLastAgent
	}
	at := slices.Index(t.seats, s)
	t.seats = slices.Delete(t.seats, at, at+1)
	t.noteClosed(s)
	if t.front == s {
		t.front = t.seats[max(at-1, 0)]
	}
	return s, nil
}

// dismiss ends agents that have no seat anymore.
func (t *Team) dismiss(gone []*seat) {
	for _, s := range gone {
		t.forget(s, "The user closed %s, so no answer comes from it.")
		s.end()
	}
}

func (s *seat) end() {
	s.chats.Close()
	s.closeDoor()
}

// Close ends the processes of all agents and waits for them. Nothing can be sent after
// it. What they did until now is kept for the next start.
//
//	defer team.Close()
func (t *Team) Close() {
	t.serial.Lock()
	defer t.serial.Unlock()
	open := t.saved()
	t.StopAll()
	t.quit()
	t.carrier.Wait()
	t.mu.Lock()
	all, keeper := slices.Clone(t.seats), t.keeper
	t.mu.Unlock()
	if keeper != nil {
		keepNow(keeper, open)
	}
	for _, s := range all {
		s.end()
	}
}
