package app

import (
	"context"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// FakeWindowStyler keeps the sheets it was given.
type FakeWindowStyler struct{ sheets []string }

func (f *FakeWindowStyler) Style(_ context.Context, sheet string) {
	f.sheets = append(f.sheets, sheet)
}

func TestSetEdgeRoundsOnlyAWindowThatFloats(t *testing.T) {
	styler := &FakeWindowStyler{}
	if err := NewWindowEdgeService(styler).SetEdge(t.Context(), WindowEdge{Radius: 32, Line: "#ffffff29"}); err != nil {
		t.Fatal(err)
	}
	if len(styler.sheets) != 1 {
		t.Fatalf("styled %d times, want once", len(styler.sheets))
	}
	line, corners, _ := strings.Cut(styler.sheets[0], "\n")
	if !strings.Contains(line, "outline: 1px solid #ffffff29") {
		t.Errorf("no line in %q", line)
	}
	if !strings.Contains(corners, "border-radius: 32px") {
		t.Errorf("no radius in %q", corners)
	}
	for _, state := range []string{"maximized", "fullscreen", "tiled", "tiled-top", "tiled-right", "tiled-bottom", "tiled-left", "uncomposited"} {
		if !strings.Contains(corners, ":not(."+state+")") {
			t.Errorf("a window that is %s would have round corners: %q", state, corners)
		}
	}
}

func TestSetEdgeRefusesWhatIsNoEdge(t *testing.T) {
	for _, edge := range []WindowEdge{
		{Radius: -1, Line: "#ffffff29"},
		{Radius: 65, Line: "#ffffff29"},
		{Radius: 18, Line: "#ffffff"},
		{Radius: 18, Line: "#ffffff29; } * { opacity: 0"},
	} {
		styler := &FakeWindowStyler{}
		if err := NewWindowEdgeService(styler).SetEdge(t.Context(), edge); err == nil || len(styler.sheets) != 0 {
			t.Errorf("SetEdge(%+v) = %v and styled %d times, want an error alone", edge, err, len(styler.sheets))
		}
	}
}

// With a solid window, GTK paints its own color where the corners are cut off.
func TestMainWindowLetsTheDesktopShowBesideItsCorners(t *testing.T) {
	if got := mainWindowOptions().BackgroundType; got != application.BackgroundTypeTransparent {
		t.Errorf("background type = %d, want transparent", got)
	}
}
