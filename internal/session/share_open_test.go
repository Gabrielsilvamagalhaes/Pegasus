package session_test

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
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

// The tab keeps its choice through every connection that is lost.
func TestAPrivateTabStaysPrivateWhenItConnectsAgain(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.setPrivate(t, desk.id, true)
	for range 2 {
		ended := desk.id
		if err := desk.registry.Sessions().Close(ended); err != nil {
			t.Fatal(err)
		}
		if !desk.IsKeptPrivate(ended) {
			t.Fatal("IsKeptPrivate() = false for a private tab that ended")
		}
		opened, err := desk.hosts.OpenPrivate(t.Context(), savedHostID, ssh.WindowSize{Columns: 80, Rows: 24})
		if err != nil {
			t.Fatal(err)
		}
		if got := desk.TabAccess(t.Context(), opened); got != session.TabPrivate {
			t.Errorf("TabAccess() = %q from the first moment, want %q", got, session.TabPrivate)
		}
		desk.KeepPrivacy(opened)
		desk.id = opened
	}
	if got := desk.openFor(t, commandOwner); got == desk.id {
		t.Error("Open() gave a private tab that connected again")
	}
	desk.setPrivate(t, desk.id, false)
	desk.KeepPrivacy(desk.id)
	if got := desk.TabAccess(t.Context(), desk.id); got != session.TabOpen {
		t.Errorf("TabAccess() = %q, want the choice of the user to stay", got)
	}
}

// A tab of the last time has no session that ended to take its privacy from.
func TestATabOfTheLastTimeKeepsItsPrivacy(t *testing.T) {
	desk := tabDesk(t, echoing)
	for isPrivate, want := range map[bool]session.TabAccess{true: session.TabPrivate, false: session.TabOpen} {
		last := session.LastTab{Directory: "/srv", Private: isPrivate}
		opened, err := desk.hosts.OpenAgain(t.Context(), savedHostID, ssh.WindowSize{Columns: 80, Rows: 24}, last)
		if err != nil {
			t.Fatal(err)
		}
		if got := desk.TabAccess(t.Context(), opened); got != want {
			t.Errorf("TabAccess() = %q from the first moment, want %q", got, want)
		}
	}
}

func TestTwoCallsAtOnceGiveOneTab(t *testing.T) {
	desk := tabDesk(t, echoing)
	other := desk.openTab(t)
	var calls sync.WaitGroup
	for _, tab := range []session.ID{desk.id, other} {
		calls.Go(func() { _ = desk.Share(t.Context(), commandOwner, tab) })
	}
	calls.Wait()
	if desk.IsSharedWith(commandOwner, desk.id) == desk.IsSharedWith(commandOwner, other) {
		t.Error("the client has both tabs or none, want one")
	}
}

func TestTheTabChosenInTheChatGoesBeforeTheOneOnScreen(t *testing.T) {
	desk := tabDesk(t, echoing)
	chosen, onScreen := desk.id, desk.openTab(t)
	desk.NoteChatTab(commandOwner, chosen)
	desk.NoteShownTab(onScreen)
	if got := desk.openFor(t, commandOwner); got != chosen {
		t.Errorf("Open() = %q, want the tab chosen in the chat", got)
	}
	if got := desk.openFor(t, otherOwner); got != onScreen {
		t.Errorf("Open() = %q, want the tab on screen", got)
	}
}

func TestEachAgentOfTheChatGetsTheTabChosenForIt(t *testing.T) {
	desk := tabDesk(t, echoing)
	first, second := desk.id, desk.openTab(t)
	desk.NoteShownTab(second)
	desk.NoteChatTab(commandOwner, first)
	desk.NoteChatTab(otherOwner, second)
	if got := desk.openFor(t, commandOwner); got != first {
		t.Errorf("Open() = %q, want the tab chosen for this agent, %q", got, first)
	}
	if got := desk.openFor(t, otherOwner); got != second {
		t.Errorf("Open() = %q, want the tab chosen for the other agent, %q", got, second)
	}
	if owned := desk.OwnedIDs(otherOwner); len(owned) != 1 || owned[0] != second {
		t.Errorf("OwnedIDs() = %v, want %q alone", owned, second)
	}
}

func TestTheTabOfTheChatIsKnownWhileItIsOpen(t *testing.T) {
	desk := tabDesk(t, echoing)
	first, second := desk.id, desk.openTab(t)
	if got := desk.ChatTab(commandOwner); got != "" {
		t.Errorf("ChatTab() = %q, want none", got)
	}
	desk.NoteChatTab("", first)
	desk.NoteChatTab(otherOwner, second)
	if got := desk.ChatTab(commandOwner); got != first {
		t.Errorf("ChatTab() = %q, want that of the only agent, %q", got, first)
	}
	if got := desk.ChatTab(otherOwner); got != second {
		t.Errorf("ChatTab() = %q, want the one chosen for this agent, %q", got, second)
	}
	desk.NoteChatTab("", "gone")
	if got := desk.ChatTab(commandOwner); got != "" {
		t.Errorf("ChatTab() = %q, want none for a session that ended", got)
	}
}
