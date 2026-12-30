package approval

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Reasons that have to do with "always allow", which callers branch on with
// errors.Is.
var (
	// ErrAskedEveryTime means that no answer to this kind of request is kept.
	ErrAskedEveryTime = errors.New("this kind of request is asked about every time")
	// ErrKeptAlready means that such an answer is kept, and that the user is asked for
	// another reason.
	ErrKeptAlready = errors.New("the answer to this request is kept already")
	// ErrNotRun means that the request was approved and nothing shows that it was
	// carried out, so the answer was not kept.
	ErrNotRun = errors.New("what was approved is not known to have run")
	// ErrNotKept means that what was approved ran, this once, and that the answer
	// could not be kept.
	ErrNotKept = errors.New("the answer could not be kept")
)

// keepLimit is how long it may take to keep an answer.
const keepLimit = 10 * time.Second

// StandingAnswers keeps an approval for every later request that is exactly the
// same. mcp.NewAllowlistAnswers returns the one for commands.
//
//	queue.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(registry, hosts))
type StandingAnswers interface {
	// Check tells why the approval of this request cannot be kept, or nil. An
	// error that has a code for the interface, see app.CodedError, explains
	// itself to the user.
	Check(ctx context.Context, request Request) error
	// Keep keeps the approval, or fails and changes nothing.
	Keep(ctx context.Context, request Request) error
}

// KeepAnswers lets the user approve requests of a kind for good. No other kind
// can be, whatever the interface sends. Whoever asks about that kind must call
// Decision.Conclude. Call it before the first Ask.
//
//	queue.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(registry, hosts))
func (q *Queue) KeepAnswers(kind Kind, answers StandingAnswers) { q.standing[kind] = answers }

// standingAnswer is an approval to keep once it is known to have been used.
type standingAnswer struct {
	keep      func(context.Context) error
	concluded sync.Once
	result    chan error
}

// AnswerAlways approves the request and, once what it asked for ran, keeps the
// approval for later ones. Until then no other request profits from it. It
// returns when that is known, which can take as long as the call of the agent.
// Before the approval it fails when the answer cannot be kept, and the request
// still waits, or with ErrNotPending. After it, it fails with ErrNotRun or
// ErrNotKept.
//
//	err := queue.AnswerAlways(ctx, pending.ID)
func (q *Queue) AnswerAlways(ctx context.Context, id ID) error {
	pending, err := q.find(id)
	if err != nil {
		return err
	}
	if err := q.checkAlways(ctx, pending.Request); err != nil {
		return fmt.Errorf("always approve a %s: %w", pending.Kind, err)
	}
	standing := q.standingFor(pending)
	if err := q.approve(id, Decision{Verdict: Approved, standing: standing}); err != nil {
		return err
	}
	select {
	case err := <-standing.result:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *Queue) standingFor(pending Pending) *standingAnswer {
	keep := func(ctx context.Context) error {
		if err := q.standing[pending.Kind].Keep(ctx, pending.Request); err != nil {
			return fmt.Errorf("%w: %w", ErrNotKept, err)
		}
		slog.Info("approval_kept", "kind", pending.Kind, "session_id", pending.SessionID, "host_id", pending.HostID)
		return nil
	}
	return &standingAnswer{keep: keep, result: make(chan error, 1)}
}

// Conclude tells whether what was approved ran. Whoever asked calls it exactly
// then, and before it answers the agent. Only the first call counts, and it does
// nothing for an answer that is good for once.
//
//	output, err := next(ctx, call)
//	decision.Conclude(ctx, err == nil)
func (d Decision) Conclude(ctx context.Context, hasRun bool) {
	if d.standing == nil {
		return
	}
	d.standing.concluded.Do(func() {
		if !hasRun {
			d.standing.result <- ErrNotRun
			return
		}
		// The agent may leave as soon as its command ran.
		keeping, stop := context.WithTimeout(context.WithoutCancel(ctx), keepLimit)
		defer stop()
		d.standing.result <- d.standing.keep(keeping)
	})
}

// checkAlways returns why the request cannot be approved for good, or nil.
func (q *Queue) checkAlways(ctx context.Context, request Request) error {
	answers, isKept := q.standing[request.Kind]
	if !isKept {
		return ErrAskedEveryTime
	}
	return answers.Check(ctx, request)
}

func (q *Queue) find(id ID) (Pending, error) {
	for _, pending := range q.Pending() {
		if pending.ID == id {
			return pending, nil
		}
	}
	return Pending{}, notPending(id)
}
