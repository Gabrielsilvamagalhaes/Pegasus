package app

import (
	"context"
	"fmt"
	"regexp"
)

// maxWindowRadius is far more than any theme asks for.
const maxWindowRadius = 64

// lineColor is what may go into a style sheet of GTK: eight digits, the last two the opacity.
var lineColor = regexp.MustCompile(`^#[0-9a-fA-F]{8}$`)

// WindowEdge is how the window ends on the desktop.
//
//	WindowEdge{Radius: 18, Line: "#414b61ff"}
type WindowEdge struct {
	// Radius of the corners in pixels, while the window is neither maximized nor
	// against an edge of the screen.
	Radius int `json:"radius"`
	// Line is the color of the line along the edge, as #rrggbbaa.
	Line string `json:"line"`
}

// styleSheet returns the style of the window in the CSS of GTK, which names the state of
// a window by itself: corners against the edge of the screen would show what is behind.
// Only uncomposited is a name of ours, from gtkWindowStyler.
//
//	sheet := edge.styleSheet()
func (e WindowEdge) styleSheet() (string, error) {
	if e.Radius < 0 || e.Radius > maxWindowRadius {
		return "", fmt.Errorf("invalid window radius %d: expected 0-%d", e.Radius, maxWindowRadius)
	}
	if !lineColor.MatchString(e.Line) {
		return "", fmt.Errorf("invalid window line %q: expected #rrggbbaa", e.Line)
	}
	return fmt.Sprintf(`.%[1]s > box { outline: 1px solid %[2]s; outline-offset: -1px; }
.%[1]s:not(.maximized):not(.fullscreen):not(.tiled):not(.tiled-top):not(.tiled-right):not(.tiled-bottom):not(.tiled-left):not(.uncomposited) > box { border-radius: %[3]dpx; }`,
		edgedWindowClass, e.Line, e.Radius), nil
}

// windowStyler gives the window that made a call a style sheet of GTK.
type windowStyler interface {
	Style(ctx context.Context, sheet string)
}

// WindowEdgeService cuts the corners of the window, which has no frame of the system.
//
//	service := NewWindowEdgeService(&gtkWindowStyler{})
type WindowEdgeService struct {
	styler windowStyler
}

// NewWindowEdgeService returns the service over what styles the window.
//
//	application.NewService(NewWindowEdgeService(&gtkWindowStyler{}))
func NewWindowEdgeService(styler windowStyler) *WindowEdgeService {
	return &WindowEdgeService{styler: styler}
}

// SetEdge gives the window the edge that goes with its theme.
//
//	err := service.SetEdge(ctx, WindowEdge{Radius: 18, Line: "#414b61ff"})
func (s *WindowEdgeService) SetEdge(ctx context.Context, edge WindowEdge) error {
	sheet, err := edge.styleSheet()
	if err != nil {
		return err
	}
	s.styler.Style(ctx, sheet)
	return nil
}
