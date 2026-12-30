package chat

import (
	"context"
	"fmt"
	"log/slog"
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
	// place is where the last message sent the agent.
	place Place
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
	shelf     skillShelf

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
		now: time.Now, onChange: func(Change) {}, open: newTalk(),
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
		Revision: c.revision, ID: t.summary.ID, Title: t.summary.Title,
		Turn: t.transcript.turn, Failure: t.transcript.failure, Context: t.transcript.contextUse(),
	}
	if snapshot.Turn != TurnIdle {
		snapshot.SessionID = t.place.SessionID
	}
	return snapshot
}

// Send begins a turn. It returns once the message is saved and on its way; what
// comes of it is heard with OnChanged. After an error nothing was sent.
//
//	err := chats.Send(ctx, chat.Message{Text: "The disk is full.", Place: place})
func (c *Conversations) Send(ctx context.Context, message Message) error {
	c.serial.Lock()
	defer c.serial.Unlock()
	if err := checkText(message.Text); err != nil {
		return err
	}
	t, err := c.idleTalk()
	if err != nil {
		return err
	}
	spec, err := c.specFor(t)
	if err != nil {
		return err
	}
	asked, err := c.questionOf(ctx, message)
	if err != nil {
		return err
	}
	return c.begin(ctx, t, spec, c.summaryAfter(t, message.Text), asked)
}

// summaryAfter is the summary of the chat once the text is sent.
func (c *Conversations) summaryAfter(t *talk, text string) Summary {
	summary := t.summary
	summary.UpdatedAt = c.now().UnixMilli()
	if summary.Title == "" {
		summary.Title = titleOf(text)
	}
	return summary
}

// question is a message that is ready to be sent.
type question struct {
	Message
	// skill is the one the message begins with, or empty.
	skill string
	line  []byte
}

func (c *Conversations) questionOf(ctx context.Context, message Message) (question, error) {
	skill := c.chosenSkill(ctx, message.Text)
	line, err := messageLine(message, skill)
	return question{Message: message, skill: skill, line: line}, err
}

func checkText(text string) error {
	if strings.TrimSpace(text) == "" {
		return ErrEmptyMessage
	}
	if len(text) > MaxMessageBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrMessageTooLong, len(text), MaxMessageBytes)
	}
	return nil
}

// idleTalk returns the open chat when the user can send, without a process that was
// refused.
func (c *Conversations) idleTalk() (*talk, error) {
	c.mu.Lock()
	t, isRefused := c.open, c.open.isRefused
	isClosed, turn := c.isClosed, t.transcript.turn
	c.mu.Unlock()
	switch {
	case isClosed:
		return nil, fmt.Errorf("%w: Pegasus is closing", ErrNotStarted)
	case turn != TurnIdle:
		return nil, ErrAnswering
	case isRefused:
		c.endProcess(t)
	}
	return t, nil
}

func (c *Conversations) specFor(t *talk) (processSpec, error) {
	programs, err := c.programs.Programs()
	if err != nil {
		return processSpec{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	spec, err := launchSpec(t.summary.ID, t.isKnown, programs, c.directory)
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
	ctx context.Context, t *talk, spec processSpec, summary Summary, asked question,
) error {
	if err := c.store.Save(ctx, summary, []Item{c.nextQuestion(t, asked)}); err != nil {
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
	t.summary, t.place = summary, asked.Place
	t.transcript.ask(asked.Text, asked.skill)
	c.publish(t)
	t.process.send(asked.line)
	return nil
}

func (c *Conversations) nextQuestion(t *talk, asked question) Item {
	c.mu.Lock()
	defer c.mu.Unlock()
	item := questionItem(asked.Text, asked.skill)
	item.Position = len(t.transcript.items)
	return item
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
	t.process = started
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
	t.isKnown = t.isKnown || event.Kind == EventReady
	switch {
	case t.isRefused:
	case !t.transcript.take(event):
		t.isRefused = true
		t.process.kill()
	case event.Kind == EventTurnEnded:
		t.process.settle()
		t.process.send(contextLine())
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

// bury ends the turn that the process left open.
func (c *Conversations) bury(t *talk, printed string) {
	c.mu.Lock()
	t.process, t.isRefused = nil, false
	t.isKnown = isKnownAfter(printed, t)
	if t.transcript.turn == TurnIdle {
		c.mu.Unlock()
		return
	}
	t.transcript.endTurn(t.failureOfExit(printed))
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

// Stop ends the answer and returns at once. The chat can go on after it.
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
