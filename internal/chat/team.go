package chat

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// AgentNumber tells the agents of the chat apart, from 1 to MaxAgents. 0 is nobody.
//
//	snapshot, err := team.SelectAgent(chat.AgentNumber(2))
type AgentNumber int

// String returns the number, and nothing for nobody.
//
//	chat.AgentNumber(2).String() // "2"
func (n AgentNumber) String() string {
	if n == 0 {
		return ""
	}
	return strconv.Itoa(int(n))
}

// name is what the agents call each other. 0 stands for Pegasus.
func (n AgentNumber) name() string {
	if n == 0 {
		return "Pegasus"
	}
	return "Agent " + n.String()
}

const (
	// MaxAgents is how many agents the chat can have. Each spends the plan of the user.
	MaxAgents = 4
	// MaxUnattendedMessages is how many messages the agents send each other before they
	// wait for the user, who may not be watching.
	MaxUnattendedMessages = 20
	// MaxAgentMessageBytes is the longest message between agents.
	MaxAgentMessageBytes = 16 * 1024
)

// What the user cannot do with the agents.
var (
	// ErrOneAgentOnly means that the user did not turn on several agents.
	ErrOneAgentOnly = errors.New("the chat has one agent: expected several agents to be turned on")
	// ErrTooManyAgents means that there are MaxAgents.
	ErrTooManyAgents = errors.New("too many agents in the chat")
	// ErrUnknownAgent means that no open agent has the number.
	ErrUnknownAgent = errors.New("no such agent in the chat")
	// ErrLastAgent means that the chat would be left without one.
	ErrLastAgent = errors.New("the last agent of the chat stays open")
)

// DoorKeeper lets the process of an agent in as that agent and no other.
//
//	door, err := keeper.OpenDoor(colleague)
type DoorKeeper interface {
	OpenDoor(colleague *Colleague) (Door, error)
}

// Door is a socket for one agent.
//
//	defer door.Close()
type Door interface {
	// Socket is the path that the relay connects to.
	Socket() string
	// Close waits for the last call that came through it.
	Close()
}

// Team is the agents of the chat, one of them in front of the user. Each has a chat and
// a process of its own. There is one agent until SetSeveral, and its process hears nothing
// of a team.
//
//	team := chat.NewTeam(newChats, doors)
//	defer team.Close()
type Team struct {
	newChats func() *Conversations
	doors    DoorKeeper
	onChange func(Change)
	onAgents func()
	// onCompact hears of every agent.
	onCompact func()
	// onOutcome is set by OnOutcome.
	onOutcome func(Outcome)

	// serial orders what the user does with the agents. mu guards the state. It is taken
	// while a Conversations tells of a change, so none is called while it is held.
	serial    sync.Mutex
	mu        sync.Mutex
	isSeveral bool
	seats     []*seat
	front     *seat
	// engine is what the user chose with their last message, for every agent without one
	// of its own, and for those opened later too.
	engine Engine
	// canOpen is whether agents can open others, as the user chose.
	canOpen bool
	// closed has what the user closed, by its number, until another agent gets that.
	closed map[AgentNumber]closedSeat
	// cameBack has who came back beside the last chat the user opened, until they write.
	cameBack []AgentNumber
	// unattended counts the messages between agents since the user last wrote.
	unattended int
	// isPaused is set when they reached MaxUnattendedMessages.
	isPaused bool
	// isHalted is set by StopAll, until the user writes again.
	isHalted bool

	// keeper is nil until the agents are kept for the next start.
	keeper openAgentsKeeper
	// unsaved wakes the goroutine that keeps them, which ends with ended.
	unsaved chan struct{}
	ended   <-chan struct{}
	// news wakes the goroutine that carries the letters, which ends with quit.
	news    chan struct{}
	quit    context.CancelFunc
	carrier sync.WaitGroup
}

// seat is one agent.
type seat struct {
	number AgentNumber
	chats  *Conversations
	// openedBy is the agent that opened it, and nobody when the user did.
	openedBy AgentNumber
	// own is the engine that was chosen for this agent alone, and nil while it has the
	// one of the user.
	own *Engine
	// door is nil until the first process. Only the start of a process and the end of the
	// seat touch it, one after the other.
	door Door
	// isDoorOfSeveral is whether the door was opened for one of several agents.
	isDoorOfSeveral bool
	// shown is the last that was heard of its chat, without the items.
	shown Snapshot
	// isStopped is set when the user stopped its answer. Only they can wake it then.
	isStopped bool
	// isResting is set for an agent that came back with something left to do, until the
	// user lets it go on or its next turn begins.
	isResting bool
	// sending counts the messages of the user on their way to it. Letters wait for them.
	sending int
	// hasEnded is set from the end of a turn until its answers are sent.
	hasEnded bool
	inbox    []letter
	// reading has the letters that are on their way to its process, which takes seconds to
	// start.
	reading []letter
	// awaits has the agents it asked, and owes the ones that asked it.
	awaits, owes map[AgentNumber]bool
	asked        request
}

// NewTeam returns a team of one agent, with nothing started. newChats makes the chats of
// one agent, all over the same store.
//
//	team := chat.NewTeam(func() *chat.Conversations { return chat.NewConversations(programs, store, folder) }, doors)
func NewTeam(newChats func() *Conversations, doors DoorKeeper) *Team {
	ctx, quit := context.WithCancel(context.Background())
	t := &Team{
		newChats: newChats, doors: doors, onChange: func(Change) {}, onAgents: func() {}, onCompact: func() {},
		onOutcome: func(Outcome) {},
		news:      make(chan struct{}, 1), quit: quit, unsaved: make(chan struct{}, 1), ended: ctx.Done(),
		canOpen: true, closed: map[AgentNumber]closedSeat{},
	}
	t.front = t.newSeat(1)
	t.seats = []*seat{t.front}
	t.carrier.Go(func() { t.carryLetters(ctx) })
	return t
}

// newSeat can run under mu: nobody else knows the chats it makes.
func (t *Team) newSeat(number AgentNumber) *seat {
	s := &seat{number: number, chats: t.newChats(), awaits: map[AgentNumber]bool{}, owes: map[AgentNumber]bool{}}
	s.chats.engine = t.engine
	s.chats.agent = number
	s.chats.join = func() (membership, error) { return t.join(s) }
	s.chats.OnChanged(func(change Change) { t.hear(s, change) })
	s.chats.OnCompacted(func() { t.onCompact() })
	s.shown = s.chats.Current()
	return s
}

// OnChanged sets who hears of the changes in the chats of all agents, in order for each.
// It must not block nor call the Team. Call it before anything else.
//
//	team.OnChanged(func(change chat.Change) { emit("chat:changed", change) })
func (t *Team) OnChanged(listener func(Change)) { t.onChange = listener }

// OnAgentsChanged sets who hears that Status would answer something else. The same rules
// count as for OnChanged.
//
//	team.OnAgentsChanged(func() { emit("chat:agents-changed") })
func (t *Team) OnAgentsChanged(listener func()) { t.onAgents = listener }

// OnCompacted sets who hears that the chat of an agent was summed up. The same rules
// count as for OnChanged.
//
//	team.OnCompacted(rules.Repeat)
func (t *Team) OnCompacted(listener func()) { t.onCompact = listener }

// join opens the door of an agent before its first process, and another one before the
// first that has other agents beside it, or has none anymore.
func (t *Team) join(s *seat) (membership, error) {
	t.mu.Lock()
	isSeveral, canOpen := t.isSeveral, t.canOpen && s.openedBy == 0
	t.mu.Unlock()
	if s.isDoorOfSeveral != isSeveral {
		s.closeDoor()
	}
	if s.door == nil {
		door, err := t.doors.OpenDoor(&Colleague{team: t, seat: s, isOneOfSeveral: isSeveral})
		if err != nil {
			return membership{}, err
		}
		s.door, s.isDoorOfSeveral = door, isSeveral
	}
	return membership{
		number: s.number, isOneOfSeveral: isSeveral, socket: s.door.Socket(), canOpen: canOpen,
	}, nil
}

func (s *seat) closeDoor() {
	if s.door != nil {
		s.door.Close()
		s.door = nil
	}
}

// hear takes a change of one chat.
func (t *Team) hear(s *seat, change Change) {
	isNews, hasEnded, outcome := t.note(s, change.Snapshot)
	t.onChange(change)
	if isNews {
		t.noteAgents()
	}
	if outcome != nil {
		t.onOutcome(*outcome)
	}
	if hasEnded {
		t.wake()
	}
}

// note keeps what a chat shows now and says what that changes for the agents.
func (t *Team) note(s *seat, now Snapshot) (isNews, hasEnded bool, outcome *Outcome) {
	t.mu.Lock()
	defer t.mu.Unlock()
	hasEnded = s.shown.Turn != TurnIdle && now.Turn == TurnIdle
	isNews = s.shown.Turn != now.Turn || s.shown.Title != now.Title
	s.hasEnded = s.hasEnded || hasEnded
	s.isResting = s.isResting && now.Turn == TurnIdle
	s.shown = now
	s.shown.Items = nil
	if hasEnded {
		outcome = t.settle(s)
	}
	return isNews, hasEnded, outcome
}

// AgentState is what an agent of the chat does.
//
//	if agent.State == chat.AgentWaiting { sayForWhom(agent.WaitsFor) }
type AgentState string

// The states of an agent. That one waits for an approval is known to the approvals.
const (
	// AgentReady: nobody asked it anything yet.
	AgentReady   AgentState = "ready"
	AgentWorking AgentState = "working"
	// AgentWaiting: it goes on when the agents of WaitsFor answered.
	AgentWaiting AgentState = "waiting"
	AgentDone    AgentState = "done"
	// AgentStopped: the user stopped it.
	AgentStopped AgentState = "stopped"
	// AgentCutOff: Pegasus closed in the middle of its turn.
	AgentCutOff AgentState = "cut_off"
	// AgentFailed: its last answer ended early.
	AgentFailed AgentState = "failed"
	// AgentPaused: it has messages that wait for the user to let the agents go on.
	AgentPaused AgentState = "paused"
)

// Agent is one agent as the user sees it.
//
//	chat.Agent{Number: 2, Title: "Compare with web-prod-2", State: chat.AgentWorking}
type Agent struct {
	Number AgentNumber `json:"number"`
	// Title is the one of its chat, and empty before the first message.
	Title    string        `json:"title"`
	State    AgentState    `json:"state"`
	WaitsFor []AgentNumber `json:"waitsFor"`
	// OpenedBy is the agent that opened it, and 0 when the user did.
	OpenedBy AgentNumber `json:"openedBy"`
	// OwnEngine is nil while it has the engine that the user chose for all.
	OwnEngine *Engine `json:"ownEngine"`
	// Sessions are the terminals it works in, which the Team does not know.
	Sessions []session.ID `json:"sessions"`
	// Client is how its requests name it, which the Team does not know either. Empty until
	// it came.
	Client session.OwnerID `json:"client"`
}

// Status is all agents of the chat.
//
//	if team.Status().IsPaused { askTheUser() }
type Status struct {
	// IsSeveral is whether the user turned on several agents.
	IsSeveral bool `json:"isSeveral"`
	IsPaused  bool `json:"isPaused"`
	// IsResting is whether agents that came back wait until the user lets them go on.
	IsResting bool `json:"isResting"`
	// CanOpen is whether an agent can open others.
	CanOpen bool        `json:"canOpen"`
	Front   AgentNumber `json:"front"`
	Max     int         `json:"max"`
	// Agents are in the order of their numbers.
	Agents []Agent `json:"agents"`
	// CameBack are the agents that came back with the chat the user opened last. It is
	// empty once the user wrote.
	CameBack []AgentNumber `json:"cameBack"`
	// Closed are the agents that ReopenAgent can bring back.
	Closed []AgentNumber `json:"closed"`
}

// Status returns the agents of the chat.
//
//	status := team.Status()
func (t *Team) Status() Status {
	t.mu.Lock()
	defer t.mu.Unlock()
	status := Status{
		IsSeveral: t.isSeveral, IsPaused: t.isPaused, CanOpen: t.canOpen, Front: t.front.number,
		Max: MaxAgents, Agents: []Agent{}, Closed: numbersIn(t.closed),
		CameBack: append([]AgentNumber{}, t.cameBack...),
	}
	for _, s := range t.seats {
		status.IsResting = status.IsResting || s.isResting
		status.Agents = append(status.Agents, Agent{
			Number: s.number, Title: s.shown.Title, State: t.stateOf(s), WaitsFor: numbersIn(s.awaits),
			OpenedBy: s.openedBy, OwnEngine: s.own, Sessions: []session.ID{},
		})
	}
	return status
}

// stateOf runs under mu.
func (t *Team) stateOf(s *seat) AgentState {
	switch failure := s.shown.Failure; {
	case s.shown.Turn != TurnIdle:
		return AgentWorking
	case s.isStopped || failure != nil && failure.Kind == FailureStopped:
		return AgentStopped
	case s.shown.IsCutOff:
		return AgentCutOff
	case (t.isPaused || s.isResting) && len(s.inbox) > 0:
		return AgentPaused
	case failure != nil:
		return AgentFailed
	default:
		return s.restingState()
	}
}

// restingState is the one of an agent whose last turn ended well. One that is about to
// read letters works already.
func (s *seat) restingState() AgentState {
	switch {
	case len(s.reading) > 0 || len(s.inbox) > 0 && !s.isStopped:
		return AgentWorking
	case len(s.awaits) > 0:
		return AgentWaiting
	case s.shown.Title == "":
		return AgentReady
	default:
		return AgentDone
	}
}

func numbersIn[V any](set map[AgentNumber]V) []AgentNumber {
	numbers := make([]AgentNumber, 0, len(set))
	for number := range set {
		numbers = append(numbers, number)
	}
	slices.Sort(numbers)
	return numbers
}

// seatOf runs under mu and returns nil when nobody has the number.
func (t *Team) seatOf(number AgentNumber) *seat {
	for _, s := range t.seats {
		if s.number == number {
			return s
		}
	}
	return nil
}
