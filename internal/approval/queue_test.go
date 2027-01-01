package approval_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeClock stands still until the test moves it.
type FakeClock struct {
	mutex  sync.Mutex
	now    time.Time
	alarms map[chan time.Time]time.Time
}

func newFakeClock() *FakeClock {
	return &FakeClock{now: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), alarms: map[chan time.Time]time.Time{}}
}

func (f *FakeClock) Now() time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.now
}

func (f *FakeClock) After(wait time.Duration) <-chan time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	alarm := make(chan time.Time, 1)
	f.alarms[alarm] = f.now.Add(wait)
	return alarm
}

func (f *FakeClock) advance(by time.Duration) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.now = f.now.Add(by)
	for alarm, at := range f.alarms {
		if !f.now.Before(at) {
			alarm <- f.now
			delete(f.alarms, alarm)
		}
	}
}

// desk is a queue in front of a user, whose screen it records.
type desk struct {
	*approval.Queue
	clock   *FakeClock
	asked   chan approval.Pending
	settled chan approval.ID
}

type outcome struct {
	decision approval.Decision
	err      error
}

func newDesk(t *testing.T) *desk {
	t.Helper()
	clock := newFakeClock()
	d := &desk{
		Queue: approval.NewQueue().WithClock(clock), clock: clock,
		asked: make(chan approval.Pending, 64), settled: make(chan approval.ID, 64),
	}
	d.OnAsked(func(pending approval.Pending) { d.asked <- pending })
	d.OnSettled(func(id approval.ID) { d.settled <- id })
	t.Cleanup(d.Close)
	return d
}

func command(id session.ID, text string) approval.Request {
	return approval.Request{Kind: approval.CommandKind, SessionID: id, Text: text}
}

func (d *desk) ask(ctx context.Context, request approval.Request) <-chan outcome {
	outcomes := make(chan outcome, 1)
	go func() {
		decision, err := d.Ask(ctx, request)
		outcomes <- outcome{decision, err}
	}()
	return outcomes
}

func receive[T any](t *testing.T, from <-chan T) T {
	t.Helper()
	select {
	case got := <-from:
		return got
	case <-time.After(10 * time.Second):
		t.Fatal("nothing arrived within 10s")
		panic("unreachable")
	}
}

func expect(t *testing.T, got outcome, want approval.Verdict, wantErr error) {
	t.Helper()
	if got.decision.Verdict != want || !errors.Is(got.err, wantErr) {
		t.Errorf("Ask() = %q, %v; want %q, %v", got.decision.Verdict, got.err, want, wantErr)
	}
}

func TestAnAnswerReachesTheOneWhoAsked(t *testing.T) {
	d := newDesk(t)
	for _, want := range []approval.Verdict{approval.Approved, approval.Denied} {
		request := command("a", "ls "+string(want))
		waiting := d.ask(t.Context(), request)
		asked := receive(t, d.asked)
		if asked.Request != request || asked.ID == "" || !slices.Equal(d.Pending(), []approval.Pending{asked}) {
			t.Errorf("asked %+v with %+v pending, want the request", asked, d.Pending())
		}
		if err := d.Answer(asked.ID, approval.Decision{Verdict: want}); err != nil {
			t.Errorf("Answer() error = %v", err)
		}
		expect(t, receive(t, waiting), want, nil)
		if settled := receive(t, d.settled); settled != asked.ID || len(d.Pending()) != 0 {
			t.Errorf("settled %q with %d pending, want %q and none", settled, len(d.Pending()), asked.ID)
		}
		if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); !errors.Is(err, approval.ErrNotPending) {
			t.Errorf("second Answer() error = %v, want ErrNotPending", err)
		}
	}
}

func TestOnlyADecisionOfTheUserIsAnAnswer(t *testing.T) {
	d := newDesk(t)
	d.ask(t.Context(), command("a", "ls"))
	asked := receive(t, d.asked)
	for _, verdict := range []approval.Verdict{"", approval.Expired, "yes"} {
		if err := d.Answer(asked.ID, approval.Decision{Verdict: verdict}); err == nil || len(d.Pending()) != 1 {
			t.Errorf("Answer(%q) error = %v with %d pending, want it refused", verdict, err, len(d.Pending()))
		}
	}
}

func TestAnUnansweredRequestExpires(t *testing.T) {
	d := newDesk(t)
	waiting := d.ask(t.Context(), command("a", "ls"))
	asked := receive(t, d.asked)
	d.clock.advance(approval.DefaultTimeout - time.Second)
	if len(d.Pending()) != 1 {
		t.Fatal("the request expired too early")
	}
	d.clock.advance(time.Second)
	expect(t, receive(t, waiting), approval.Expired, nil)
	if receive(t, d.settled) != asked.ID {
		t.Error("the expired request stayed on screen")
	}
}

func TestACancelledRequestLeavesTheScreen(t *testing.T) {
	d := newDesk(t)
	ctx, cancel := context.WithCancel(t.Context())
	waiting := d.ask(ctx, command("a", "ls"))
	asked := receive(t, d.asked)
	cancel()
	expect(t, receive(t, waiting), "", context.Canceled)
	if receive(t, d.settled) != asked.ID || len(d.Pending()) != 0 {
		t.Error("the cancelled request stayed on screen")
	}
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); !errors.Is(err, approval.ErrNotPending) {
		t.Errorf("Answer() error = %v, want ErrNotPending", err)
	}
}

// The panic button cancels a call that did not get to the question yet.
func TestACallThatWasCancelledBeforeIsNotEvenShown(t *testing.T) {
	d := newDesk(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	expect(t, receive(t, d.ask(ctx, command("a", "ls"))), "", context.Canceled)
	if len(d.asked) != 0 {
		t.Error("the request was shown")
	}
}

func TestASessionHasOneRequestAndAllHaveALimit(t *testing.T) {
	d := newDesk(t)
	d.ask(t.Context(), command("0", "ls"))
	receive(t, d.asked)
	expect(t, receive(t, d.ask(t.Context(), command("0", "pwd"))), "", approval.ErrTooManyPending)
	for number := 1; number < approval.MaxPending; number++ {
		d.ask(t.Context(), command(session.ID(rune('0'+number)), "ls"))
		receive(t, d.asked)
	}
	expect(t, receive(t, d.ask(t.Context(), command("last", "ls"))), "", approval.ErrTooManyPending)
	if len(d.asked) != 0 {
		t.Error("a request past the limit was shown")
	}
}

func TestDenyAllDeniesWhatWaits(t *testing.T) {
	d := newDesk(t)
	first, second := d.ask(t.Context(), command("a", "ls")), d.ask(t.Context(), command("b", "ls"))
	receive(t, d.asked)
	receive(t, d.asked)
	if denied := d.DenyAll(); denied != 2 {
		t.Errorf("DenyAll() = %d, want 2", denied)
	}
	expect(t, receive(t, first), approval.Denied, nil)
	expect(t, receive(t, second), approval.Denied, nil)
	if d.DenyAll() != 0 {
		t.Error("DenyAll() denied something twice")
	}
}

func TestARefusedRequestIsNotShownAgainAtOnce(t *testing.T) {
	refusals := map[string]func(*desk, approval.Pending, context.CancelFunc){
		"denied": func(d *desk, asked approval.Pending, _ context.CancelFunc) {
			_ = d.Answer(asked.ID, approval.Decision{Verdict: approval.Denied})
		},
		"expired":   func(d *desk, _ approval.Pending, _ context.CancelFunc) { d.clock.advance(approval.DefaultTimeout) },
		"cancelled": func(_ *desk, _ approval.Pending, cancel context.CancelFunc) { cancel() },
	}
	for name, refuse := range refusals {
		t.Run(name, func(t *testing.T) {
			d := newDesk(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			waiting := d.ask(ctx, command("a", "ls"))
			refuse(d, receive(t, d.asked), cancel)
			receive(t, waiting)
			expect(t, receive(t, d.ask(t.Context(), command("a", "ls"))), "", approval.ErrAskedAgain)
			d.clock.advance(approval.RepeatCooldown)
			d.ask(t.Context(), command("a", "ls"))
			receive(t, d.asked)
		})
	}
}

// Issue #91: the comparison is a new object each time.
func TestARequestWithChangesIsStillTheSameOne(t *testing.T) {
	d := newDesk(t)
	request := func() approval.Request {
		return approval.Request{Kind: approval.EditKind, SessionID: "a", Text: "/srv/a", Changes: &linediff.Comparison{}}
	}
	waiting := d.ask(t.Context(), request())
	if asked := receive(t, d.asked); asked.Changes == nil {
		t.Error("the request lost its changes")
	}
	d.clock.advance(approval.DefaultTimeout)
	expect(t, receive(t, waiting), approval.Expired, nil)
	expect(t, receive(t, d.ask(t.Context(), request())), "", approval.ErrAskedAgain)
}

// An agent in a loop could otherwise vary the command, if only by a space.
func TestADenialStopsTheWholeSessionForAWhile(t *testing.T) {
	for name, deny := range map[string]func(*desk, approval.ID){
		"denied":     func(d *desk, id approval.ID) { _ = d.Answer(id, approval.Decision{Verdict: approval.Denied}) },
		"denied all": func(d *desk, _ approval.ID) { d.DenyAll() },
	} {
		t.Run(name, func(t *testing.T) {
			d := newDesk(t)
			waiting := d.ask(t.Context(), command("a", "rm x"))
			deny(d, receive(t, d.asked).ID)
			receive(t, waiting)
			for spaces := range 50 {
				varied := command("a", "rm x"+strings.Repeat(" ", spaces))
				expect(t, receive(t, d.ask(t.Context(), varied)), "", approval.ErrAskedAgain)
			}
			if len(d.asked) != 0 {
				t.Error("the user was asked again")
			}
			d.ask(t.Context(), command("b", "rm x"))
			receive(t, d.asked)
			d.clock.advance(approval.RepeatCooldown)
			d.ask(t.Context(), command("a", "rm  x"))
			receive(t, d.asked)
		})
	}
}

// The user told the agent what to do instead, which it must be able to ask for.
func TestADenialWithAMessageDoesNotStopTheSession(t *testing.T) {
	d := newDesk(t)
	for _, tc := range []struct {
		message string
		paused  bool
	}{{"use make staging", false}, {" \n\u200b", true}} {
		waiting := d.ask(t.Context(), command("a", "make prod"))
		denial := approval.Decision{Verdict: approval.Denied, Message: tc.message}
		if err := d.Answer(receive(t, d.asked).ID, denial); err != nil {
			t.Fatal(err)
		}
		expect(t, receive(t, waiting), approval.Denied, nil)
		if tc.paused {
			expect(t, receive(t, d.ask(t.Context(), command("a", "make staging"))), "", approval.ErrAskedAgain)
		}
	}
}

// Otherwise cancelling and asking something else would swap what is under the
// pointer of the user, as often as the agent wants.
func TestASessionThatDroppedARequestWaitsBeforeAnyOther(t *testing.T) {
	d := newDesk(t)
	ctx, cancel := context.WithCancel(t.Context())
	waiting := d.ask(ctx, command("a", "ls"))
	receive(t, d.asked)
	cancel()
	receive(t, waiting)
	expect(t, receive(t, d.ask(t.Context(), command("a", "rm x"))), "", approval.ErrAskedAgain)
	d.ask(t.Context(), command("b", "rm x"))
	receive(t, d.asked)
	d.clock.advance(approval.AbandonCooldown)
	d.ask(t.Context(), command("a", "rm x"))
	receive(t, d.asked)
}

func TestAnApprovedRequestMayComeBackAtOnce(t *testing.T) {
	d := newDesk(t)
	for range 2 {
		waiting := d.ask(t.Context(), command("a", "ls"))
		asked := receive(t, d.asked)
		if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
			t.Fatal(err)
		}
		expect(t, receive(t, waiting), approval.Approved, nil)
	}
}

func TestCloseReleasesWhoeverWaitsAndRefusesTheRest(t *testing.T) {
	d := newDesk(t)
	waiting := d.ask(t.Context(), command("a", "ls"))
	receive(t, d.asked)
	d.Close()
	expect(t, receive(t, waiting), "", approval.ErrClosed)
	expect(t, receive(t, d.ask(t.Context(), command("b", "ls"))), "", approval.ErrClosed)
}

func TestRequestsWithoutASessionCountByClient(t *testing.T) {
	d := newDesk(t)
	query := func(client session.OwnerID, text string, shownIn session.ID) approval.Request {
		return approval.Request{Kind: approval.DatabaseKind, Client: client, Text: text, ShownIn: shownIn}
	}
	first := d.ask(t.Context(), query("a", "SELECT 1", "tab"))
	asked := receive(t, d.asked)
	expect(t, receive(t, d.ask(t.Context(), query("a", "SELECT 2", "tab"))), "", approval.ErrTooManyPending)
	other := d.ask(t.Context(), query("b", "SELECT 1", "tab"))
	if err := d.Answer(receive(t, d.asked).ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	expect(t, receive(t, other), approval.Approved, nil)
	if err := d.Answer(asked.ID, approval.Decision{Verdict: approval.Denied}); err != nil {
		t.Fatal(err)
	}
	expect(t, receive(t, first), approval.Denied, nil)
	expect(t, receive(t, d.ask(t.Context(), query("a", "SELECT 3", "other"))), "", approval.ErrAskedAgain)
}
