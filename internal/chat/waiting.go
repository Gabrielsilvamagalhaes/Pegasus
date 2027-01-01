package chat

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"
	"uuid"
)

// WaitingID identifies a message that waits to be read, for as long as it waits.
//
//	message, err := chats.TakeBack(ctx, snapshot.Waiting[0].ID)
type WaitingID string

// WaitingMessage is what the user sent while the agent worked and the agent did not read
// yet. It reads it at its next step, and one with a skill once its answer ended.
//
//	chat.WaitingMessage{ID: id, Text: "Leave /var/log alone."}
type WaitingMessage struct {
	ID          WaitingID   `json:"id"`
	Text        string      `json:"text"`
	Attachments Attachments `json:"attachments"`
	// Skill is the one the message begins with, or empty.
	Skill string `json:"skill"`
	// IsUrgent is set when the user wants it read now, whatever that interrupts.
	IsUrgent bool `json:"isUrgent"`
	// IsReturned is set when the answer ended without reading it. Nobody is going to, so
	// whoever shows the chat takes it back.
	IsReturned bool `json:"isReturned"`
}

// MaxWaiting is how many messages can wait for an agent at a time.
const MaxWaiting = 10

// recallLimit is how long Claude Code may take to give a message back, which it does at
// once.
const recallLimit = 5 * time.Second

var (
	// ErrAlreadyRead means that the message no longer waits.
	ErrAlreadyRead = errors.New("the message does not wait: the agent read it or it was taken back")
	// ErrTooManyWaiting means that MaxWaiting messages wait.
	ErrTooManyWaiting = errors.New("too many messages wait for the agent")
)

// waitingMessage is a message in the queue of Claude Code, or one that came back from it.
type waitingMessage struct {
	shown   WaitingMessage
	message Message
	// sentAs is the ID it has for Claude Code, which takes each only once.
	sentAs string
	// isRecalled is set when the user wants it back.
	isRecalled bool
	// settled is closed once it is out of the queue, read or not.
	settled chan struct{}
}

func newWaitingMessage(message Message, skill string) *waitingMessage {
	return &waitingMessage{message: message, settled: make(chan struct{}), shown: WaitingMessage{
		ID: WaitingID(uuid.NewV4().String()), Text: message.Text, Attachments: filesOf(message.Attachments), Skill: skill,
	}}
}

// line writes the message anew, with an ID of its own.
func (w *waitingMessage) line() ([]byte, error) {
	w.sentAs = uuid.NewV4().String()
	written := messageHead{id: w.sentAs, skill: w.shown.Skill, isUrgent: w.shown.IsUrgent}
	return messageLine(w.message, written)
}

// giveBack tells that the agent is not going to read it.
func (w *waitingMessage) giveBack() {
	if !w.shown.IsReturned {
		w.shown.IsReturned, w.shown.IsUrgent = true, false
		close(w.settled)
	}
}

// queue hands a message to an agent that works, and reports false when it does not.
func (c *Conversations) queue(message Message, skill string) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.open
	switch {
	case t.transcript.turn == TurnIdle:
		return false, nil
	case t.transcript.turn == TurnStopping || t.process == nil:
		return false, ErrAnswering
	case len(t.waiting) >= MaxWaiting:
		return false, fmt.Errorf("%w: expected at most %d", ErrTooManyWaiting, MaxWaiting)
	}
	waiting := newWaitingMessage(message, skill)
	line, err := waiting.line()
	if err != nil {
		return false, err
	}
	t.waiting = append(t.waiting, waiting)
	t.process.send(line)
	c.publish(t)
	return true, nil
}

// TakeBack takes a message back that the agent did not read, or fails with
// ErrAlreadyRead. It waits for Claude Code to say which.
//
//	message, err := chats.TakeBack(ctx, snapshot.Waiting[0].ID)
func (c *Conversations) TakeBack(ctx context.Context, id WaitingID) (Message, error) {
	waiting, err := c.recall(id)
	if err != nil {
		return Message{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, recallLimit)
	defer cancel()
	select {
	case <-waiting.settled:
	case <-ctx.Done():
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !waiting.shown.IsReturned || !c.open.drop(waiting) {
		return Message{}, ErrAlreadyRead
	}
	c.publish(c.open)
	return waiting.message, nil
}

func (c *Conversations) recall(id WaitingID) (*waitingMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	waiting := c.open.waitingWith(id)
	if waiting == nil {
		return nil, ErrAlreadyRead
	}
	waiting.isRecalled = true
	if !waiting.shown.IsReturned {
		c.open.process.send(withdrawLine(waiting.sentAs))
	}
	return waiting, nil
}

// SendNow has the agent read a message at once, and returns before it does. That ends
// the step the agent is at, but not what already runs on the server. The other messages go
// on waiting.
//
//	err := chats.SendNow(snapshot.Waiting[0].ID)
func (c *Conversations) SendNow(id WaitingID) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	t := c.open
	waiting := t.waitingWith(id)
	if waiting == nil || waiting.shown.IsReturned || t.transcript.turn == TurnStopping {
		return ErrAlreadyRead
	}
	if waiting.shown.IsUrgent {
		return nil
	}
	// Once it is out of the queue it goes again, in front of all. Sent twice at once, the
	// agent could read it twice.
	waiting.shown.IsUrgent, t.transcript.isCut = true, true
	t.process.send(withdrawLine(waiting.sentAs))
	c.publish(t)
	return nil
}

func (t *talk) waitingWith(id WaitingID) *waitingMessage {
	return t.firstWaiting(func(w *waitingMessage) bool { return w.shown.ID == id })
}

// firstWaiting returns nil when there is none.
func (t *talk) firstWaiting(isWanted func(*waitingMessage) bool) *waitingMessage {
	if at := slices.IndexFunc(t.waiting, isWanted); at >= 0 {
		return t.waiting[at]
	}
	return nil
}

func (t *talk) drop(gone *waitingMessage) bool {
	before := len(t.waiting)
	t.waiting = slices.DeleteFunc(t.waiting, func(w *waitingMessage) bool { return w == gone })
	return len(t.waiting) < before
}

// letGoOfUnread returns what the chat still has for the user, who finds it in another one
// then. Its process has ended.
func (c *Conversations) letGoOfUnread() []*waitingMessage {
	c.mu.Lock()
	defer c.mu.Unlock()
	unread := c.open.waiting
	c.open.waiting = nil
	return unread
}

func (c *Conversations) hold(unread []*waitingMessage) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.open.waiting = append(c.open.waiting, unread...)
}

// inQueue has the messages that Claude Code still has to read.
func (t *talk) inQueue() []*waitingMessage {
	return slices.DeleteFunc(slices.Clone(t.waiting), func(w *waitingMessage) bool { return w.shown.IsReturned })
}

func (t *talk) shownWaiting() []WaitingMessage {
	shown := make([]WaitingMessage, 0, len(t.waiting))
	for _, waiting := range t.waiting {
		shown = append(shown, waiting.shown)
	}
	return shown
}

// withdrawAll has to come before an interruption: Claude Code would answer what is left
// in its queue right after it (seen in 2.1.358).
func (t *talk) withdrawAll() {
	for _, waiting := range t.inQueue() {
		t.process.send(withdrawLine(waiting.sentAs))
	}
}

// giveBackAll is for a process that reads nothing any more. It says whether there was
// something to give back.
func (t *talk) giveBackAll() bool {
	queued := t.inQueue()
	for _, waiting := range queued {
		waiting.giveBack()
	}
	t.isBetween = false
	return len(queued) > 0
}

// followQueue takes what Claude Code says of a message. It says it of every one, also of
// those that began a turn.
func (c *Conversations) followQueue(t *talk, event Event) {
	t.isQueueTold = true
	waiting := t.firstWaiting(func(w *waitingMessage) bool { return w.sentAs == event.MessageID })
	if waiting == nil || waiting.shown.IsReturned {
		return
	}
	switch event.Kind {
	case EventRead:
		c.noteRead(t, waiting)
	case EventWithdrawn:
		t.noteWithdrawn(waiting)
	}
}

// noteRead moves the message into the chat, to where the agent is now.
func (c *Conversations) noteRead(t *talk, waiting *waitingMessage) {
	t.drop(waiting)
	close(waiting.settled)
	asked := questionItem(waiting.message, waiting.shown.Skill)
	t.place, t.summary, t.isBetween = waiting.message.Place, c.summaryAfter(t, asked), false
	t.transcript.join(asked)
}

func (t *talk) noteWithdrawn(waiting *waitingMessage) {
	isStopping := t.transcript.turn == TurnStopping
	if waiting.shown.IsUrgent && !waiting.isRecalled && !isStopping {
		// The same message was written before, so it cannot fail now.
		if line, err := waiting.line(); err == nil {
			t.process.send(line)
			return
		}
	}
	waiting.giveBack()
	if t.isBetween && len(t.inQueue()) == 0 {
		t.isBetween, t.transcript.turn = false, TurnIdle
		t.process.settle()
	}
}

// goOnWithQueue runs once an answer ended. With messages in its queue Claude Code begins
// the next one by itself, so nobody else may write to it in between.
func (t *talk) goOnWithQueue() {
	wasStopped := t.transcript.failure != nil && t.transcript.failure.Kind == FailureStopped
	switch queued := t.inQueue(); {
	case len(queued) == 0 || wasStopped:
	case t.isQueueTold:
		t.isBetween, t.transcript.turn = true, TurnWorking
	default:
		// An earlier Claude Code does not tell when it reads a message. By now it did, or
		// is about to.
		for _, waiting := range queued {
			t.drop(waiting)
			close(waiting.settled)
			t.transcript.add(questionItem(waiting.message, waiting.shown.Skill))
		}
	}
}
