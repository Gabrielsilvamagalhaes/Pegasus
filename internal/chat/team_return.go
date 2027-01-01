package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
)

// ErrAgentsWorking means that agents would be ended in the middle of their work.
var ErrAgentsWorking = errors.New("agents still work: expected the user to let them end")

// Open goes on with an earlier chat, with every agent that worked beside it. Those take
// the place of the agents of now, and ErrAgentsWorking tells when one of these still
// works: OpenInstead then ends it. Nobody works until the user writes.
//
// A chat that worked alone opens in the agent in front. One that an agent has open brings
// that agent to the front: two processes must not go on with the same chat.
//
//	snapshot, err := team.Open(ctx, earlier[0].ID)
func (t *Team) Open(ctx context.Context, id ID) (Snapshot, error) { return t.openChat(ctx, id, false) }

// OpenInstead is Open once the user agreed to end what the agents do now.
//
//	snapshot, err := team.OpenInstead(ctx, earlier[0].ID)
func (t *Team) OpenInstead(ctx context.Context, id ID) (Snapshot, error) {
	return t.openChat(ctx, id, true)
}

func (t *Team) openChat(ctx context.Context, id ID, endsWork bool) (Snapshot, error) {
	t.serial.Lock()
	defer t.serial.Unlock()
	members, err := t.matesOf(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	if len(members) == 0 {
		return t.openAlone(ctx, id)
	}
	missing, isBeside := t.missingOf(members)
	if isBeside {
		return t.openBeside(ctx, id, missing)
	}
	if !endsWork && t.isAnyWorking() {
		return Snapshot{}, ErrAgentsWorking
	}
	return t.swapFor(ctx, id, members), nil
}

// matesOf returns nobody where there is one agent at most.
func (t *Team) matesOf(ctx context.Context, id ID) ([]SavedAgent, error) {
	t.mu.Lock()
	isSeveral := t.isSeveral
	t.mu.Unlock()
	if !isSeveral {
		return nil, nil
	}
	return t.inFront().chats.store.TeamOf(ctx, id)
}

func (t *Team) openAlone(ctx context.Context, id ID) (Snapshot, error) {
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

// missingOf returns the members that are not open. isBeside tells that others of them are,
// and that the missing ones find their numbers free, so that nobody has to go.
func (t *Team) missingOf(members []SavedAgent) (missing []SavedAgent, isBeside bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	hasRoom := true
	for _, member := range members {
		s := t.seatOf(member.Number)
		if s != nil && s.shown.ID == member.ChatID {
			continue
		}
		missing = append(missing, member)
		hasRoom = hasRoom && s == nil && !t.isHeld(member.ChatID)
	}
	return missing, hasRoom && len(missing) < len(members)
}

// isHeld runs under mu.
func (t *Team) isHeld(id ID) bool {
	return slices.ContainsFunc(t.seats, func(s *seat) bool { return s.shown.ID == id })
}

func (t *Team) openBeside(ctx context.Context, id ID, missing []SavedAgent) (Snapshot, error) {
	for _, member := range missing {
		back := closedSeat{id: member.ChatID, openedBy: member.OpenedBy}
		if member.HasOwnEngine {
			back.own = &member.Engine
		}
		if _, err := t.bringBack(ctx, member.Number, back); err != nil {
			return Snapshot{}, err
		}
	}
	holder := t.holderOf(id)
	if holder == nil {
		return Snapshot{}, fmt.Errorf("chat %q: %w", id, ErrUnknownChat)
	}
	t.noteReturn(missing, id)
	return t.bringToFront(holder), nil
}

func (t *Team) isAnyWorking() bool {
	return slices.ContainsFunc(t.Status().Agents, func(agent Agent) bool {
		return agent.State == AgentWorking || agent.State == AgentWaiting
	})
}

func (t *Team) swapFor(ctx context.Context, id ID, members []SavedAgent) Snapshot {
	t.mu.Lock()
	clear(t.closed)
	for index := range members {
		members[index].IsFront = members[index].ChatID == id
		if !members[index].HasOwnEngine {
			members[index].Engine = t.engine
		}
	}
	t.mu.Unlock()
	t.seatSaved(ctx, members)
	t.noteReturn(members, id)
	t.noteAgents()
	return t.Current()
}

// noteReturn keeps who came back beside the chat, until the user writes.
func (t *Team) noteReturn(members []SavedAgent, id ID) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cameBack = nil
	for _, member := range members {
		if member.ChatID != id {
			t.cameBack = append(t.cameBack, member.Number)
		}
	}
}

// pair is two agents, one of which just read a letter of the other.
type pair struct{ from, to SavedAgent }

// pairsOf runs under mu. An agent whose chat is another one by now wrote from the old one.
func (t *Team) pairsOf(s *seat, letters []letter) []pair {
	pairs := []pair{}
	for _, each := range letters {
		from := t.seatOf(each.from)
		if from != nil && from.shown.ID == each.chat {
			pairs = append(pairs, pair{from: from.member(t.engine), to: s.member(t.engine)})
		}
	}
	return pairs
}

// member is the agent without what it does now, as an earlier chat begins with nothing
// to do.
func (s *seat) member(engine Engine) SavedAgent {
	now := s.saved(false, engine)
	return SavedAgent{
		Number: now.Number, ChatID: now.ChatID, Title: now.Title, OpenedBy: now.OpenedBy,
		Engine: now.Engine, HasOwnEngine: now.HasOwnEngine,
	}
}

// keepPairs has the chats come back together. Without that each still comes back alone.
func (s *seat) keepPairs(ctx context.Context, pairs []pair) {
	for _, each := range pairs {
		if err := s.chats.store.Link(ctx, each.from, each.to); err != nil {
			slog.Error("chat_team_not_saved", "chat_id", string(each.to.ChatID), "error", err.Error())
		}
	}
}
