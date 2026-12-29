package app

import (
	"context"
	"errors"
	"sync/atomic"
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

// FakeFocusedWindow gets and loses the focus as the test says.
type FakeFocusedWindow struct{ change func(hasFocus bool) }

func (f *FakeFocusedWindow) onFocusChanged(listener func(hasFocus bool)) { f.change = listener }

// FakeNoticeSetting is on until the test or the service turns it off.
type FakeNoticeSetting struct {
	Off atomic.Bool
	Err error
}

func (f *FakeNoticeSetting) Enabled() bool { return !f.Off.Load() }

func (f *FakeNoticeSetting) SetEnabled(_ context.Context, isEnabled bool) error {
	if f.Err == nil {
		f.Off.Store(!isEnabled)
	}
	return f.Err
}

// noticesDesk is a user who has just left the window.
func noticesDesk(t *testing.T, notifier *FakeNotifier) (*approval.Queue, *FakeFocusedWindow, *approvalNotices) {
	t.Helper()
	queue, focus, window := approval.NewQueue(), &windowFocus{}, &FakeFocusedWindow{}
	sessions := &FakeSessionLister{Entries: []session.Entry{
		{SessionID: "saved", HostID: "h", Label: "web-1", Address: "203.0.113.7", User: "deploy"},
		{SessionID: "typed", Label: "deploy@203.0.113.7", Address: "203.0.113.7", User: "deploy"},
	}}
	notices := newApprovalNotices(queue, notifier, sessions, focus, &FakeNoticeSetting{})
	focus.watch(window)
	t.Cleanup(queue.Close)
	return queue, window, notices
}

// askAndWait returns once everybody heard of the request.
func askAndWait(t *testing.T, queue *approval.Queue, id session.ID) approval.Pending {
	t.Helper()
	asked := make(chan approval.Pending, 99)
	queue.OnAsked(func(pending approval.Pending) { asked <- pending })
	go func() {
		_, _ = queue.Ask(t.Context(), approval.Request{Kind: approval.CommandKind, SessionID: id, HostID: "h", Text: "rm -rf secret"})
	}()
	select {
	case pending := <-asked:
		return pending
	case <-time.After(10 * time.Second):
		t.Fatal("the request did not get to the queue")
		return approval.Pending{}
	}
}

func expectNotice(t *testing.T, notifier *FakeNotifier, want string) {
	t.Helper()
	select {
	case shown := <-notifier.Shown:
		if shown != want {
			t.Errorf("shown %q, want %q", shown, want)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("nothing was shown, want %q", want)
	}
}

// expectNoMore gives a notification that must not come the time to.
func expectNoMore(t *testing.T, notifier *FakeNotifier) {
	t.Helper()
	select {
	case shown := <-notifier.Shown:
		t.Errorf("shown %q, want nothing", shown)
	case <-time.After(50 * time.Millisecond):
	}
}

const (
	savedHostNotice = "Pegasus: The agent is waiting for your approval on web-1."
	otherHostNotice = "Pegasus: The agent is waiting for your approval."
)

func TestAWaitingApprovalIsNotifiedOnceWithTheNameOfTheHostOnly(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 9)}
	queue, window, notices := noticesDesk(t, notifier)
	askAndWait(t, queue, "saved")
	expectNotice(t, notifier, savedHostNotice)
	askAndWait(t, queue, "typed")
	expectNotice(t, notifier, otherHostNotice)
	window.change(true)
	window.change(false)
	expectNoMore(t, notifier)
	notices.close()
}

func TestLeavingTheWindowNotifiesOfWhatStillWaits(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 9)}
	queue, window, notices := noticesDesk(t, notifier)
	window.change(true)
	settled := make(chan approval.ID, 9)
	queue.OnSettled(func(id approval.ID) { settled <- id })
	answered := askAndWait(t, queue, "saved")
	askAndWait(t, queue, "typed")
	if err := queue.Answer(answered.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
		t.Fatal(err)
	}
	<-settled
	expectNoMore(t, notifier)
	window.change(false)
	expectNotice(t, notifier, otherHostNotice)
	window.change(true)
	window.change(false)
	expectNoMore(t, notifier)
	notices.close()
}

// A desktop that hangs must not keep the user from answering, nor tell of what
// they answered meanwhile.
func TestASlowDesktopHoldsNoRequestUp(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 99), Gate: make(chan struct{})}
	queue, _, notices := noticesDesk(t, notifier)
	settled := make(chan approval.ID, 99)
	queue.OnSettled(func(id approval.ID) { settled <- id })
	for range 2 * approval.MaxPending {
		pending := askAndWait(t, queue, "saved")
		if err := queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved}); err != nil {
			t.Fatal(err)
		}
		<-settled
	}
	close(notifier.Gate)
	notices.close()
	if shown := len(notifier.Shown); shown > 1 {
		t.Errorf("%d notifications, want at most the one on its way", shown)
	}
}

func TestTheUserTurnsNotificationsOffAndOn(t *testing.T) {
	notifier := &FakeNotifier{Shown: make(chan string, 9)}
	queue, window, notices := noticesDesk(t, notifier)
	defer notices.close()
	service := NewApprovalService(queue, nil, notices)
	if err := service.SetApprovalNotices(t.Context(), false); err != nil || service.ApprovalNotices() {
		t.Fatalf("SetApprovalNotices(false) = %v and ApprovalNotices() = %t", err, service.ApprovalNotices())
	}
	askAndWait(t, queue, "saved")
	expectNoMore(t, notifier)
	if err := service.SetApprovalNotices(t.Context(), true); err != nil {
		t.Fatal(err)
	}
	window.change(false)
	expectNotice(t, notifier, savedHostNotice)
	failing := NewApprovalService(queue, nil, &approvalNotices{setting: &FakeNoticeSetting{Err: errors.New("disk full")}})
	expectCode(t, failing.SetApprovalNotices(t.Context(), false), codeApprovalNoticeStorage)
}
