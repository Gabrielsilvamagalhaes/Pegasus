package app

import (
	"testing"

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

// FakeEmitter records the events emitted.
type FakeEmitter struct{ Data []any }

func (f *FakeEmitter) emit(_ string, data ...any) bool {
	f.Data = append(f.Data, data...)
	return false
}

func guardedWindow(entries ...session.Entry) (*WindowCloseGuard, *FakeClosingWindow, *FakeEmitter) {
	window, emitter := &FakeClosingWindow{}, &FakeEmitter{}
	guard := newWindowCloseGuard(&FakeSessionLister{Entries: entries}, emitter.emit)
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
	if window.Closed || len(emitter.Data) != 1 || emitter.Data[0] != (CloseRequested{ActiveSessions: 2}) {
		t.Fatalf("closed = %t, events = %v, want it open and asked once", window.Closed, emitter.Data)
	}
	guard.ConfirmClose()
	if !window.Closed {
		t.Error("window stayed open after ConfirmClose()")
	}
}

func TestConfirmCloseWithoutAWindowDoesNothing(_ *testing.T) {
	newWindowCloseGuard(&FakeSessionLister{}, (&FakeEmitter{}).emit).ConfirmClose()
}

func TestWindowWithUnsavedFilesAsksWithoutAnySession(t *testing.T) {
	guard, window, emitter := guardedWindow()
	guard.NoteUnsavedFiles(2)
	window.close()
	if window.Closed || len(emitter.Data) != 1 || emitter.Data[0] != (CloseRequested{UnsavedFiles: 2}) {
		t.Fatalf("closed = %t, events = %v, want it open and asked once", window.Closed, emitter.Data)
	}
	guard.NoteUnsavedFiles(0)
	if window.close(); !window.Closed {
		t.Error("window stayed open with everything saved")
	}
}
