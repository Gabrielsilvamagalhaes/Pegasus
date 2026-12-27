package app

import (
	"fmt"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeNoticeLog keeps what the user would see.
type FakeNoticeLog struct{ Notices []string }

func (f *FakeNoticeLog) Notify(title, body string) { f.Notices = append(f.Notices, title+" | "+body) }

// FakeWaitingCommandSource tells its listeners one after the other.
type FakeWaitingCommandSource struct {
	listeners []func(session.CommandWaiting)
}

func (f *FakeWaitingCommandSource) OnCommandWaiting(listener func(session.CommandWaiting)) {
	f.listeners = append(f.listeners, listener)
}

func (f *FakeWaitingCommandSource) tell(changed session.CommandWaiting) {
	for _, listener := range f.listeners {
		listener(changed)
	}
}

// FakeWatchedCommands lists Waiting.
type FakeWatchedCommands struct{ Waiting []session.CommandWaiting }

func (f FakeWatchedCommands) WaitingCommands() []session.CommandWaiting { return f.Waiting }

func TestAWaitingCommandReachesTheFrontendAndTheUser(t *testing.T) {
	notifier, emitted := &FakeNoticeLog{}, []string{}
	source := &FakeWaitingCommandSource{}
	announceWaitingCommands(source, notifier, func(name string, data ...any) bool {
		emitted = append(emitted, fmt.Sprintf("%s %+v", name, data))
		return false
	})
	source.tell(session.CommandWaiting{SessionID: "s", HostName: "web-1", Waiting: true, Notify: true})
	source.tell(session.CommandWaiting{SessionID: "s", HostName: "web-1", Waiting: true})
	source.tell(session.CommandWaiting{SessionID: "s", HostName: "web-1"})
	if len(source.listeners) != 2 {
		t.Errorf("%d listeners, want one that a hung desktop cannot hold up", len(source.listeners))
	}
	want := []string{"Pegasus | web-1: a command of the agent may be waiting for your input."}
	if !slices.Equal(notifier.Notices, want) {
		t.Errorf("notices = %q, want %q", notifier.Notices, want)
	}
	if len(emitted) != 3 || emitted[0] != "session:command-waiting [{SessionID:s HostName:web-1 Waiting:true Notify:true}]" {
		t.Errorf("emitted %q, want every change", emitted)
	}
}

func TestCommandStatusServiceListsTheWaitingCommands(t *testing.T) {
	waiting := []session.CommandWaiting{{SessionID: "s", HostName: "web-1", Waiting: true}}
	service := NewCommandStatusService(FakeWatchedCommands{Waiting: waiting})
	if listed := service.ListWaitingCommands(); !slices.Equal(listed, waiting) {
		t.Errorf("ListWaitingCommands() = %+v, want %+v", listed, waiting)
	}
}
