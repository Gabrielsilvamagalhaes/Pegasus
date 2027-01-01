// Package approval holds what the agent wants to do until the user says yes or
// no. It knows neither how the user is asked nor what is approved.
package approval

import (
	"errors"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Limits of what waits for the user, all agents together. They keep an agent in
// a loop from filling the screen.
const (
	// MaxPendingPerSession and MaxPending count the requests that wait.
	MaxPendingPerSession = 1
	MaxPending           = 8
	// DefaultTimeout is how long a request waits for an answer, unless the user
	// chose another time with TimeoutSetting.
	DefaultTimeout = 5 * time.Minute
	// RepeatCooldown is how long a session may request nothing at all after the
	// user denied a request without a message, and how long the same request is
	// refused after the user did not answer it or the agent dropped it. A message
	// tells the agent what to ask for instead, so it may ask at once.
	RepeatCooldown = time.Minute
	// AbandonCooldown is how long a session may request nothing at all after
	// the agent dropped a request.
	AbandonCooldown = 10 * time.Second
)

// Reasons Queue.Ask fails that callers branch on with errors.Is.
var (
	// ErrTooManyPending means that MaxPendingPerSession or MaxPending was reached.
	ErrTooManyPending = errors.New("too many requests wait for the user")
	// ErrAskedAgain means that RepeatCooldown or AbandonCooldown did not pass.
	ErrAskedAgain = errors.New("a request was refused or dropped a moment ago")
	// ErrNotPending means that the request was answered, expired or dropped.
	ErrNotPending = errors.New("request not pending")
	// ErrClosed means that Close already ran.
	ErrClosed = errors.New("approval queue is closed")
)

// Kind is what a request is about. A new kind is a constant in a file of its
// own: the queue treats all alike.
//
//	const TransferKind approval.Kind = "transfer"
type Kind string

// Reason is why the user is asked although they may not expect it. The interface
// explains each one under approval.reasons.
//
//	approval.Request{Kind: approval.CommandKind, Reason: approval.HiddenCommand, Text: command}
type Reason string

// Request is one thing the agent wants to do. Two equal requests are the same
// one to the cooldowns, so Text holds all that makes it what it is.
//
//	approval.Request{Kind: approval.CommandKind, SessionID: found.ID, HostID: found.HostID, Text: command}
type Request struct {
	Kind      Kind
	SessionID session.ID
	HostID    host.ID
	Text      string
	// Client is who asks when there is no session, whose limits are then its own.
	Client session.OwnerID
	// Database is where a DatabaseKind runs, and empty for any other.
	Database DatabaseTarget
	// ShownIn is the terminal to show a request without a session in, or empty. The
	// cooldowns do not look at it.
	ShownIn session.ID
	// Reason follows from the rest and from the policy of the host. It is empty as a
	// rule.
	Reason Reason
	// ReturnsTerminal is set when the user controls the terminal, and their approval gives
	// it back to the agent. Such a request stays when they type.
	ReturnsTerminal bool
	// IsApproved is set when only the terminal is waited for: the user approved the
	// request before it was free, or auto mode answers for them. It runs by itself at the
	// next clean prompt, does not expire, and can still be denied.
	IsApproved bool
	// Changes is what the request does to a file, or nil. Only the user may see it: it
	// quotes the file, so it belongs in no log. The cooldowns do not look at it.
	Changes *linediff.Comparison
	// Folder is what the request does to the files of a folder, or nil. What holds for
	// Changes holds for it.
	Folder *FolderContents
	// Screen is the whole screen of a full-screen program that the request types into, or nil.
	// It goes on while the request waits, and an approval has to name the version of it that
	// the user read. What holds for Changes holds for it (issue #35).
	Screen *session.AskedScreen
}

// identity is what two requests have in common that are the same one to the cooldowns.
func (r Request) identity() Request {
	r.Changes, r.Folder, r.Screen, r.IsApproved, r.ShownIn = nil, nil, nil, false, ""
	return r
}

// lane is what MaxPendingPerSession and the cooldowns of a whole session count by.
type lane struct {
	session session.ID
	client  session.OwnerID
}

func (r Request) lane() lane {
	if r.SessionID != "" {
		return lane{session: r.SessionID}
	}
	return lane{client: r.Client}
}

// ID identifies one request. It is random.
//
//	err := queue.Answer(pending.ID, decision)
type ID string

// Pending is a request that waits for the user.
//
//	for _, pending := range queue.Pending() { show(pending.Text) }
type Pending struct {
	ID ID
	Request
	// NoAlways is why Queue.AnswerAlways cannot answer it, or nil.
	NoAlways error
}

// Verdict is how a request ended.
//
//	if decision.Verdict != approval.Approved { return denied(decision) }
type Verdict string

// The ways a request ends. Only the first two are answers of the user.
const (
	Approved Verdict = "approved"
	Denied   Verdict = "denied"
	Expired  Verdict = "expired"
	// Withdrawn means that the user took the terminal instead of answering.
	Withdrawn Verdict = "withdrawn"
)

// Decision is the answer to one request, and to no other. It is a struct so
// that an answer can say more, such as why, without a change for who asks.
//
//	err := queue.Answer(id, approval.Decision{Verdict: approval.Denied, Message: "use the staging host"})
type Decision struct {
	Verdict Verdict
	// Message is what the user tells the agent with a denial, in at most
	// MaxDenialMessage characters without controls. It belongs in no log.
	Message string
	// ScreenVersion is the one of session.ScreenLook that the user approved, for a request with
	// a Screen.
	ScreenVersion int
	// IsByPolicy is set when nobody was asked, because the user chose auto mode for the host.
	IsByPolicy bool
	// standing is set by AnswerAlways, see Conclude.
	standing *standingAnswer
}

// Clock tells the time and wakes up. The system clock is the default.
//
//	queue := approval.NewQueue().WithClock(clock)
type Clock interface {
	Now() time.Time
	After(wait time.Duration) <-chan time.Time
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now() }

func (systemClock) After(wait time.Duration) <-chan time.Time { return time.After(wait) }
