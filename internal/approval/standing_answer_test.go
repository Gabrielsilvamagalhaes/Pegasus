package approval_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

// FakeStandingAnswers keeps texts in memory. Refusal fails Check and Keep,
// UndoErr fails the undo, and OnKeep runs while Keep does.
type FakeStandingAnswers struct {
	Refusal error
	UndoErr error
	OnKeep  func()
	Kept    []string
}

func (f *FakeStandingAnswers) Check(context.Context, approval.Request) error { return f.Refusal }

func (f *FakeStandingAnswers) Keep(_ context.Context, request approval.Request) (func(context.Context) error, error) {
	if f.OnKeep != nil {
		f.OnKeep()
	}
	if f.Refusal != nil {
		return nil, f.Refusal
	}
	f.Kept = append(f.Kept, request.Text)
	return func(ctx context.Context) error {
		if f.UndoErr != nil {
			return f.UndoErr
		}
		f.Kept = slices.DeleteFunc(f.Kept, func(kept string) bool { return kept == request.Text })
		return ctx.Err()
	}, nil
}

func newKeepingDesk(t *testing.T) (*desk, *FakeStandingAnswers) {
	t.Helper()
	d, answers := newDesk(t), &FakeStandingAnswers{}
	d.KeepAnswers(approval.CommandKind, answers)
	return d, answers
}

func TestAnswerAlwaysKeepsTheAnswerAndApprovesTheRequest(t *testing.T) {
	d, answers := newKeepingDesk(t)
	waiting := d.ask(t.Context(), command("a", "make"))
	asked := receive(t, d.asked)
	if asked.NoAlways != nil {
		t.Errorf("NoAlways = %v, want it offered", asked.NoAlways)
	}
	if err := d.AnswerAlways(t.Context(), asked.ID); err != nil {
		t.Errorf("AnswerAlways() error = %v", err)
	}
	expect(t, receive(t, waiting), approval.Approved, nil)
	if err := d.AnswerAlways(t.Context(), asked.ID); !errors.Is(err, approval.ErrNotPending) {
		t.Errorf("second AnswerAlways() error = %v, want ErrNotPending", err)
	}
	if !slices.Equal(answers.Kept, []string{"make"}) {
		t.Errorf("kept %q, want the command once", answers.Kept)
	}
}

func TestAnAnswerThatCannotBeKeptLeavesTheRequestWaiting(t *testing.T) {
	d, answers := newKeepingDesk(t)
	answers.Refusal = errors.New("disk full")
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
			answers.OnKeep = func() {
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

func TestAnAnswerLeftBehindIsReported(t *testing.T) {
	d, answers := newKeepingDesk(t)
	d.ask(t.Context(), command("a", "make"))
	asked := receive(t, d.asked)
	answers.OnKeep, answers.UndoErr = func() { d.DenyAll() }, errors.New("disk full")
	err := d.AnswerAlways(t.Context(), asked.ID)
	if !errors.Is(err, approval.ErrAnswerLeftBehind) || !errors.Is(err, answers.UndoErr) {
		t.Errorf("AnswerAlways() error = %v, want ErrAnswerLeftBehind and why", err)
	}
}

// The window may close the call at the moment the request ends.
func TestTheAnswerIsTakenBackForACallerThatLeft(t *testing.T) {
	d, answers := newKeepingDesk(t)
	d.ask(t.Context(), command("a", "make"))
	asked := receive(t, d.asked)
	ctx, leave := context.WithCancel(t.Context())
	answers.OnKeep = func() { d.DenyAll(); leave() }
	if err := d.AnswerAlways(ctx, asked.ID); errors.Is(err, approval.ErrAnswerLeftBehind) || len(answers.Kept) != 0 {
		t.Errorf("AnswerAlways() error = %v with %q kept, want nothing left", err, answers.Kept)
	}
}
