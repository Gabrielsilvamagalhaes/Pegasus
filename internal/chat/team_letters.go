package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
)

// Why a message to another agent is refused. The agent reads what internal/app makes of
// it.
var (
	// ErrOwnMessage means that an agent wrote to itself.
	ErrOwnMessage = errors.New("message of an agent to itself: expected another agent")
	// ErrAgentStopped means that the user stopped that agent, or all.
	ErrAgentStopped = errors.New("the user stopped the agent")
)

// Colleague is one agent as it reaches the others. It is of no use once the agent is
// closed.
//
//	delivery, err := colleague.Write(2, "Compare with web-prod-2.")
type Colleague struct {
	team *Team
	seat *seat
	// isOneOfSeveral is as it was when the door was opened.
	isOneOfSeveral bool
}

// Number returns whose this is.
//
//	name := "agent-" + colleague.Number().String()
func (c *Colleague) Number() AgentNumber { return c.seat.number }

// IsOneOfSeveral is unset for the only agent of the chat, which has nobody to write to.
//
//	if colleague.IsOneOfSeveral() { offerToWrite() }
func (c *Colleague) IsOneOfSeveral() bool { return c.isOneOfSeveral }

// ChosenSkill returns a skill that the user chose in the chat of the agent. It fails with
// ErrSkillNotChosen.
//
//	skill, err := colleague.ChosenSkill("superpowers:brainstorming")
func (c *Colleague) ChosenSkill(name string) (ChosenSkill, error) {
	return c.seat.chats.skillChosen(name)
}

// Others returns the other agents, without those who are closed.
//
//	for _, other := range colleague.Others() { offer(other.Number, other.State) }
func (c *Colleague) Others() []Agent {
	others := []Agent{}
	for _, agent := range c.team.Status().Agents {
		if agent.Number != c.seat.number {
			others = append(others, agent)
		}
	}
	return others
}

// Delivery is what became of a message to another agent.
//
//	if delivery == chat.DeliveryHeld { tellToWaitForTheUser() }
type Delivery string

// The kinds of delivery.
const (
	// DeliverySent: the agent reads it now, or once its turn ends.
	DeliverySent Delivery = "sent"
	// DeliveryHeld: the agents wrote to each other for too long, or that one rests since
	// Pegasus started, so the user has to let them go on first.
	DeliveryHeld Delivery = "held"
)

// Write sends a message to another agent and returns at once. An answer to that agent is
// the end of its request, and anything else asks for an answer.
//
//	delivery, err := colleague.Write(2, "Which release has web-prod-2?")
func (c *Colleague) Write(to AgentNumber, text string) (Delivery, error) {
	if err := checkLetter(text); err != nil {
		return "", err
	}
	delivery, err := c.team.post(c.seat, to, text)
	if err == nil {
		c.team.noteAgents()
		c.team.wake()
	}
	return delivery, err
}

func checkLetter(text string) error {
	if strings.TrimSpace(text) == "" {
		return ErrEmptyMessage
	}
	if len(text) > MaxAgentMessageBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrMessageTooLong, len(text), MaxAgentMessageBytes)
	}
	return nil
}

func (t *Team) post(from *seat, to AgentNumber, text string) (Delivery, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	target, isAnswer := t.seatOf(to), from.owes[to]
	switch {
	case target == from:
		return "", ErrOwnMessage
	case target == nil || t.seatOf(from.number) != from:
		return "", fmt.Errorf("agent %d: %w", to, t.whyMissing(to))
	case t.isHalted || target.isStopped && !isAnswer:
		return "", fmt.Errorf("agent %d: %w", to, ErrAgentStopped)
	}
	noteWritten(from, target, isAnswer)
	t.put(target, letter{from: from.number, chat: from.shown.ID, text: text, wantsAnswer: !isAnswer})
	return t.delivery(target), nil
}

// delivery runs under mu and tells what becomes of a letter that was just put for target.
func (t *Team) delivery(target *seat) Delivery {
	if t.isPaused || target.isResting {
		return DeliveryHeld
	}
	return DeliverySent
}

// noteWritten settles who waits for whom once from wrote to target.
func noteWritten(from, target *seat, isAnswer bool) {
	if !isAnswer {
		from.awaits[target.number] = true
		return
	}
	delete(from.owes, target.number)
	delete(target.awaits, from.number)
}

// put runs under mu. What comes after the limit waits for the user, and nothing is lost.
func (t *Team) put(target *seat, sent letter) {
	if t.unattended >= MaxUnattendedMessages {
		t.pause()
	} else {
		t.unattended++
	}
	target.inbox = append(target.inbox, sent)
}

// forget drops what an agent asked and was asked, and tells who waits for it why no
// answer comes. reason has a place for its name.
func (t *Team) forget(gone *seat, reason string) {
	t.mu.Lock()
	gone.inbox = nil
	clear(gone.owes)
	clear(gone.awaits)
	for _, s := range t.seats {
		delete(s.owes, gone.number)
		if s != gone && s.awaits[gone.number] {
			delete(s.awaits, gone.number)
			t.put(s, letter{text: fmt.Sprintf(reason, gone.number.name())})
		}
	}
	t.mu.Unlock()
	t.wake()
}

func (t *Team) wake() {
	select {
	case t.news <- struct{}{}:
	default:
	}
}

// carryLetters is the one goroutine that begins turns with letters.
func (t *Team) carryLetters(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.news:
		}
		for ctx.Err() == nil && t.carryNext(ctx) {
			t.noteAgents()
		}
	}
}

// carryNext does one thing that is due and says whether there was one.
func (t *Team) carryNext(ctx context.Context) bool {
	if s := t.nextEnded(); s != nil {
		t.answerFor(s)
		return true
	}
	s, letters := t.nextLetters()
	if s == nil {
		return false
	}
	t.handOver(ctx, s, letters)
	return true
}

// nextEnded returns an agent whose turn ended with someone waiting for it.
func (t *Team) nextEnded() *seat {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, s := range t.seats {
		if s.hasEnded && !s.isResting && s.shown.Turn == TurnIdle {
			s.hasEnded = false
			if len(s.owes) > 0 {
				return s
			}
		}
	}
	return nil
}

// answerFor sends the end of a turn to who asked for it, so that nobody waits for an
// agent that forgot to answer. One that asked others itself answers when it heard them.
func (t *Team) answerFor(s *seat) {
	words := s.chats.lastWords()
	t.mu.Lock()
	defer t.mu.Unlock()
	if s.shown.Turn != TurnIdle {
		return
	}
	answer := letter{from: s.number, chat: s.shown.ID, text: shortened(words)}
	if failure := s.shown.Failure; failure != nil {
		answer = letter{text: fmt.Sprintf(failedFormat, s.number.name(), failure.Kind)}
	} else if words == "" {
		answer = letter{text: fmt.Sprintf(silentFormat, s.number.name())}
	}
	for _, asker := range t.seats {
		if !s.owes[asker.number] || s.shown.Failure == nil && len(s.awaits) > 0 && !t.leadsTo(s, asker, nil) {
			continue
		}
		delete(s.owes, asker.number)
		delete(asker.awaits, s.number)
		t.put(asker, answer)
	}
}

// What the asker reads when there is no answer.
const (
	failedFormat = "%s ended before it was done (%s), and does not go on by itself. Tell the user what is missing."
	silentFormat = "%s ended its turn and said nothing."
)

// leadsTo tells whether an agent waits for another one, also by way of others. Agents
// that wait for each other in a circle would never go on. It runs under mu.
func (t *Team) leadsTo(from, to *seat, seen []*seat) bool {
	for number := range from.awaits {
		next := t.seatOf(number)
		if next == to {
			return true
		}
		if next != nil && !slices.Contains(seen, next) && t.leadsTo(next, to, append(seen, next)) {
			return true
		}
	}
	return false
}

// canRead runs under mu and tells whether letters can begin a turn of the agent.
func (s *seat) canRead() bool {
	return s.shown.Turn == TurnIdle && !s.isStopped && !s.isResting && s.sending == 0
}

// nextLetters takes the letters of an agent that can read them now.
func (t *Team) nextLetters() (*seat, []letter) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.isHalted || t.isPaused {
		return nil, nil
	}
	for _, s := range t.seats {
		if len(s.inbox) > 0 && s.canRead() {
			s.inbox, s.reading = nil, s.inbox
			return s, s.reading
		}
	}
	return nil, nil
}

// handOver begins a turn with the letters. When the user was faster they wait for the
// end of that one.
func (t *Team) handOver(ctx context.Context, s *seat, letters []letter) {
	err := s.chats.receive(ctx, letters)
	t.mu.Lock()
	isTooLate, pairs := t.isHalted, []pair{}
	s.reading = nil
	switch {
	case err == nil:
		t.noteAsked(s, letters)
		pairs = t.pairsOf(s, letters)
	case errors.Is(err, ErrAnswering) && !t.isHalted:
		s.inbox = append(letters, s.inbox...)
	default:
		slog.Warn("chat_agent_unreachable", "agent", int(s.number), "error", err.Error())
		t.returnLetters(s, letters)
	}
	t.mu.Unlock()
	s.keepPairs(ctx, pairs)
	if isTooLate {
		// The user stopped all agents while the letters were on their way.
		s.chats.Stop()
	}
}

// noteAsked runs under mu. A question that was given up meanwhile needs no answer.
func (t *Team) noteAsked(s *seat, letters []letter) {
	for _, each := range letters {
		asker := t.seatOf(each.from)
		if each.wantsAnswer && asker != nil && asker.awaits[s.number] {
			s.owes[each.from] = true
		}
	}
}

// returnLetters runs under mu and tells who asked that the agent cannot be reached.
func (t *Team) returnLetters(s *seat, letters []letter) {
	for _, each := range letters {
		asker := t.seatOf(each.from)
		if each.wantsAnswer && asker != nil && asker.awaits[s.number] {
			delete(asker.awaits, s.number)
			t.put(asker, letter{text: fmt.Sprintf(failedFormat, s.number.name(), FailureEnded)})
		}
	}
}
