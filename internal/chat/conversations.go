package chat

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"
	"uuid"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

// ProgramFinder finds `claude` and the relay. *claudecode.Client implements it.
//
//	var programs chat.ProgramFinder = claudecode.NewClient(claudecode.ExecRunner{}, executable)
type ProgramFinder interface {
	Programs() (claudecode.Programs, error)
}

// Store keeps earlier chats. *Repository implements it.
//
//	var store chat.Store = chat.NewRepository(database)
type Store interface {
	Save(ctx context.Context, summary Summary, items []Item) error
	List(ctx context.Context) ([]Summary, error)
	Load(ctx context.Context, id ID) (Summary, []Item, error)
	Delete(ctx context.Context, id ID) error
	// Link and TeamOf keep which chats worked together.
	Link(ctx context.Context, from, to SavedAgent) error
	TeamOf(ctx context.Context, id ID) ([]SavedAgent, error)
}

// saveLimit bounds one write to the store, which holds up what the agent says next.
const saveLimit = 10 * time.Second

// talk is a chat with the process that answers in it, which is nil until the first
// message and after it ended.
type talk struct {
	summary    Summary
	transcript *transcript
	process    *process
	// isKnown is whether Claude Code has the chat, so that it goes on with --resume.
	isKnown bool
	// isRefused is set when the process was killed for what it could do. Nothing it
	// still says counts.
	isRefused bool
	// isStale is set when the next message needs a process that is started anew.
	isStale bool
	// isCutOff is set when Pegasus closed in the middle of the last turn.
	isCutOff bool
	// plugins has the folder of each plugin by name, as the process told last.
	plugins map[string]string
	// place is where the last message sent the agent.
	place Place
	// engine is what the process was started with.
	engine Engine
	// waiting has what the user sent during the answer, in that order, until it is read.
	waiting []*waitingMessage
	// isBetween is set from the end of an answer until the next one, which the messages in
	// the queue of Claude Code begin. It counts as one turn.
	isBetween bool
	// isQueueTold is set once Claude Code said anything of its queue.
	isQueueTold bool
}

// Conversations holds the one open chat and the earlier ones. A chat has at most one
// process, which lives as long as the chat is open: opening another one ends it and
// waits for it, so there is never more than one agent of the chat.
//
//	chats := chat.NewConversations(programs, chat.NewRepository(database), folder)
//	defer chats.Close()
type Conversations struct {
	programs  ProgramFinder
	store     Store
	directory string
	patience  patience
	now       func() time.Time
	onChange  func(Change)
	onCompact func()
	// agent and join are set by the Team these are part of. join tells how the next
	// process is one of several.
	agent AgentNumber
	join  func() (membership, error)
	shelf skillShelf
	// engine is what the next process is started with.
	engine Engine

	// serial orders what the user asks for. mu guards the state and is never held
	// while a process is waited for: its last words need it.
	serial   sync.Mutex
	mu       sync.Mutex
	open     *talk
	revision int64
	isClosed bool
}

// NewConversations returns an empty chat, with nothing started. The processes run in
// directory, which is created for them.
//
//	chats := chat.NewConversations(programs, store, "/home/me/.local/share/pegasus/chat")
func NewConversations(programs ProgramFinder, store Store, directory string) *Conversations {
	return &Conversations{
		programs: programs, store: store, directory: directory, patience: defaultPatience,
		now: time.Now, onChange: func(Change) {}, onCompact: func() {}, open: newTalk(),
		agent: 1, join: func() (membership, error) { return membership{}, nil },
	}
}

func newTalk() *talk {
	return &talk{summary: Summary{ID: ID(uuid.NewV4().String())}, transcript: newTranscript([]Item{})}
}

// OnChanged sets who hears of each change, in order. It must not block nor call the
// Conversations. Call it before the first Send.
//
//	chats.OnChanged(func(change chat.Change) { emit("chat:changed", change) })
func (c *Conversations) OnChanged(listener func(Change)) { c.onChange = listener }

// OnCompacted sets who hears that Claude Code summed up a chat, so that the model has no
// exact words of before any more. The same rules count as for OnChanged.
//
//	chats.OnCompacted(rules.Repeat)
func (c *Conversations) OnCompacted(listener func()) { c.onCompact = listener }

// Current returns the open chat.
//
//	snapshot := chats.Current()
func (c *Conversations) Current() Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	snapshot := c.snapshotOf(c.open)
	snapshot.Items = append([]Item{}, c.open.transcript.items...)
	return snapshot
}

func (c *Conversations) snapshotOf(t *talk) Snapshot {
	snapshot := Snapshot{
		Revision: c.revision, Agent: c.agent, ID: t.summary.ID, Title: t.summary.Title,
		Turn: t.transcript.turn, Failure: t.transcript.failure, Context: t.transcript.contextUse(),
		IsCutOff: t.isCutOff, Waiting: t.shownWaiting(),
	}
	if snapshot.Turn != TurnIdle {
		// The one of an answer that others follow is no news.
		snapshot.SessionID, snapshot.Failure = t.place.SessionID, nil
	}
	return snapshot
}

// Send begins a turn, or leaves the message in Waiting for an agent that works. It returns
// once the message is on its way; what comes of it is heard with OnChanged. After an error
// nothing was sent.
//
//	err := chats.Send(ctx, chat.Message{Text: "The disk is full.", Place: place})
func (c *Conversations) Send(ctx context.Context, message Message) error {
	c.serial.Lock()
	defer c.serial.Unlock()
	if err := checkMessage(message); err != nil {
		return err
	}
	c.choose(message.Engine)
	// Reading the skills can take seconds, which a refused message is not worth.
	if _, err := c.idleTalk(); err != nil && !errors.Is(err, ErrAnswering) {
		return err
	}
	skill := c.chosenSkill(ctx, message.Text)
	if isQueued, err := c.queue(message, skill); isQueued || err != nil {
		return err
	}
	first, err := c.openingOf(message, skill)
	if err != nil {
		return err
	}
	return c.beginTurn(ctx, first)
}

// openingOf is what a message of the user begins its turn with.
func (c *Conversations) openingOf(message Message, skill string) (opening, error) {
	head := messageHead{id: uuid.NewV4().String(), skill: skill, notice: c.cutOffNotice()}
	line, err := messageLine(message, head)
	asked := questionItem(message, skill)
	return opening{written: []Item{asked}, place: &message.Place, line: line}, err
}

// opening is what a turn begins with. It has at least one item.
type opening struct {
	written []Item
	// place is nil when the agent stays where it was sent before.
	place *Place
	// line is all of it for Claude Code.
	line []byte
}

// beginTurn runs under serial.
func (c *Conversations) beginTurn(ctx context.Context, first opening) error {
	t, err := c.idleTalk()
	if err != nil {
		return err
	}
	spec, err := c.specFor(t)
	if err != nil {
		return err
	}
	return c.begin(ctx, t, spec, c.summaryAfter(t, first.written[0]), first)
}

// summaryAfter is the summary of the chat once the item is sent.
func (c *Conversations) summaryAfter(t *talk, item Item) Summary {
	summary := t.summary
	summary.UpdatedAt = c.now().UnixMilli()
	if summary.Title == "" {
		summary.Title = titleOf(item.heading())
	}
	return summary
}

func checkMessage(message Message) error {
	if strings.TrimSpace(message.Text) == "" && len(message.Attachments) == 0 {
		return ErrEmptyMessage
	}
	if len(message.Text) > MaxMessageBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrMessageTooLong, len(message.Text), MaxMessageBytes)
	}
	return message.Engine.check()
}

// idleTalk returns the open chat when the user can send, without a process that was
// refused or is out of date. Claude Code gets the engine at its start, and the next
// process goes on with the same chat.
func (c *Conversations) idleTalk() (*talk, error) {
	c.mu.Lock()
	t, isUnfit := c.open, c.open.isRefused || c.open.isStale || c.open.engine != c.engine
	isClosed, turn := c.isClosed, t.transcript.turn
	c.mu.Unlock()
	switch {
	case isClosed:
		return nil, fmt.Errorf("%w: Pegasus is closing", ErrNotStarted)
	case turn != TurnIdle:
		return nil, ErrAnswering
	case isUnfit:
		c.endProcess(t)
	}
	return t, nil
}

func (c *Conversations) specFor(t *talk) (processSpec, error) {
	programs, err := c.programs.Programs()
	if err != nil {
		return processSpec{}, err
	}
	joined, err := c.join()
	if err != nil {
		return processSpec{}, fmt.Errorf("%w: %w", ErrNotStarted, err)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t.isStale = false
	chat := launch{id: t.summary.ID, isEarlier: t.isKnown, member: joined, engine: c.engine}
	spec, err := launchSpec(chat, programs, c.directory)
	if err != nil {
		return processSpec{}, fmt.Errorf("%w: %w", ErrNotStarted, err)
	}
	spec.patience = c.patience
	spec.onLine = func(line []byte) { c.hear(t, line) }
	spec.onEnd = func(printed string) { c.bury(t, printed) }
	return spec, nil
}

// begin saves before it sends: what was sent and forgotten could not be gone on
// with.
func (c *Conversations) begin(
	ctx context.Context, t *talk, spec processSpec, summary Summary, first opening,
) error {
	if err := c.store.Save(ctx, summary, c.numbered(t, first.written)); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// Claude Code can begin a turn of its own.
	if t.transcript.turn != TurnIdle {
		return ErrAnswering
	}
	if err := t.start(spec); err != nil {
		return err
	}
	t.summary = summary
	t.open(first)
	c.publish(t)
	t.process.send(first.line)
	return nil
}

func (t *talk) open(first opening) {
	if first.place != nil {
		t.place = *first.place
	}
	t.isCutOff = false
	t.transcript.begin(first.written)
}

// numbered gives the items the positions they get in the chat.
func (c *Conversations) numbered(t *talk, written []Item) []Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	numbered := slices.Clone(written)
	for index := range numbered {
		numbered[index].Position = len(t.transcript.items) + index
	}
	return numbered
}

// start does nothing while the process of the last message still runs.
func (t *talk) start(spec processSpec) error {
	if t.process != nil {
		return nil
	}
	started, err := startProcess(spec)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotStarted, err)
	}
	t.process, t.engine = started, spec.engine
	return nil
}

// publish tells what changed and returns the items, to save them. The caller holds
// mu, so changes are heard in the order of their revisions.
func (c *Conversations) publish(t *talk) []Item {
	c.revision++
	change := Change{Snapshot: c.snapshotOf(t)}
	change.Items, change.Growth = t.transcript.takeChanges()
	c.onChange(change)
	return change.Items
}

// hear takes a line of the process.
func (c *Conversations) hear(t *talk, line []byte) {
	events := ReadStreamLine(line)
	if len(events) == 0 {
		return
	}
	c.mu.Lock()
	if t.isRefused {
		c.mu.Unlock()
		return
	}
	for _, event := range events {
		c.follow(t, event)
	}
	items, summary := c.publish(t), t.summary
	c.mu.Unlock()
	c.save(summary, items)
}

func (c *Conversations) follow(t *talk, event Event) {
	if event.Kind == EventReady {
		t.isKnown, t.plugins = true, event.Plugins
	}
	switch {
	case t.isRefused:
	case !t.transcript.take(event):
		t.isRefused = true
		t.process.kill()
	case event.Kind == EventCompacted:
		c.onCompact()
	case event.Kind == EventTurnEnded:
		t.process.settle()
		t.process.send(contextLine())
		t.goOnWithQueue()
	case event.isOfQueue():
		c.followQueue(t, event)
	}
}

// save keeps what was said. The chat goes on without it.
func (c *Conversations) save(summary Summary, items []Item) {
	if len(items) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), saveLimit)
	defer cancel()
	if err := c.store.Save(ctx, summary, items); err != nil {
		slog.Error("chat_save_failed", "chat_id", summary.ID, "error", err.Error())
	}
}

// bury ends the turn that the process left open. What it did not read comes back.
func (c *Conversations) bury(t *talk, printed string) {
	c.mu.Lock()
	t.process, t.isRefused = nil, false
	t.isKnown = isKnownAfter(printed, t)
	isNews := t.giveBackAll()
	if t.transcript.turn == TurnIdle && !isNews {
		c.mu.Unlock()
		return
	}
	if t.transcript.turn != TurnIdle {
		t.transcript.endTurn(t.failureOfExit(printed))
	}
	items, summary := c.publish(t), t.summary
	c.mu.Unlock()
	c.save(summary, items)
}

// isKnownAfter corrects the guess about a chat that got no answer: Claude Code may or
// may not have kept its first message.
func isKnownAfter(printed string, t *talk) bool {
	switch {
	case strings.Contains(printed, "already in use"):
		return true
	case strings.Contains(printed, "No conversation found") && !t.transcript.isAnswered():
		return false
	default:
		return t.isKnown
	}
}

func (t *talk) failureOfExit(printed string) *Failure {
	switch failure := classifyExit(printed); {
	case t.transcript.turn == TurnStopping:
		return &Failure{Kind: FailureStopped}
	case t.transcript.refusal != nil:
		return t.transcript.refusal
	case failure.Kind == FailureForgotten && !t.transcript.isAnswered():
		return &Failure{Kind: FailureEnded}
	default:
		return failure
	}
}

// Stop ends the answer and returns at once. The chat can go on after it. What the agent
// did not read yet is returned and begins nothing.
//
//	chats.Stop()
func (c *Conversations) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.open
	if t.process == nil || t.transcript.turn == TurnIdle || t.transcript.turn == TurnStopping {
		return
	}
	t.transcript.turn = TurnStopping
	t.withdrawAll()
	t.process.interrupt()
	c.publish(t)
}

// endProcess ends the process of the chat and waits for it. The caller holds serial,
// so no other one starts meanwhile.
func (c *Conversations) endProcess(t *talk) {
	c.mu.Lock()
	running := t.process
	if running != nil && t.transcript.turn != TurnIdle {
		t.transcript.turn = TurnStopping
	}
	c.mu.Unlock()
	if running != nil {
		running.stop()
	}
}
