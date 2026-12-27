package app

import (
	"errors"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeApprovalScreen publishes the events about approvals.
type FakeApprovalScreen struct {
	Asked   chan ApprovalAsked
	Settled chan ApprovalSettled
}

func (f FakeApprovalScreen) emit(_ string, data ...any) bool {
	switch event := data[0].(type) {
	case ApprovalAsked:
		f.Asked <- event
	case ApprovalSettled:
		f.Settled <- event
	}
	return true
}

func TestApprovalServiceShowsARequestAndAnswersIt(t *testing.T) {
	for isApproved, want := range map[bool]approval.Verdict{true: approval.Approved, false: approval.Denied} {
		events := FakeApprovalScreen{Asked: make(chan ApprovalAsked, 1), Settled: make(chan ApprovalSettled, 1)}
		queue := newAnnouncedApprovals(events.emit)
		service := NewApprovalService(queue)
		decisions := make(chan approval.Decision, 1)
		go func() {
			decision, _ := queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: "s", Text: "ls\x1b"})
			decisions <- decision
		}()
		asked := <-events.Asked
		parts := []session.CommandPart{{Text: "ls"}, {Text: `\x1b`, Escaped: true}}
		if asked.SessionID != "s" || asked.Kind != approval.CommandKind || !reflect.DeepEqual(asked.Parts, parts) {
			t.Errorf("asked %+v, want the visible command for the session", asked)
		}
		if listed := service.ListApprovals(); !reflect.DeepEqual(listed, []ApprovalAsked{asked}) {
			t.Errorf("ListApprovals() = %+v, want %+v", listed, asked)
		}
		if err := service.AnswerApproval(asked.ID, isApproved); err != nil {
			t.Errorf("AnswerApproval() error = %v", err)
		}
		if decision := <-decisions; decision.Verdict != want {
			t.Errorf("verdict = %q, want %q", decision.Verdict, want)
		}
		if settled := <-events.Settled; settled.ID != asked.ID || len(service.ListApprovals()) != 0 {
			t.Errorf("settled %q, want %q and nothing listed", settled.ID, asked.ID)
		}
		var coded *CodedError
		if err := service.AnswerApproval(asked.ID, true); !errors.As(err, &coded) || coded.Code != codeApprovalNotPending {
			t.Errorf("second AnswerApproval() error = %v, want %s", err, codeApprovalNotPending)
		}
	}
}

func TestQuittingReleasesTheAgent(t *testing.T) {
	events := FakeApprovalScreen{Asked: make(chan ApprovalAsked, 1), Settled: make(chan ApprovalSettled, 1)}
	queue := newAnnouncedApprovals(events.emit)
	failures := make(chan error, 1)
	go func() {
		_, err := queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: "s", Text: "ls"})
		failures <- err
	}()
	<-events.Asked
	if err := NewApprovalService(queue).ServiceShutdown(); err != nil {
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
