package approval_test

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Issue #35: whoever approves has to have read the screen as it is.
func TestAnApprovalNamesTheScreenItIsFor(t *testing.T) {
	queue := approval.NewQueue()
	asked := make(chan approval.Pending, 1)
	queue.OnAsked(func(pending approval.Pending) { asked <- pending })
	verdicts := make(chan approval.Verdict, 1)
	go func() {
		request := approval.Request{Kind: approval.InputKind, SessionID: "a", Text: "x", Screen: &session.AskedScreen{}}
		decision, _ := queue.Ask(t.Context(), request)
		verdicts <- decision.Verdict
	}()
	id := (<-asked).ID
	err := queue.Answer(id, approval.Decision{Verdict: approval.Approved, ScreenVersion: 7})
	if !errors.Is(err, session.ErrScreenChanged) || len(queue.Pending()) != 1 {
		t.Errorf("Answer() error = %v with %d requests left, want ErrScreenChanged and the request", err, len(queue.Pending()))
	}
	if err := queue.Answer(id, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Errorf("Answer() error = %v for the screen as it is", err)
	}
	if verdict := <-verdicts; verdict != approval.Approved {
		t.Errorf("verdict = %q", verdict)
	}
}

func TestAnInputNobodyAnsweredIsRefusedOnAnyScreen(t *testing.T) {
	queue := approval.NewQueue()
	ask := func() error {
		ctx, drop := context.WithCancel(t.Context())
		queue.OnAsked(func(approval.Pending) { drop() })
		_, err := queue.Ask(ctx, approval.Request{Kind: approval.InputKind, SessionID: "a", Text: "x", Screen: &session.AskedScreen{}})
		return err
	}
	if err := ask(); !errors.Is(err, context.Canceled) {
		t.Fatalf("Ask() error = %v", err)
	}
	if err := ask(); !errors.Is(err, approval.ErrAskedAgain) {
		t.Errorf("Ask() error = %v, want ErrAskedAgain", err)
	}
}
