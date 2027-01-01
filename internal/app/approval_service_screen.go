package app

import (
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/termscreen"
)

// ScreenToApprove is the whole screen of a full-screen program that an input is for, as the
// agent reads it (issue #35).
//
//	screen, err := service.ApprovalScreen(asked.ID)
type ScreenToApprove struct {
	Columns int `json:"columns"`
	// Rows holds every row of the screen in stretches of one style, without blanks at its end.
	Rows [][]termscreen.Span `json:"rows"`
	// CursorRow and CursorColumn count from 1. They are 0 while the program hides the cursor.
	CursorRow    int `json:"cursorRow"`
	CursorColumn int `json:"cursorColumn"`
	// CursorText is the text of the row that the cursor is in.
	CursorText string `json:"cursorText"`
	// Marked is what the program highlights.
	Marked []string `json:"marked"`
	// IsLive is set while the program draws by itself. The approval then holds for what is
	// marked and for the cursor.
	IsLive bool `json:"isLive"`
	// Version changes when one of those does. ApproveScreen takes it.
	Version int `json:"version"`
}

// ApprovalScreen returns the screen that a request which waits is about, as it is now. Nothing
// tells of a change: whoever shows it asks again.
//
//	screen, err := service.ApprovalScreen(asked.ID)
func (a *ApprovalService) ApprovalScreen(id approval.ID) (ScreenToApprove, error) {
	for _, pending := range a.queue.Pending() {
		if pending.ID == id && pending.Screen != nil {
			return screenToApprove(pending.Screen.Look()), nil
		}
	}
	return ScreenToApprove{}, &CodedError{Code: codeApprovalNotPending, Detail: "the request does not wait, or is about no full screen"}
}

func screenToApprove(look session.ScreenLook) ScreenToApprove {
	picture := look.Picture
	screen := ScreenToApprove{
		Columns: picture.Columns, Rows: picture.Spans(), Marked: picture.Marked(), IsLive: look.IsLive, Version: look.Version,
	}
	if picture.IsCursorShown {
		screen.CursorRow, screen.CursorColumn = picture.CursorRow, picture.CursorColumn
		screen.CursorText = picture.RowText(picture.CursorRow)
	}
	return screen
}

// ApproveScreen is ApproveOnce for a request with a screen. version is the one of the screen that
// the user read: when the program is at another place by now, nothing is approved and the
// request still waits.
//
//	err := service.ApproveScreen(asked.ID, screen.Version)
func (a *ApprovalService) ApproveScreen(id approval.ID, version int) error {
	return a.answer(id, approval.Decision{Verdict: approval.Approved, ScreenVersion: version})
}
