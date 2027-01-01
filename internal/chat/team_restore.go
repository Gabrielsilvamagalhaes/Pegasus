package chat

import (
	"context"
	"errors"
	"log/slog"
	"slices"
)

// Restore puts the agents that were open once in the place of those of now, with their
// numbers and chats. It starts nothing: who was cut off and who has letters rests until
// LetGoOn or a message of the user. Without several agents only the one in front comes.
//
//	team.Restore(ctx, saved)
func (t *Team) Restore(ctx context.Context, saved []SavedAgent) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.seatSaved(ctx, saved)
	t.noteAgents()
}

func (t *Team) seatSaved(ctx context.Context, saved []SavedAgent) {
	t.mu.Lock()
	chosen, gone := seatable(saved, t.isSeveral), slices.Clone(t.seats)
	t.mu.Unlock()
	if len(chosen) == 0 {
		return
	}
	// First: their doors have the names of those to come.
	heard := endAll(gone)
	seats := make([]*seat, 0, len(chosen))
	for _, each := range chosen {
		seats = append(seats, t.restoredSeat(ctx, each, chosen, heard))
	}
	front := seats[max(slices.IndexFunc(chosen, isInFront), 0)]
	front.takeUnread(gone)
	t.seatInstead(seats, front)
}

// takeUnread has the agent hold what the user wrote to agents that ended before they read
// it, as that is still the user's to send.
func (s *seat) takeUnread(gone []*seat) {
	for _, each := range gone {
		s.chats.hold(each.chats.letGoOfUnread())
	}
	s.shown.Waiting = s.chats.Current().Waiting
}

// seatInstead gives the seats to the agents that came back.
func (t *Team) seatInstead(seats []*seat, front *seat) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seats, t.front = seats, front
	for _, s := range seats {
		delete(t.closed, s.number)
	}
	t.unattended, t.isPaused, t.isHalted = 0, false, false
}

// endAll ends the agents and returns the last revision that was heard of any.
func endAll(seats []*seat) int64 {
	var heard int64
	for _, s := range seats {
		s.end()
		heard = max(heard, s.chats.Current().Revision)
	}
	return heard
}

func isInFront(saved SavedAgent) bool { return saved.IsFront }

// seatable returns the agents that can come back, in the order of their numbers.
func seatable(saved []SavedAgent, isSeveral bool) []SavedAgent {
	chosen := []SavedAgent{}
	for _, each := range saved {
		isTaken := slices.ContainsFunc(chosen, func(other SavedAgent) bool { return other.Number == each.Number })
		if each.Number >= 1 && each.Number <= MaxAgents && !isTaken {
			chosen = append(chosen, each)
		}
	}
	slices.SortFunc(chosen, func(a, b SavedAgent) int { return int(a.Number - b.Number) })
	if isSeveral || len(chosen) == 0 {
		return chosen
	}
	front := max(slices.IndexFunc(chosen, isInFront), 0)
	return chosen[front : front+1]
}

// restoredSeat is the agent as it was. Its chat counts on from heard, or the window would
// take it for an older one than it shows.
func (t *Team) restoredSeat(ctx context.Context, saved SavedAgent, all []SavedAgent, heard int64) *seat {
	s := t.newSeat(saved.Number)
	s.chats.revision = heard
	if err := s.chats.restore(ctx, saved); err != nil {
		slog.Error("chat_agent_not_restored", "agent", int(saved.Number), "error", err.Error())
	}
	s.openedBy = saved.OpenedBy
	t.giveEngine(s, saved)
	s.shown = s.chats.Current()
	s.shown.Items = nil
	s.isStopped, s.asked = saved.IsStopped, requestFrom(saved.Asked)
	s.takeUp(saved, all)
	// Its turn had ended, and the answer was not on its way yet.
	s.hasEnded = !s.shown.IsCutOff && !s.isStopped && len(s.owes) > 0 && len(s.awaits) == 0 && len(s.inbox) == 0
	s.isResting = s.shown.IsCutOff || s.hasEnded || len(s.inbox) > 0
	return s
}

// giveEngine has the agent answer with what it answered with before. The user's choice for
// every agent counts again too, until their next message says it anew.
func (t *Team) giveEngine(s *seat, saved SavedAgent) {
	if saved.HasOwnEngine {
		s.have(&saved.Engine)
		return
	}
	t.mu.Lock()
	t.engine = saved.Engine
	t.mu.Unlock()
	s.chats.choose(saved.Engine)
}

// takeUp brings back what stood between the agent and the others. It waits only for
// agents that come back as well.
func (s *seat) takeUp(saved SavedAgent, all []SavedAgent) {
	for _, other := range all {
		if slices.Contains(saved.Awaits, other.Number) {
			s.awaits[other.Number] = true
		}
		if slices.Contains(saved.Owes, other.Number) {
			s.owes[other.Number] = true
		}
	}
	for _, each := range saved.Letters {
		s.inbox = append(s.inbox, letter{
			from: each.From, chat: chatOf(all, each.From), text: each.Text, wantsAnswer: each.WantsAnswer,
		})
	}
}

func chatOf(all []SavedAgent, number AgentNumber) ID {
	for _, each := range all {
		if each.Number == number {
			return each.ChatID
		}
	}
	return ""
}

// LetGoOn lets every agent go on that waits for the user: those that came back with
// something left to do, and those that were paused. One that was cut off is told so, to
// look at how far it got. The error is of those that could not start, which still rest.
//
//	err := team.LetGoOn(ctx)
func (t *Team) LetGoOn(ctx context.Context) error {
	t.mu.Lock()
	t.isHalted = false
	cutOff := []*seat{}
	for _, s := range t.seats {
		if s.shown.IsCutOff {
			cutOff = append(cutOff, s)
			continue
		}
		s.isResting = false
	}
	t.mu.Unlock()
	failures := []error{}
	for _, s := range cutOff {
		// The user was faster, and wrote to it.
		if err := s.chats.resume(ctx); err != nil && !errors.Is(err, ErrAnswering) {
			failures = append(failures, err)
		}
	}
	t.GoOn()
	return errors.Join(failures...)
}

// openAgentsKeeper is where the agents are kept for the next start. *Reopening implements
// it.
type openAgentsKeeper interface {
	keep(ctx context.Context, agents []SavedAgent) error
}

// keepIn has every change of the agents saved, so that they come back after a crash too.
func (t *Team) keepIn(keeper openAgentsKeeper) {
	t.serial.Lock()
	defer t.serial.Unlock()
	t.mu.Lock()
	t.keeper = keeper
	t.mu.Unlock()
	t.carrier.Go(func() { t.keepChanges(keeper) })
	t.noteAgents()
}

func (t *Team) keepChanges(keeper openAgentsKeeper) {
	for {
		select {
		case <-t.ended:
			return
		case <-t.unsaved:
			keepNow(keeper, t.saved())
		}
	}
}

func keepNow(keeper openAgentsKeeper, agents []SavedAgent) {
	ctx, cancel := context.WithTimeout(context.Background(), saveLimit)
	defer cancel()
	if err := keeper.keep(ctx, agents); err != nil {
		slog.Error("chat_open_agents_not_saved", "error", err.Error())
	}
}

// noteAgents tells that Status would answer something else, and saves the agents.
func (t *Team) noteAgents() {
	t.onAgents()
	select {
	case t.unsaved <- struct{}{}:
	default:
	}
}

// saved returns the agents as Restore takes them.
func (t *Team) saved() []SavedAgent {
	t.mu.Lock()
	defer t.mu.Unlock()
	agents := make([]SavedAgent, 0, len(t.seats))
	for _, s := range t.seats {
		agents = append(agents, s.saved(s == t.front, t.engine))
	}
	return agents
}

func (s *seat) saved(isFront bool, engine Engine) SavedAgent {
	if s.own != nil {
		engine = *s.own
	}
	waiting, owes := s.undelivered()
	letters := make([]SavedLetter, 0, len(waiting))
	for _, each := range waiting {
		letters = append(letters, SavedLetter{From: each.from, Text: each.text, WantsAnswer: each.wantsAnswer})
	}
	isAnswering := s.shown.Turn == TurnWorking || s.shown.Turn == TurnRetrying
	return SavedAgent{
		Number: s.number, ChatID: s.shown.ID, Title: s.shown.Title, OpenedBy: s.openedBy, Engine: engine, HasOwnEngine: s.own != nil,
		IsFront: isFront, IsStopped: s.isStopped,
		IsCutOff: isAnswering || s.shown.IsCutOff, Asked: s.asked.saved(),
		Awaits: numbersIn(s.awaits), Owes: owes, Letters: letters,
	}
}

// undelivered returns the letters that did not begin a turn yet, and whom the agent owes an
// answer. Letters on their way count as one or the other: a process takes seconds to start,
// and Pegasus can close meanwhile.
func (s *seat) undelivered() (letters []letter, owes []AgentNumber) {
	owes = numbersIn(s.owes)
	if s.shown.Turn == TurnIdle {
		return slices.Concat(s.reading, s.inbox), owes
	}
	for _, each := range s.reading {
		if each.wantsAnswer && !slices.Contains(owes, each.from) {
			owes = append(owes, each.from)
		}
	}
	return s.inbox, owes
}
