package approval_test

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func TestInputSummaryTellsWhereTheCommandEnds(t *testing.T) {
	summary := approval.InputSummary{Text: "y", Keys: "enter", Command: "a\nb", Screen: "one\ntwo? "}
	if got, want := summary.RequestText(), "first\ny\nenter\n2\na\nb\n0\none\ntwo? "; got != want {
		t.Errorf("RequestText() = %q, want %q", got, want)
	}
	repeated := approval.InputSummary{IsRepeated: true, Keys: "up enter", Command: "a"}
	if got, want := repeated.RequestText(), "repeated\n\nup enter\n1\na\n0\n"; got != want {
		t.Errorf("RequestText() = %q, want %q", got, want)
	}
	menu := approval.InputSummary{Keys: "enter", Command: "a", Marked: []string{"[No]", strings.Repeat("é", 600)}, Screen: "[Yes] [No]"}
	if got, want := menu.RequestText(), "first\n\nenter\n1\na\n2\n[No]\n"+strings.Repeat("é", 500)+"\n[Yes] [No]"; got != want {
		t.Errorf("RequestText() = %q, want %q", got, want)
	}
}

// Issue #21: only the input of that session goes, and it may be asked about again at
// once, because it was not the agent who gave up.
func TestAWithdrawnInputCanBeAskedAboutAgainAtOnce(t *testing.T) {
	queue := approval.NewQueue()
	asked := make(chan approval.Pending, 9)
	queue.OnAsked(func(pending approval.Pending) { asked <- pending })
	ask := func(kind approval.Kind, id session.ID) <-chan approval.Verdict {
		verdicts := make(chan approval.Verdict, 1)
		go func() {
			// The two that are left end with the test, which counts for nothing.
			decision, _ := queue.Ask(t.Context(), approval.Request{Kind: kind, SessionID: id, Text: "x"})
			verdicts <- decision.Verdict
		}()
		<-asked
		return verdicts
	}
	ask(approval.CommandKind, "command")
	ask(approval.InputKind, "other")
	for range 2 {
		withdrawn := ask(approval.InputKind, "a")
		queue.WithdrawInput("a")
		queue.WithdrawInput("command")
		if verdict := <-withdrawn; verdict != approval.Withdrawn {
			t.Errorf("verdict = %q, want %q", verdict, approval.Withdrawn)
		}
	}
	if left := queue.Pending(); len(left) != 2 {
		t.Errorf("%+v wait, want the command and the input of the other session", left)
	}
}
