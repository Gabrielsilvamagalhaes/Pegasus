package approval_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

// FakeStandingAnswers keeps texts in memory. Refusal fails Check, Failure fails
// Keep, and OnCheck runs while Check does.
type FakeStandingAnswers struct {
	Refusal error
	Failure error
	OnCheck func()
	Kept    []string
}

func (f *FakeStandingAnswers) Check(context.Context, approval.Request) error {
	if f.OnCheck != nil {
		f.OnCheck()
	}
	return f.Refusal
}

func (f *FakeStandingAnswers) Keep(ctx context.Context, request approval.Request) error {
	if f.Failure != nil || ctx.Err() != nil {
		return errors.Join(f.Failure, ctx.Err())
	}
	f.Kept = append(f.Kept, request.Text)
	return nil
}

func newKeepingDesk(t *testing.T) (*desk, *FakeStandingAnswers) {
	t.Helper()
	d, answers := newDesk(t), &FakeStandingAnswers{}
	d.KeepAnswers(approval.CommandKind, answers)
	return d, answers
}

func (d *desk) answerAlways(ctx context.Context, id approval.ID) <-chan error {
	results := make(chan error, 1)
	go func() { results <- d.AnswerAlways(ctx, id) }()
	return results
}

func TestAnAnswerIsKeptOnlyOnceWhatWasApprovedRan(t *testing.T) {
	full := errors.New("disk full")
	for name, tc := range map[string]struct {
		hasRun  bool
		failure error
		want    error
		kept    []string
	}{
		"ran":            {true, nil, nil, []string{"make"}},
		"did not run":    {false, nil, approval.ErrNotRun, nil},
		"cannot be kept": {true, full, approval.ErrNotKept, nil},
	} {
		t.Run(name, func(t *testing.T) {
			d, answers := newKeepingDesk(t)
			answers.Failure = tc.failure
			waiting := d.ask(t.Context(), command("a", "make"))
			asked := receive(t, d.asked)
			if asked.NoAlways != nil {
				t.Errorf("NoAlways = %v, want it offered", asked.NoAlways)
			}
			result := d.answerAlways(t.Context(), asked.ID)
			approved := receive(t, waiting)
			expect(t, approved, approval.Approved, nil)
			if len(answers.Kept) != 0 || len(result) != 0 {
				t.Errorf("kept %q before anything ran", answers.Kept)
			}
			// An agent that leaves does not cost the user their answer.
			left, leave := context.WithCancel(t.Context())
			leave()
			approved.decision.Conclude(left, tc.hasRun)
			approved.decision.Conclude(left, true)
			if err := receive(t, result); !errors.Is(err, tc.want) || tc.failure != nil && !errors.Is(err, tc.failure) {
				t.Errorf("AnswerAlways() error = %v, want %v", err, tc.want)
			}
			if !slices.Equal(answers.Kept, tc.kept) {
				t.Errorf("kept %q, want %q", answers.Kept, tc.kept)
			}
		})
	}
}

func TestAnAnswerForOnceKeepsNothing(t *testing.T) {
	d, answers := newKeepingDesk(t)
	waiting := d.ask(t.Context(), command("a", "make"))
	if err := d.Answer(receive(t, d.asked).ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	receive(t, waiting).decision.Conclude(t.Context(), true)
	if len(answers.Kept) != 0 {
		t.Errorf("kept %q, want nothing", answers.Kept)
	}
}

func TestAnAnswerThatCannotBeKeptLeavesTheRequestWaiting(t *testing.T) {
	d, answers := newKeepingDesk(t)
	answers.Refusal = errors.New("not plain")
	waiting := d.ask(t.Context(), command("a", "make"))
	asked := receive(t, d.asked)
	if !errors.Is(asked.NoAlways, answers.Refusal) {
		t.Errorf("NoAlways = %v, want the reason", asked.NoAlways)
	}
	if err := d.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, answers.Refusal) || len(d.Pending()) != 1 {
		t.Errorf("AnswerAlways() error = %v with %d pending, want the reason and the request", err, len(d.Pending()))
	}
	if len(waiting) != 0 {
		t.Error("the agent got an answer")
	}
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Errorf("Answer() error = %v, want the request to take another answer", err)
	}
}

func TestAKindWithoutStandingAnswersIsAskedAboutEveryTime(t *testing.T) {
	d, answers := newKeepingDesk(t)
	d.ask(t.Context(), approval.Request{Kind: "input", SessionID: "a", Text: "y"})
	asked := receive(t, d.asked)
	err := d.AnswerAlways(t.Context(), asked.ID)
	if !errors.Is(asked.NoAlways, approval.ErrAskedEveryTime) || !errors.Is(err, approval.ErrAskedEveryTime) {
		t.Errorf("NoAlways = %v, AnswerAlways() error = %v; want ErrAskedEveryTime", asked.NoAlways, err)
	}
	if len(d.Pending()) != 1 || len(answers.Kept) != 0 {
		t.Errorf("%d pending and %q kept, want the request to wait", len(d.Pending()), answers.Kept)
	}
}

func TestNothingIsKeptForARequestThatEndsMeanwhile(t *testing.T) {
	endings := map[string]struct {
		end  func(*desk, approval.ID, context.CancelFunc)
		want approval.Verdict
	}{
		"denied": {func(d *desk, id approval.ID, _ context.CancelFunc) {
			_ = d.Answer(id, approval.Decision{Verdict: approval.Denied})
		}, approval.Denied},
		"panic":   {func(d *desk, _ approval.ID, _ context.CancelFunc) { d.DenyAll() }, approval.Denied},
		"expired": {func(d *desk, _ approval.ID, _ context.CancelFunc) { d.clock.advance(approval.DefaultTimeout) }, approval.Expired},
		"dropped": {func(_ *desk, _ approval.ID, cancel context.CancelFunc) { cancel() }, ""},
	}
	for name, tc := range endings {
		t.Run(name, func(t *testing.T) {
			d, answers := newKeepingDesk(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			waiting := d.ask(ctx, command("a", "make"))
			asked := receive(t, d.asked)
			answers.OnCheck = func() {
				tc.end(d, asked.ID, cancel)
				receive(t, d.settled)
			}
			if err := d.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrNotPending) {
				t.Errorf("AnswerAlways() error = %v, want ErrNotPending", err)
			}
			if got := receive(t, waiting); got.decision.Verdict != tc.want || len(answers.Kept) != 0 {
				t.Errorf("Ask() = %+v with %q kept, want %q and nothing", got, answers.Kept, tc.want)
			}
		})
	}
}

// The answer and the end of the call arrive together, and either can win.
func TestAnAnswerNobodyTakesIsNotLeftWaiting(t *testing.T) {
	for range 200 {
		d, answers := newKeepingDesk(t)
		ctx, cancel := context.WithCancel(t.Context())
		waiting := d.ask(ctx, command("a", "make"))
		asked := receive(t, d.asked)
		result := d.answerAlways(t.Context(), asked.ID)
		cancel()
		if got := receive(t, waiting); got.err == nil {
			got.decision.Conclude(ctx, false)
		}
		err := receive(t, result)
		if !errors.Is(err, approval.ErrNotRun) && !errors.Is(err, approval.ErrNotPending) || len(answers.Kept) != 0 {
			t.Fatalf("AnswerAlways() error = %v with %q kept, want nothing kept", err, answers.Kept)
		}
	}
}

func TestAWindowThatStopsWaitingGetsAnswered(t *testing.T) {
	d, _ := newKeepingDesk(t)
	d.ask(t.Context(), command("a", "make"))
	asked := receive(t, d.asked)
	ctx, leave := context.WithCancel(t.Context())
	result := d.answerAlways(ctx, asked.ID)
	receive(t, d.settled)
	leave()
	if err := receive(t, result); !errors.Is(err, context.Canceled) {
		t.Errorf("AnswerAlways() error = %v, want context.Canceled", err)
	}
}
