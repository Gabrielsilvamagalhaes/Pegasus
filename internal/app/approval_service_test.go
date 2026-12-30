package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeApprovalScreen publishes the events about approvals.
type FakeApprovalScreen struct {
	Asked   chan ApprovalAsked
	Settled chan ApprovalSettled
}

func (f FakeApprovalScreen) emit(_ string, data ...any) bool {
	for _, sent := range data {
		switch event := sent.(type) {
		case ApprovalAsked:
			f.Asked <- event
		case ApprovalSettled:
			f.Settled <- event
		}
	}
	return true
}

func newFakeApprovalScreen() FakeApprovalScreen {
	return FakeApprovalScreen{Asked: make(chan ApprovalAsked, 1), Settled: make(chan ApprovalSettled, 1)}
}

// FakeApprovalTimeouts keeps the minutes in memory and fails to save with Err.
type FakeApprovalTimeouts struct {
	Saved int
	Err   error
}

func (f *FakeApprovalTimeouts) Minutes() int { return f.Saved }

func (f *FakeApprovalTimeouts) SetMinutes(_ context.Context, minutes int) error {
	if f.Err == nil {
		f.Saved = minutes
	}
	return f.Err
}

// FakeStandingAnswers keeps nothing. Refusal fails Check and Failure fails Keep.
type FakeStandingAnswers struct{ Refusal, Failure error }

func (f *FakeStandingAnswers) Check(context.Context, approval.Request) error { return f.Refusal }

func (f *FakeStandingAnswers) Keep(context.Context, approval.Request) error { return f.Failure }

// askInBackground plays the agent.
func askInBackground(t *testing.T, queue *approval.Queue, text string) <-chan approval.Decision {
	t.Helper()
	decisions := make(chan approval.Decision, 1)
	go func() {
		decision, _ := queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: "s", Text: text, Reason: approval.HiddenCommand})
		decision.Conclude(t.Context(), text != "never runs")
		decisions <- decision
	}()
	return decisions
}

func TestApprovalServiceShowsARequestAndAnswersIt(t *testing.T) {
	answers := map[string]struct {
		answer func(*ApprovalService, approval.ID) error
		want   approval.Decision
	}{
		"once":   {func(s *ApprovalService, id approval.ID) error { return s.ApproveOnce(id) }, approval.Decision{Verdict: approval.Approved}},
		"always": {func(s *ApprovalService, id approval.ID) error { return s.AlwaysAllow(t.Context(), id) }, approval.Decision{Verdict: approval.Approved}},
		"deny": {
			func(s *ApprovalService, id approval.ID) error { return s.DenyRequest(id, "not\nnow") },
			approval.Decision{Verdict: approval.Denied, Message: "not now"},
		},
	}
	for name, tc := range answers {
		t.Run(name, func(t *testing.T) {
			events := newFakeApprovalScreen()
			queue := newAnnouncedApprovals(events.emit)
			queue.KeepAnswers(approval.CommandKind, &FakeStandingAnswers{})
			service := NewApprovalService(queue, nil, nil)
			decisions := askInBackground(t, queue, "ls\x1b")
			asked := <-events.Asked
			parts := []session.CommandPart{{Text: "ls"}, {Text: `\x1b`, Escaped: true}}
			if asked.Reason != approval.HiddenCommand {
				t.Errorf("the reason is %q, want that of the request", asked.Reason)
			}
			if asked.SessionID != "s" || asked.Kind != approval.CommandKind || !reflect.DeepEqual(asked.Parts, parts) || asked.NoAlways != nil {
				t.Errorf("asked %+v, want the visible command for the session", asked)
			}
			if listed := service.ListApprovals(); !reflect.DeepEqual(listed, []ApprovalAsked{asked}) {
				t.Errorf("ListApprovals() = %+v, want %+v", listed, asked)
			}
			if err := tc.answer(service, asked.ID); err != nil {
				t.Errorf("the answer failed: %v", err)
			}
			if decision := <-decisions; decision.Verdict != tc.want.Verdict || decision.Message != tc.want.Message {
				t.Errorf("decision = %+v, want %+v", decision, tc.want)
			}
			if settled := <-events.Settled; settled.ID != asked.ID || len(service.ListApprovals()) != 0 {
				t.Errorf("settled %q, want %q and nothing listed", settled.ID, asked.ID)
			}
			expectCode(t, service.ApproveOnce(asked.ID), codeApprovalNotPending)
			expectCode(t, service.DenyRequest(asked.ID, ""), codeApprovalNotPending)
			expectCode(t, service.AlwaysAllow(t.Context(), asked.ID), codeApprovalTooLateToKeep)
		})
	}
}

func TestApprovalServiceTellsWhyAnAnswerCannotBeKept(t *testing.T) {
	_, refusal := policy.Policy{Level: policy.ApproveAll}.WithLine("make")
	for _, tc := range []struct {
		cause       error
		shown, sent ErrorCode
	}{
		{refusal, "policy.line_without_effect", "policy.line_without_effect"},
		{host.ErrLoginChanged, codeApprovalHostChanged, codeApprovalHostChanged},
		{errors.New("disk full"), codeApprovalAlwaysUnknown, codeApprovalFailure},
		{approval.ErrAskedEveryTime, codeApprovalAskedEveryTime, codeApprovalAskedEveryTime},
		{approval.ErrKeptAlready, codeApprovalKeptAlready, codeApprovalKeptAlready},
	} {
		events := newFakeApprovalScreen()
		queue := newAnnouncedApprovals(events.emit)
		queue.KeepAnswers(approval.CommandKind, &FakeStandingAnswers{Refusal: tc.cause})
		service := NewApprovalService(queue, nil, nil)
		askInBackground(t, queue, "make")
		asked := <-events.Asked
		if asked.NoAlways == nil || asked.NoAlways.Code != tc.shown {
			t.Errorf("%v is shown as %+v, want %s", tc.cause, asked.NoAlways, tc.shown)
		}
		expectCode(t, service.AlwaysAllow(t.Context(), asked.ID), tc.sent)
		if len(service.ListApprovals()) != 1 {
			t.Errorf("%v took the request away, want it to wait", tc.cause)
		}
	}
}

func TestApprovalServiceTellsWhatBecameOfAnAnswerToKeep(t *testing.T) {
	invalid := policy.Policy{Level: policy.Allowlist, Allowlist: []policy.Entry{"secret\tentry"}}.Validate()
	for text, want := range map[string]ErrorCode{"never runs": codeApprovalNotRun, "make": codeApprovalNotKept} {
		logged := &bytes.Buffer{}
		previous := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(logged, nil)))
		events := newFakeApprovalScreen()
		queue := newAnnouncedApprovals(events.emit)
		queue.KeepAnswers(approval.CommandKind, &FakeStandingAnswers{Failure: invalid})
		decisions := askInBackground(t, queue, text)
		expectCode(t, NewApprovalService(queue, nil, nil).AlwaysAllow(t.Context(), (<-events.Asked).ID), want)
		<-decisions
		slog.SetDefault(previous)
		if log := logged.String(); !strings.Contains(log, string(want)) || strings.Contains(log, "secret") {
			t.Errorf("log = %s, want the code and no entry, which is a command", log)
		}
	}
}

func TestApprovalServiceChangesTheTimeout(t *testing.T) {
	timeouts := &FakeApprovalTimeouts{Saved: 5}
	service := NewApprovalService(nil, timeouts, nil)
	if err := service.SetApprovalTimeout(t.Context(), 10); err != nil {
		t.Error(err)
	}
	if shown := service.ApprovalTimeout(); shown != (ApprovalTimeout{Minutes: 10, Min: 1, Max: 60}) {
		t.Errorf("ApprovalTimeout() = %+v, want 10 of 1 to 60", shown)
	}
	timeouts.Err = &approval.InvalidTimeout{Minutes: 0}
	expectCode(t, service.SetApprovalTimeout(t.Context(), 0), "approval.invalid_timeout")
	timeouts.Err = errors.New("disk full")
	expectCode(t, service.SetApprovalTimeout(t.Context(), 1), codeApprovalTimeoutStorage)
}

func TestQuittingReleasesTheAgent(t *testing.T) {
	events := newFakeApprovalScreen()
	queue := newAnnouncedApprovals(events.emit)
	failures := make(chan error, 1)
	go func() {
		_, err := queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: "s", Text: "ls"})
		failures <- err
	}()
	<-events.Asked
	if err := NewApprovalService(queue, nil, nil).ServiceShutdown(); err != nil {
		t.Errorf("ServiceShutdown() error = %v", err)
	}
	if err := <-failures; !errors.Is(err, approval.ErrClosed) {
		t.Errorf("Ask() error = %v, want ErrClosed", err)
	}
}

func TestTheApplicationAsksAboutCommands(t *testing.T) {
	if len(agentGates(dependencies{})) == 0 {
		t.Error("agentGates() is empty, want at least the one that asks the user")
	}
}

// Issue #91: what a request does to a file is asked for, and is in no event.
func TestApprovalChangesAreOfARequestThatWaits(t *testing.T) {
	events := newFakeApprovalScreen()
	queue := newAnnouncedApprovals(events.emit)
	service := NewApprovalService(queue, nil, nil)
	compared := linediff.Comparison{Outcome: linediff.Lines, Diff: linediff.Compare("", "a\n")}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = queue.Ask(t.Context(), approval.Request{Kind: approval.EditKind, SessionID: "s", Text: "/srv/a", Changes: &compared})
	}()
	asked := <-events.Asked
	if changes, err := service.ApprovalChanges(asked.ID); !asked.HasChanges || err != nil || changes.Diff.Added != 1 {
		t.Errorf("ApprovalChanges() = %+v, %v", changes, err)
	}
	if err := service.ApproveOnce(asked.ID); err != nil {
		t.Fatal(err)
	}
	<-done
	var failure *CodedError
	if _, err := service.ApprovalChanges(asked.ID); !errors.As(err, &failure) || failure.Code != codeApprovalNotPending {
		t.Errorf("ApprovalChanges() afterwards error = %v, want %s", err, codeApprovalNotPending)
	}
}
