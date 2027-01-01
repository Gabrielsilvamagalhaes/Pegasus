package app

import (
	"reflect"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeSessionLister reports Entries as the live sessions.
type FakeSessionLister struct{ Entries []session.Entry }

func (f *FakeSessionLister) List() []session.Entry { return f.Entries }

// FakeClosingWindow closes as a Wails window does: hooks first, which may keep
// it open.
type FakeClosingWindow struct {
	Closed    bool
	intercept func(keep func())
}

func (f *FakeClosingWindow) onClosing(intercept func(keep func())) { f.intercept = intercept }

func (f *FakeClosingWindow) close() {
	kept := false
	f.intercept(func() { kept = true })
	f.Closed = !kept
}

// FakeWindowTray takes the window while IsOpen, and counts the notes.
type FakeWindowTray struct {
	IsOpen bool
	Noted  int
}

func (f *FakeWindowTray) takesWindow() bool { return f.IsOpen }

func (f *FakeWindowTray) noteWindowHidden() { f.Noted++ }

// FakeEmitter records the events emitted.
type FakeEmitter struct {
	Names []string
	Data  []any
}

func (f *FakeEmitter) emit(name string, data ...any) bool {
	f.Names = append(f.Names, name)
	f.Data = append(f.Data, data...)
	return false
}

// asksAbout is whether the question is about want, where no agent is an empty list.
func asksAbout(asked any, want CloseRequested) bool {
	if want.WorkingAgents == nil {
		want.WorkingAgents = []chat.AgentNumber{}
	}
	return reflect.DeepEqual(asked, want)
}

// FakeChatAgentLister reports Agents as those of the chat.
type FakeChatAgentLister struct{ Agents chat.Status }

func (f *FakeChatAgentLister) Status() chat.Status { return f.Agents }

func raiserOf(window raisableWindow) *mainWindowRaiser {
	raiser := &mainWindowRaiser{}
	raiser.watch(window)
	return raiser
}

func guardedWindow(entries ...session.Entry) (*WindowCloseGuard, *FakeClosingWindow, *FakeEmitter) {
	window, emitter := &FakeClosingWindow{}, &FakeEmitter{}
	guard := newWindowCloseGuard(&FakeSessionLister{Entries: entries}, &FakeWindowTray{}, raiserOf(&FakeRaisableWindow{}), emitter.emit)
	guard.watch(window)
	return guard, window, emitter
}

func TestWindowWithoutSessionsClosesAtOnce(t *testing.T) {
	_, window, emitter := guardedWindow()
	window.close()
	if !window.Closed || len(emitter.Data) != 0 {
		t.Errorf("closed = %t, events = %v, want closed without asking", window.Closed, emitter.Data)
	}
}

func TestWindowWithSessionsClosesOnlyOnceConfirmed(t *testing.T) {
	guard, window, emitter := guardedWindow(session.Entry{SessionID: "a"}, session.Entry{SessionID: "b"})
	window.close()
	if window.Closed || len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], CloseRequested{ActiveSessions: 2}) {
		t.Fatalf("closed = %t, events = %v, want it open and asked once", window.Closed, emitter.Data)
	}
	guard.ConfirmClose()
	if !window.Closed {
		t.Error("window stayed open after ConfirmClose()")
	}
}

func TestConfirmCloseWithoutAWindowDoesNothing(_ *testing.T) {
	newWindowCloseGuard(&FakeSessionLister{}, &FakeWindowTray{}, &mainWindowRaiser{}, (&FakeEmitter{}).emit).ConfirmClose()
}

func TestWindowWithUnappliedChangesAsksWithoutAnySession(t *testing.T) {
	guard, window, emitter := guardedWindow()
	guard.NoteUnappliedChanges(3)
	window.close()
	if window.Closed || len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], CloseRequested{UnappliedChanges: 3}) {
		t.Fatalf("closed = %t, events = %v, want it open and asked once", window.Closed, emitter.Data)
	}
	guard.NoteUnappliedChanges(0)
	if window.close(); !window.Closed {
		t.Error("window stayed open with every change applied")
	}
}

func TestWindowWithUnsavedFilesAsksWithoutAnySession(t *testing.T) {
	guard, window, emitter := guardedWindow()
	guard.NoteUnsavedFiles(2)
	window.close()
	if window.Closed || len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], CloseRequested{UnsavedFiles: 2}) {
		t.Fatalf("closed = %t, events = %v, want it open and asked once", window.Closed, emitter.Data)
	}
	guard.NoteUnsavedFiles(0)
	if window.close(); !window.Closed {
		t.Error("window stayed open with everything saved")
	}
}

// trayedWindow is a window that closes to the tray.
func trayedWindow(entries ...session.Entry) (*WindowCloseGuard, *FakeClosingWindow, *FakeRaisableWindow, *FakeEmitter) {
	window, shown, emitter := &FakeClosingWindow{}, &FakeRaisableWindow{}, &FakeEmitter{}
	tray := &FakeWindowTray{IsOpen: true}
	guard := newWindowCloseGuard(&FakeSessionLister{Entries: entries}, tray, raiserOf(shown), emitter.emit)
	guard.watch(window)
	return guard, window, shown, emitter
}

func TestClosingToTheTrayHidesWithoutAsking(t *testing.T) {
	guard, window, shown, emitter := trayedWindow(session.Entry{SessionID: "a"})
	window.close()
	if window.Closed || !slices.Equal(shown.Calls, []string{"hide"}) || len(emitter.Names) != 0 {
		t.Errorf("closed = %t, calls = %v, events = %v; want it hidden only", window.Closed, shown.Calls, emitter.Names)
	}
	if noted := guard.tray.(*FakeWindowTray).Noted; noted != 1 {
		t.Errorf("notes = %d, want 1", noted)
	}
	guard.showWindow()
	if want := []string{"hide", "show", "unminimise", "focus"}; !slices.Equal(shown.Calls, want) {
		t.Errorf("calls = %v, want %v", shown.Calls, want)
	}
}

func TestQuittingWithNothingOpenClosesForGood(t *testing.T) {
	guard, window, shown, emitter := trayedWindow()
	guard.requestQuit()
	if !window.Closed || len(shown.Calls) != 0 || len(emitter.Names) != 0 {
		t.Errorf("closed = %t, calls = %v, events = %v; want closed at once", window.Closed, shown.Calls, emitter.Names)
	}
}

func TestQuittingAsksInTheWindowWhenItWouldEndSomething(t *testing.T) {
	guard, window, shown, emitter := trayedWindow(session.Entry{SessionID: "a"})
	window.close()
	guard.requestQuit()
	if window.Closed || !slices.Contains(shown.Calls, "show") {
		t.Fatalf("closed = %t, calls = %v; want it open and shown", window.Closed, shown.Calls)
	}
	if len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], CloseRequested{ActiveSessions: 1}) {
		t.Errorf("events = %v, want the question", emitter.Data)
	}
	if guard.ConfirmClose(); !window.Closed {
		t.Error("the window stayed open once quitting was confirmed")
	}
}

func TestQuittingAsksWhileDatabaseChangesWait(t *testing.T) {
	guard, window, _, emitter := trayedWindow()
	guard.NoteUnappliedChanges(2)
	guard.requestQuit()
	want := CloseRequested{UnappliedChanges: 2}
	if window.Closed || len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], want) {
		t.Errorf("closed = %t, events = %v; want it open and %v", window.Closed, emitter.Data, want)
	}
}

func TestWindowAsksWhileAnAgentOfTheChatWorks(t *testing.T) {
	guard, window, emitter := guardedWindow()
	lister := &FakeChatAgentLister{Agents: chat.Status{IsSeveral: true, Agents: []chat.Agent{
		{Number: 1, State: chat.AgentDone}, {Number: 2, State: chat.AgentCutOff}, {Number: 3, State: chat.AgentWorking},
	}}}
	guard.followAgents(lister)
	window.close()
	want := CloseRequested{WorkingAgents: []chat.AgentNumber{3}, IsSeveral: true}
	if window.Closed || len(emitter.Data) != 1 || !asksAbout(emitter.Data[0], want) {
		t.Fatalf("closed = %t, events = %v; want it open and %v", window.Closed, emitter.Data, want)
	}
	lister.Agents.Agents[2].State = chat.AgentDone
	if window.close(); !window.Closed {
		t.Error("window stayed open with every agent done")
	}
}
