package session_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// openFor is what the open_session tool does.
func (d *commandDesk) openFor(t *testing.T, owner session.OwnerID) session.ID {
	t.Helper()
	id, err := d.Open(t.Context(), owner, savedHostID)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return id
}

func (d *commandDesk) setPrivate(t *testing.T, id session.ID, isPrivate bool) {
	t.Helper()
	if err := d.SetTabPrivate(id, isPrivate); err != nil {
		t.Fatalf("SetTabPrivate() error = %v", err)
	}
}

func TestAnAgentWorksInTheTabTheUserHasOpen(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.shows(t, "token=before\r\n")
	if got := desk.openFor(t, commandOwner); got != desk.id {
		t.Fatalf("Open() = %q, want the tab %q of the user", got, desk.id)
	}
	desk.expectController(t, session.ControllerAgent)
	desk.runs(t, "ls", "got ls", 2)
	if read := desk.readable(t); strings.Contains(read, "before") {
		t.Errorf("the agent reads %q, want nothing from before", read)
	}
	if own := desk.openFor(t, commandOwner); own == desk.id {
		t.Error("the second Open() of the client gave the same tab, want a session of its own")
	}
	if other := desk.openFor(t, otherOwner); other == desk.id {
		t.Error("another client got the tab too")
	}
}

func TestTheTabOnScreenIsTheOneTheAgentGets(t *testing.T) {
	desk := tabDesk(t, echoing)
	older, newer := desk.id, desk.openTab(t)
	desk.NoteShownTab(older)
	if got := desk.openFor(t, commandOwner); got != older {
		t.Errorf("Open() = %q, want the tab on screen", got)
	}
	desk.NoteShownTab("")
	if got := desk.openFor(t, otherOwner); got != newer {
		t.Errorf("Open() = %q for another client, want the tab opened last", got)
	}
}

func TestAnAgentGetsATabThatIsBusyWithTheUserInControl(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.press(t, "vi")
	if got := desk.openFor(t, commandOwner); got != desk.id {
		t.Fatalf("Open() = %q, want the tab of the user", got)
	}
	desk.expectController(t, session.ControllerUser)
	desk.refuses(t, session.ErrUserInControl)
}

func TestNoAgentGetsAPrivateTab(t *testing.T) {
	desk := tabDesk(t, echoing)
	expectAccess := func(want session.TabAccess) {
		t.Helper()
		if got := desk.TabAccess(t.Context(), desk.id); got != want {
			t.Errorf("TabAccess() = %q, want %q", got, want)
		}
	}
	expectAccess(session.TabOpen)
	desk.setPrivate(t, desk.id, true)
	expectAccess(session.TabPrivate)
	if got := desk.openFor(t, commandOwner); got == desk.id {
		t.Error("Open() gave a private tab")
	}
	desk.setPrivate(t, desk.id, false)
	if got := desk.openFor(t, otherOwner); got != desk.id {
		t.Errorf("Open() = %q, want the tab that is open again", got)
	}
	expectAccess(session.TabOpen)
	desk.setPrivate(t, desk.id, true)
	expectAccess(session.TabPrivate)
	if err := desk.HandBack(desk.id); !errors.Is(err, session.ErrNoAgentInSession) {
		t.Errorf("HandBack() error = %v, want the agent out of the tab", err)
	}
	desk.switches.AgentOff.Store(true)
	expectAccess(session.TabOutOfReach)
}

func TestTheSwitchOfATabIsForTheTabsOfTheUser(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	if err := desk.SetTabPrivate(desk.id, true); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("SetTabPrivate() error = %v for a session of the agent, want ErrUnknownSession", err)
	}
	if got := desk.TabAccess(t.Context(), desk.id); got != session.TabOutOfReach {
		t.Errorf("TabAccess() = %q, want %q", got, session.TabOutOfReach)
	}
}

// The approval of a command is the gesture that gives the terminal back.
func TestAnApprovalReturnsTheTerminalForItsCommand(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.openFor(t, commandOwner)
	desk.press(t, "x")
	if _, err := desk.CheckReturn(t.Context(), commandOwner, desk.id, "ls"); err != nil {
		t.Fatalf("CheckReturn() error = %v", err)
	}
	if _, err := desk.ReturnTo(t.Context(), commandOwner, desk.id); !errors.Is(err, session.ErrPromptNotClean) {
		t.Errorf("ReturnTo() error = %v over a line of the user, want ErrPromptNotClean", err)
	}
	desk.expectController(t, session.ControllerUser)
	desk.press(t, "\x03")
	eventually(t, "a clean prompt", func() bool { return desk.Controls()[0].Blocked == session.NotBlocked })
	ctx, err := desk.ReturnTo(t.Context(), commandOwner, desk.id)
	if err != nil {
		t.Fatalf("ReturnTo() error = %v", err)
	}
	if report, err := desk.RunCommand(ctx, commandOwner, desk.id, "ls"); err != nil || report.Output.Text != "got ls" {
		t.Errorf("RunCommand() = %+v, %v; want it run", report, err)
	}
	if _, err := desk.ReturnTo(t.Context(), otherOwner, desk.id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("ReturnTo() error = %v for another client, want ErrUnknownSession", err)
	}
}
