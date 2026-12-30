package app

import (
	"bytes"
	"errors"
	"image/png"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeWaitingRequests lists itself as what waits.
type FakeWaitingRequests []approval.Pending

func (f FakeWaitingRequests) Pending() []approval.Pending { return f }

// FakeQuittableWindow records what was asked of it, in order.
type FakeQuittableWindow struct{ Calls []string }

func (f *FakeQuittableWindow) showWindow() { f.Calls = append(f.Calls, "show") }

func (f *FakeQuittableWindow) requestQuit() { f.Calls = append(f.Calls, "quit") }

func trayPanelOver(block *FakeAgentBlock) (*trayPanel, *FakeQuittableWindow, *FakeEmitter) {
	window, emitter := &FakeQuittableWindow{}, &FakeEmitter{}
	panel := &trayPanel{
		sessions: &FakeSessionLister{Entries: []session.Entry{{SessionID: "a"}, {SessionID: "b"}}},
		requests: FakeWaitingRequests{{ID: "1"}, {ID: "2", Request: approval.Request{IsApproved: true}}},
		agent:    NewPanicService(block, FakeAgentInterrupter{}),
		window:   window, emit: emitter.emit,
	}
	return panel, window, emitter
}

func TestTheTrayCountsOnlyWhatTheUserHasToAnswer(t *testing.T) {
	panel, _, _ := trayPanelOver(&FakeAgentBlock{Blocked: true})
	if got, want := panel.look(), (trayLook{sessions: 2, waiting: 1, isAgentStopped: true}); got != want {
		t.Errorf("look() = %+v, want %+v", got, want)
	}
}

func TestTheTrayOpensQuitsAndShowsTheRequests(t *testing.T) {
	panel, window, emitter := trayPanelOver(&FakeAgentBlock{})
	panel.open()
	panel.quit()
	panel.showRequests()
	if want := []string{"show", "quit", "show"}; !slices.Equal(window.Calls, want) {
		t.Errorf("window calls = %v, want %v", window.Calls, want)
	}
	if !slices.Equal(emitter.Names, []string{trayRequestsWanted}) {
		t.Errorf("events = %v, want %s", emitter.Names, trayRequestsWanted)
	}
}

func TestTheTrayStopsTheAgentAtOnceAndAsksInTheWindowToAllowIt(t *testing.T) {
	block := &FakeAgentBlock{}
	panel, window, emitter := trayPanelOver(block)
	panel.stopOrAllowAgent()
	if !block.Blocked || len(window.Calls) != 0 {
		t.Fatalf("blocked = %t, window calls = %v; want it blocked without the window", block.Blocked, window.Calls)
	}
	panel.stopOrAllowAgent()
	if !block.Blocked || !slices.Equal(window.Calls, []string{"show"}) || !slices.Equal(emitter.Names, []string{trayAllowWanted}) {
		t.Errorf("blocked = %t, calls = %v, events = %v; want the question", block.Blocked, window.Calls, emitter.Names)
	}
}

func TestAStopThatIsNotSavedShowsTheWindow(t *testing.T) {
	panel, window, _ := trayPanelOver(&FakeAgentBlock{Err: errors.New("disk full")})
	panel.stopOrAllowAgent()
	if !slices.Equal(window.Calls, []string{"show"}) {
		t.Errorf("window calls = %v, want it shown", window.Calls)
	}
}

func TestTheTrayFollowsChangesOnceItIsShown(t *testing.T) {
	panel, _, _ := trayPanelOver(&FakeAgentBlock{})
	panel.noteChange()
	changes := 0
	panel.follow(func() { changes++ })
	panel.noteChange()
	if changes != 2 {
		t.Errorf("changes = %d, want the first look and one change", changes)
	}
}

func TestEveryMarkOfTheTrayHasItsOwnImage(t *testing.T) {
	seen := map[string]bool{}
	for mark := range trayIconNames {
		content, err := trayImage(mark)
		if err != nil {
			t.Fatalf("trayImage(%d) error = %v", mark, err)
		}
		if picture, err := png.Decode(bytes.NewReader(content)); err != nil || picture.Bounds().Dx() != 64 {
			t.Errorf("trayImage(%d) is not a PNG of 64 pixels: %v", mark, err)
		}
		seen[string(content)] = true
	}
	if len(seen) != 3 {
		t.Errorf("different images = %d, want 3", len(seen))
	}
}
