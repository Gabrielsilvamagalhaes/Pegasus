package chat

// OutcomeKind is how something that the user waits for came to rest.
//
//	if outcome.Kind == chat.OutcomePaused { askTheUserToLetThemGoOn() }
type OutcomeKind string

// The kinds of outcome.
const (
	// OutcomeFinished: the agent answered what the user asked.
	OutcomeFinished OutcomeKind = "finished"
	// OutcomeFailed: the answer ended early, and not because the user stopped it.
	OutcomeFailed OutcomeKind = "failed"
	// OutcomePaused: the agents wrote each other MaxUnattendedMessages and wait.
	OutcomePaused OutcomeKind = "paused"
)

// Outcome is what a user who looks elsewhere may want to come back for.
//
//	chat.Outcome{Kind: chat.OutcomeFinished, Agent: 1, Title: "Is it full?", HostName: "web-1"}
type Outcome struct {
	Kind OutcomeKind
	// Agent is the one that ended, or the one in front when all are paused.
	Agent AgentNumber
	// IsOneOfSeveral is whether the user has more than one agent open.
	IsOneOfSeveral bool
	// Title is the one of its chat.
	Title string
	// HostName is the host the user asked about, and empty when they chose none.
	HostName string
	// Failure is nil unless Kind is OutcomeFailed.
	Failure *Failure
}

// request is what the user waits for from an agent. Work that only other agents asked
// for is none.
type request struct {
	isOpen   bool
	hostName string
}

func (r request) saved() *SavedRequest {
	if !r.isOpen {
		return nil
	}
	return &SavedRequest{HostName: r.hostName}
}

func requestFrom(saved *SavedRequest) request {
	if saved == nil {
		return request{}
	}
	return request{isOpen: true, hostName: saved.HostName}
}

// OnOutcome sets who hears that an agent is done with what the user asked, with all that
// it asked others for it, or that the agents are paused. What the user stopped is not
// told. The same rules count as for OnChanged.
//
//	team.OnOutcome(func(outcome chat.Outcome) { notices.add(outcome) })
func (t *Team) OnOutcome(listener func(Outcome)) { t.onOutcome = listener }

// sendAsked sends a question of the user and notes that they wait for the answer.
func (t *Team) sendAsked(s *seat, hostName string, send func() error) error {
	t.mu.Lock()
	before := s.asked
	s.asked = request{isOpen: true, hostName: hostName}
	t.mu.Unlock()
	err := send()
	t.mu.Lock()
	defer t.mu.Unlock()
	// A turn that ended meanwhile settled what the user asked before.
	if err != nil && s.asked.isOpen {
		s.asked = before
	}
	return err
}

// settle runs under mu at the end of a turn. It returns nil while the user still waits,
// and when there is nothing to tell them.
func (t *Team) settle(s *seat) *Outcome {
	failure := s.shown.Failure
	isWaiting := failure == nil && (len(s.awaits) > 0 || len(s.inbox) > 0)
	if !s.asked.isOpen || isWaiting {
		return nil
	}
	hostName := s.asked.hostName
	s.asked = request{}
	if failure != nil && failure.Kind == FailureStopped {
		return nil
	}
	outcome := t.outcomeOf(s, OutcomeFinished)
	outcome.HostName, outcome.Failure = hostName, failure
	if failure != nil {
		outcome.Kind = OutcomeFailed
	}
	return &outcome
}

func (t *Team) outcomeOf(s *seat, kind OutcomeKind) Outcome {
	return Outcome{Kind: kind, Agent: s.number, IsOneOfSeveral: len(t.seats) > 1, Title: s.shown.Title}
}

// pause runs under mu.
func (t *Team) pause() {
	if t.isPaused {
		return
	}
	t.isPaused = true
	t.onOutcome(t.outcomeOf(t.front, OutcomePaused))
}
