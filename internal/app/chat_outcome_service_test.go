package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

// FakeOpeningNotifier publishes the notifications that a click can open.
type FakeOpeningNotifier struct{ Shown chan OpeningNotice }

func (f *FakeOpeningNotifier) NotifyOpening(notice OpeningNotice) { f.Shown <- notice }

type emittedEvent struct {
	name string
	data any
}

type chatOutcomesFixture struct {
	*ChatOutcomeService
	notifier *FakeOpeningNotifier
	setting  *FakeNoticeSetting
	focus    *windowFocus
	events   chan emittedEvent
	raised   chan struct{}
}

func newChatOutcomesFixture(t *testing.T) *chatOutcomesFixture {
	t.Helper()
	f := &chatOutcomesFixture{
		notifier: &FakeOpeningNotifier{Shown: make(chan OpeningNotice, 9)}, setting: &FakeNoticeSetting{},
		focus: &windowFocus{}, events: make(chan emittedEvent, 9), raised: make(chan struct{}, 9),
	}
	f.ChatOutcomeService = newChatOutcomeService(chatOutcomeDesk{
		notifier: f.notifier, setting: f.setting, focus: f.focus,
		raise: func() { f.raised <- struct{}{} },
		emit:  func(name string, data ...any) bool { f.events <- emittedEvent{name, data[0]}; return true },
	})
	t.Cleanup(func() { _ = f.ServiceShutdown() })
	return f
}

func TestAnOutcomeIsToldWhereTheUserIs(t *testing.T) {
	outcome := chat.Outcome{Kind: chat.OutcomeFinished, Agent: 1, Title: "Is it full?", HostName: "web-1"}
	for name, c := range map[string]struct{ isFocused, isOff, isOnDesktop bool }{
		"away":             {isOnDesktop: true},
		"in the window":    {isFocused: true},
		"away, turned off": {isOff: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newChatOutcomesFixture(t)
			f.focus.hasFocus.Store(c.isFocused)
			f.setting.Off.Store(c.isOff)
			f.add(outcome)
			want := ChatOutcome{Kind: chat.OutcomeFinished, Agent: 1, Title: "Is it full?", HostName: "web-1", IsOnDesktop: c.isOnDesktop}
			if got := receive(t, f.events); got.name != chatOutcomeTold || got.data != want {
				t.Errorf("emitted %+v, want %+v", got, want)
			}
			_ = f.ServiceShutdown()
			if got := len(f.notifier.Shown) == 1; got != c.isOnDesktop {
				t.Errorf("on the desktop: %t, want %t", got, c.isOnDesktop)
			}
		})
	}
}

func TestAClickOnTheNoticeShowsTheChatOfItsAgent(t *testing.T) {
	f := newChatOutcomesFixture(t)
	f.add(chat.Outcome{Kind: chat.OutcomeFinished, Agent: 2, IsOneOfSeveral: true})
	receive(t, f.events)
	receive(t, f.notifier.Shown).OnClick()
	receive(t, f.raised)
	if got := receive(t, f.events); got.name != chatWanted || got.data != (ChatWanted{Agent: 2}) {
		t.Errorf("emitted %+v, want the chat of agent 2", got)
	}
}

// A notification stays on the lock screen, so it has nothing of the chat.
func TestTheNoticeNamesTheServerAndNothingOfTheChat(t *testing.T) {
	failure := &chat.Failure{Kind: chat.FailureOther, Detail: "secret detail"}
	for want, outcome := range map[string]chat.Outcome{
		"The agent finished on web-1.":               {Kind: chat.OutcomeFinished, Agent: 1, Title: "secret", HostName: "web-1"},
		"The agent finished.":                        {Kind: chat.OutcomeFinished, Agent: 1, Title: "secret"},
		"Agent 2 could not finish on web-2.":         {Kind: chat.OutcomeFailed, Agent: 2, IsOneOfSeveral: true, HostName: "web-2", Failure: failure},
		"The agents wait for you to let them go on.": {Kind: chat.OutcomePaused, Agent: 2, IsOneOfSeveral: true, Title: "secret"},
	} {
		if got := chatNoticeText(outcome); got != want {
			t.Errorf("chatNoticeText(%+v) = %q, want %q", outcome, got, want)
		}
	}
}

func TestChatNoticesAreKeptAsChosen(t *testing.T) {
	f := newChatOutcomesFixture(t)
	if !f.ChatNotices() {
		t.Error("ChatNotices() = false by default")
	}
	if err := f.SetChatNotices(context.Background(), false); err != nil || f.ChatNotices() {
		t.Errorf("SetChatNotices(false) = %v, now %t", err, f.ChatNotices())
	}
	f.setting.Err = errors.New("disk full")
	expectCode(t, f.SetChatNotices(context.Background(), true), codeChatNoticesNotSaved)
}
