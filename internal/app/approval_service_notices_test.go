package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeNotifier publishes the notifications. It holds each one back until Gate,
// when there is one, is closed.
type FakeNotifier struct {
	Shown chan string
	Gate  chan struct{}
}

func (f *FakeNotifier) Notify(title, body string) {
	if f.Gate != nil {
		<-f.Gate
	}
	f.Shown <- title + ": " + body
}

func noticesDesk(t *testing.T, notifier *FakeNotifier) (*approval.Queue, *windowFocus, *approvalNotices) {
	t.Helper()
	queue, focus := approval.NewQueue(), &windowFocus{}
	sessions := &FakeSessionLister{Entries: []session.Entry{
		{SessionID: "saved", HostID: "h", Label: "web-1", Address: "203.0.113.7", User: "deploy"},
		{SessionID: "typed", Label: "deploy@203.0.113.7", Address: "203.0.113.7", User: "deploy"},
	}}
	notices := newApprovalNotices(queue, notifier, sessions, focus)
	t.Cleanup(queue.Close)
	return queue, focus, notices
}

// askAndWait returns once the request is on screen.
func askAndWait(t *testing.T, queue *approval.Queue, id session.ID) approval.Pending {
	t.Helper()
	before := len(queue.Pending())
	go func() {
		_, _ = queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: id, HostID: "h", Text: "rm -rf secret"})
	}()
	for limit := time.Now().Add(10 * time.Second); time.Now().Before(limit); time.Sleep(time.Millisecond) {
		if pending := queue.Pending(); len(pending) > before {
			return pending[before]
		}
	}
	t.Fatal("the request did not get to the queue")
	return approval.Pending{}
}

func TestAWaitingApprovalIsNotifiedOnceWithTheNameOfTheHostOnly(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 9)}
	queue, _, notices := noticesDesk(t, notifier)
	for id, want := range map[session.ID]string{
		"saved": "Pegasus: The agent is waiting for your approval on web-1.",
		"typed": "Pegasus: The agent is waiting for your approval.",
	} {
		askAndWait(t, queue, id)
		select {
		case shown := <-notifier.Shown:
			if shown != want || strings.Contains(shown, "secret") {
				t.Errorf("shown %q, want %q", shown, want)
			}
		case <-time.After(10 * time.Second):
			t.Fatalf("nothing was shown for %q", id)
		}
	}
	notices.close()
	if len(notifier.Shown) != 0 {
		t.Errorf("%d more notifications, want one for each request", len(notifier.Shown))
	}
}

func TestNothingIsNotifiedWhileTheWindowHasTheFocus(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 9)}
	queue, focus, notices := noticesDesk(t, notifier)
	focus.hasFocus.Store(true)
	asked := make(chan struct{})
	queue.OnAsked(func(approval.Pending) { close(asked) }) // told after the notices
	askAndWait(t, queue, "saved")
	<-asked
	if len(notices.waiting) != 0 {
		t.Error("a notification is on its way")
	}
	notices.close()
	if len(notifier.Shown) != 0 {
		t.Errorf("shown %q, want nothing", <-notifier.Shown)
	}
}

// A desktop that hangs must not keep the user from answering.
func TestASlowDesktopHoldsNoRequestUp(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 99), Gate: make(chan struct{})}
	queue, _, notices := noticesDesk(t, notifier)
	for range 2 * approval.MaxPending {
		pending := askAndWait(t, queue, "saved")
		if err := queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
			t.Fatal(err)
		}
	}
	close(notifier.Gate)
	notices.close()
	if shown := len(notifier.Shown); shown > approval.MaxPending+1 {
		t.Errorf("%d notifications, want at most %d", shown, approval.MaxPending+1)
	}
}
