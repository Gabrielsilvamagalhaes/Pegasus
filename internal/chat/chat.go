// Package chat is the conversation with the agent inside the window. It runs the
// `claude` of the user as a process that can do nothing but call the tools of
// Pegasus, reads what it prints and keeps earlier conversations. It never sees the
// account the user signed in with, and logs nothing of what is said.
package chat

import (
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// ID identifies a chat. It is a UUID and also the session ID of Claude Code, by
// which an earlier chat goes on.
//
//	snapshot, err := chats.Open(ctx, chat.ID("550e8400-e29b-41d4-a716-446655440000"))
type ID string

// ItemKind is what a line of a chat is.
//
//	if item.Kind == chat.KindCommand { showInTheTerminal(item.SessionID) }
type ItemKind string

// The kinds of items.
const (
	KindUser ItemKind = "user"
	// KindAgent is a text of the agent, in Markdown.
	KindAgent ItemKind = "agent"
	// KindCommand is a command the agent asked for with run_command.
	KindCommand ItemKind = "command"
	// KindQuery is a query of a database the agent asked for with query_database.
	KindQuery ItemKind = "query"
	// KindTool is a call of any other tool of Pegasus.
	KindTool ItemKind = "tool"
	// KindToAgent is a message to another agent of the chat, whose number is in Tool.
	KindToAgent ItemKind = "to_agent"
	// KindFromAgent is a message of another agent, whose number is in Tool, or of
	// Pegasus itself, with no number.
	KindFromAgent ItemKind = "from_agent"
	// KindRules is the agent reading the AGENTS.md of the user for a host, whose name is in
	// Text and whose ID is in Tool.
	KindRules ItemKind = "rules"
	// KindOpenedAgent is an agent that this one opened, whose number is in Tool once it
	// is known. Text is its first work.
	KindOpenedAgent ItemKind = "opened_agent"
)

// ItemState is how far an item is.
//
//	if item.State == chat.StateDenied { sayThatItDidNotRun() }
type ItemState string

// The states of an item. Texts have the first two alone.
const (
	// StateRunning: the text is being written, or the call has no answer yet.
	StateRunning ItemState = "running"
	StateDone    ItemState = "done"
	// StateStillRunning: the command outlasted its call and goes on in the terminal.
	StateStillRunning ItemState = "still_running"
	// StateDenied: the user said no.
	StateDenied ItemState = "denied"
	// StateUnanswered: the user did not answer the request in time.
	StateUnanswered ItemState = "unanswered"
	// StateTakenOver: the user took control of the terminal.
	StateTakenOver ItemState = "taken_over"
	// StateFailed: Pegasus refused the call or could not carry it out.
	StateFailed ItemState = "failed"
	// StateInterrupted: the user cut the call off. What it began can still run.
	StateInterrupted ItemState = "interrupted"
	// StateUnfinished: the answer ended before the end of the call was known.
	StateUnfinished ItemState = "unfinished"
	// StateRemoved: the rules of KindRules do not count any more, for the user removed them.
	StateRemoved ItemState = "removed"
)

// Item is one line of a chat, in the order of Position.
//
//	chat.Item{Kind: chat.KindCommand, Text: "df -h /var", SessionID: id, State: chat.StateRunning}
type Item struct {
	// Position counts from 0 and identifies the item in its chat.
	Position int       `json:"position"`
	Kind     ItemKind  `json:"kind"`
	State    ItemState `json:"state"`
	// Text is what was said, the command with nothing hidden in it, or the file of a
	// transfer.
	Text string `json:"text"`
	// Attachments are the files the user sent with the text, and nil without any.
	Attachments Attachments `json:"attachments"`
	// Tool is the name of the tool, without the one of the server. For what the user
	// said it is the skill they chose, or empty, and for KindToAgent and KindFromAgent
	// the number of the other agent. For KindRules it is the ID of the host.
	Tool string `json:"tool"`
	// SessionID is the terminal the call was for, or empty.
	SessionID session.ID `json:"sessionId"`
	// ExitCode is nil until the command completed.
	ExitCode *int `json:"exitCode"`
	// ConnectionID is the database the call was for, or empty, and Database what the agent
	// named there.
	ConnectionID database.ID `json:"connectionId"`
	Database     string      `json:"database"`
	// RowCount is nil until the query returned its rows.
	RowCount *int `json:"rowCount"`
	// Engine is what an opened agent began with. It is empty for the one of the user, and
	// for every other kind.
	Engine Engine `json:"engine"`
}

// Turn is whose turn it is, and what the agent does with its own.
//
//	if snapshot.Turn != chat.TurnIdle { letTheUserStop() }
type Turn string

// The turns.
const (
	// TurnIdle: the agent waits for the user.
	TurnIdle Turn = "idle"
	// TurnWorking: the agent answers.
	TurnWorking Turn = "working"
	// TurnRetrying: the model did not answer, and Claude Code asks it again.
	TurnRetrying Turn = "retrying"
	// TurnStopping: the user stopped the answer, which has not ended yet.
	TurnStopping Turn = "stopping"
)

// Place is where the agent should work: the tab the user chose. The server chooses
// the directory, so it is data and nothing to trust.
//
//	chat.Place{HostID: saved.ID, HostName: saved.Name, Directory: "/srv/app"}
type Place struct {
	// SessionID is the terminal of the tab.
	SessionID session.ID
	HostID    host.ID
	HostName  string
	Directory string
}

// Message is what the user sends. Place is empty when no tab was chosen.
//
//	err := chats.Send(ctx, chat.Message{Text: "The disk is full.", Place: place})
type Message struct {
	// Text can be empty when there are Attachments.
	Text        string
	Attachments []attachment.Content
	Place       Place
	// Engine answers this message. Another one than before takes over the same chat.
	Engine Engine
}

// Summary is a chat in the list of earlier ones.
//
//	chat.Summary{ID: id, Title: "The disk is full.", UpdatedAt: 1767000000000}
type Summary struct {
	ID    ID     `json:"id"`
	Title string `json:"title"`
	// UpdatedAt is when the user last wrote in it, in milliseconds since 1970.
	UpdatedAt int64 `json:"updatedAt"`
	// Agents is how many come back with it when the user has several, itself among them.
	Agents int `json:"agents"`
}

// ContextUse is how much of what the agent can keep in mind a chat takes, in tokens.
// Claude Code sums up the chat by itself when little is left.
//
//	chat.ContextUse{Used: 48000, Window: 200000}
type ContextUse struct {
	Used   int `json:"used"`
	Window int `json:"window"`
}

// Snapshot is all there is to show of the open chat.
//
//	snapshot := chats.Current()
type Snapshot struct {
	// Revision grows with every change, so that one that was on its way when this was
	// read is told from a newer one.
	Revision int64 `json:"revision"`
	// Agent is whose chat it is.
	Agent   AgentNumber `json:"agent"`
	ID      ID          `json:"id"`
	Title   string      `json:"title"`
	Turn    Turn        `json:"turn"`
	Failure *Failure    `json:"failure"`
	// IsCutOff is whether Pegasus closed in the middle of the last turn. The next one ends
	// that.
	IsCutOff bool   `json:"isCutOff"`
	Items    []Item `json:"items"`
	// Waiting has what the user sent and the agent did not read yet, the oldest first.
	Waiting []WaitingMessage `json:"waiting"`
	// Context is nil until the first answer since the chat was opened.
	Context *ContextUse `json:"context"`
	// SessionID is the terminal the user chose for the answer that is given now, and
	// empty between answers.
	SessionID session.ID `json:"-"`
}

// Growth is a piece of text to add to the item at Position.
//
//	chat.Growth{Position: 3, Text: " is full"}
type Growth struct {
	Position int    `json:"position"`
	Text     string `json:"text"`
}

// Change is what is new in the open chat. Items has only those that changed.
//
//	chats.OnChanged(func(change chat.Change) { emit("chat:changed", change) })
type Change struct {
	Snapshot
	Growth *Growth `json:"growth"`
}

// What Send refuses. Nothing of the message was sent then.
var (
	// ErrAnswering means that the agent has not finished an answer that nothing can be
	// added to.
	ErrAnswering = errors.New("the agent still answers: expected the end of its turn")
	// ErrEmptyMessage means that there is nothing to send.
	ErrEmptyMessage = errors.New("empty message: expected text or a file")
	// ErrMessageTooLong means more than MaxMessageBytes.
	ErrMessageTooLong = errors.New("message too long")
	// ErrUnknownChat means that no chat has the ID.
	ErrUnknownChat = errors.New("no such chat")
	// ErrNotStarted means that `claude` could not be started, or ended right away.
	ErrNotStarted = errors.New("claude did not start")
)

// MaxMessageBytes is the longest message that can be sent.
const MaxMessageBytes = 100 * 1024
