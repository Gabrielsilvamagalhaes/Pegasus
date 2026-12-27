package approval

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Reasons that have to do with "always allow", which callers branch on with
// errors.Is.
var (
	// ErrAskedEveryTime means that no answer to this kind of request is kept.
	ErrAskedEveryTime = errors.New("this kind of request is asked about every time")
	// ErrAnswerLeftBehind means that the request ended while its answer was
	// kept, and that the answer could not be taken back.
	ErrAnswerLeftBehind = errors.New("the answer was kept for a request that had ended")
)

// StandingAnswers keeps an approval for every later request that is exactly the
// same. mcp.NewAllowlistAnswers returns the one for commands.
//
//	queue.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(registry, hosts))
type StandingAnswers interface {
	// Check tells why the approval of this request cannot be kept, or nil. An
	// error that has a code for the interface, see app.CodedError, explains
	// itself to the user.
	Check(ctx context.Context, request Request) error
	// Keep keeps the approval, or fails and changes nothing. undo takes back
	// only what this call changed.
	Keep(ctx context.Context, request Request) (undo func(context.Context) error, err error)
}

// KeepAnswers lets the user approve requests of a kind for good. No other kind
// can be, whatever the interface sends. Call it before the first Ask.
//
//	queue.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(registry, hosts))
func (q *Queue) KeepAnswers(kind Kind, answers StandingAnswers) { q.standing[kind] = answers }

// AnswerAlways keeps the approval for later requests and approves this one. It
// does both or neither. When the approval cannot be kept, the request still
// waits. When the request ends meanwhile, it fails with ErrNotPending, and what
// was kept is taken back.
//
//	err := queue.AnswerAlways(ctx, pending.ID)
func (q *Queue) AnswerAlways(ctx context.Context, id ID) error {
	q.keeping.Lock()
	defer q.keeping.Unlock()
	pending, err := q.find(id)
	if err != nil {
		return err
	}
	answers, isKept := q.standing[pending.Kind]
	if !isKept {
		return fmt.Errorf("always approve a %s: %w", pending.Kind, ErrAskedEveryTime)
	}
	undo, err := answers.Keep(ctx, pending.Request)
	if err != nil {
		return fmt.Errorf("always approve a %s: %w", pending.Kind, err)
	}
	if err := q.settle(id, Decision{Verdict: Approved}); err != nil {
		return takenBack(ctx, undo, err)
	}
	slog.Info("approval_kept", "kind", pending.Kind, "session_id", pending.SessionID, "host_id", pending.HostID)
	return nil
}

// takenBack also works for a caller that stopped waiting.
func takenBack(ctx context.Context, undo func(context.Context) error, reason error) error {
	if err := undo(context.WithoutCancel(ctx)); err != nil {
		return fmt.Errorf("%w: %w: %w", ErrAnswerLeftBehind, reason, err)
	}
	return reason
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
