package session_test

import (
	"errors"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const otherOwner session.OwnerID = "two"

// tabDesk is a commandDesk with a tab of the user, at the first prompt that takes
// commands, and two connected agents.
func tabDesk(t *testing.T, run sessiontest.FakeCommand) *commandDesk {
	t.Helper()
	desk := newCommandDesk(t, shortLimits(), run)
	desk.Connect(otherOwner)
	desk.id = desk.openTab(t)
	return desk
}

func (d *commandDesk) openTab(t *testing.T) session.ID {
	t.Helper()
	id, err := d.hosts.Open(t.Context(), savedHostID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	eventually(t, "the first clean prompt", func() bool { return d.CheckShare(t.Context(), id) == nil })
	return id
}

// crowd opens sessions of other agents, none of which has its share full or the tab.
func (d *commandDesk) crowd(t *testing.T, sessions int) {
	t.Helper()
	if d.CheckShare(t.Context(), d.id) == nil {
		d.setPrivate(t, d.id, true)
		defer d.setPrivate(t, d.id, false)
	}
	for number := range sessions {
		owner := []session.OwnerID{"crowd-1", "crowd-2"}[number%2]
		d.Connect(owner)
		if _, err := d.Open(t.Context(), owner, savedHostID); err != nil {
			t.Fatalf("Open() error = %v", err)
		}
	}
}

func (d *commandDesk) share(t *testing.T, owner session.OwnerID) {
	t.Helper()
	if err := d.Share(t.Context(), owner, d.id); err != nil {
		t.Fatalf("Share() error = %v", err)
	}
}

// shows prints text in the terminal and waits until the user sees it.
func (d *commandDesk) shows(t *testing.T, text string) {
	t.Helper()
	d.server.Shell(0).Print(text)
	eventually(t, "the output", func() bool { return strings.HasSuffix(d.observer.Output(), text) })
}

// readable is all the agent can read of the terminal by any means.
func (d *commandDesk) readable(t *testing.T) string {
	t.Helper()
	screen, err := d.ReadScreen(t.Context(), commandOwner, d.id, 0)
	if err != nil {
		t.Fatalf("ReadScreen() error = %v", err)
	}
	report, _ := d.CommandOutput(t.Context(), commandOwner, d.id, 0)
	turn, err := d.ReadScreenOfUser(t.Context(), commandOwner, d.id)
	if err != nil {
		t.Fatalf("ReadScreenOfUser() error = %v", err)
	}
	return screen.Lines.Text + "\n" + report.Output.Text + "\n" + report.Screen.Text + "\n" + turn.Text
}

// isLost checks that the agent reaches the session in no way.
func (d *commandDesk) isLost(t *testing.T) {
	t.Helper()
	if d.IsSharedWith(commandOwner, d.id) {
		t.Error("IsSharedWith() = true, want false")
	}
	_, find := d.Find(t.Context(), commandOwner, d.id)
	_, run := d.RunCommand(t.Context(), commandOwner, d.id, "never")
	_, output := d.CommandOutput(t.Context(), commandOwner, d.id, 0)
	_, screen := d.ReadScreen(t.Context(), commandOwner, d.id, 0)
	_, turn := d.ReadScreenOfUser(t.Context(), commandOwner, d.id)
	for name, err := range map[string]error{
		"Find": find, "RunCommand": run, "CommandOutput": output, "ReadScreen": screen, "ReadScreenOfUser": turn,
		"Close": d.Close(t.Context(), commandOwner, d.id),
	} {
		if !errors.Is(err, session.ErrUnknownSession) {
			t.Errorf("%s() error = %v, want ErrUnknownSession", name, err)
		}
	}
	if listed, err := d.List(t.Context(), commandOwner); err != nil || len(listed) != 0 {
		t.Errorf("List() = %+v, %v; want nothing", listed, err)
	}
}

// isTheUsers checks that the tab is as it was before it was shared.
func (d *commandDesk) isTheUsers(t *testing.T) {
	t.Helper()
	if listed := d.registry.List(); len(listed) != 1 || listed[0].Shared || listed[0].Opener != session.OpenerUser {
		t.Fatalf("registered %+v, want the tab of the user, not shared", listed)
	}
	if err := d.HandBack(d.id); !errors.Is(err, session.ErrNoAgentInSession) {
		t.Errorf("HandBack() error = %v, want ErrNoAgentInSession", err)
	}
	d.press(t, "\x03")
	d.press(t, "still mine\r")
	eventually(t, "the line of the user", func() bool { return strings.Contains(d.observer.Output(), "still mine") })
}

func TestASharedTabStartsWithTheUserAndHidesWhatItShowed(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.isLost(t)
	desk.shows(t, "token=before\r\n")
	typed := desk.server.Shell(0).Typed()
	desk.share(t, commandOwner)
	desk.expectController(t, session.ControllerUser)
	if found, _ := desk.Find(t.Context(), commandOwner, desk.id); !found.Shared || found.HostName != "web-1" {
		t.Errorf("Find() = %+v, want it marked as shared", found)
	}
	if !desk.IsSharedWith(commandOwner, desk.id) || desk.IsSharedWith(otherOwner, desk.id) {
		t.Error("IsSharedWith() does not tell the client that has the tab from another")
	}
	desk.refuses(t, session.ErrUserInControl)
	desk.shows(t, "after\r\n")
	if read := desk.readable(t); strings.TrimSpace(read) != "" {
		t.Errorf("the agent reads %q, want nothing before the hand-over", read)
	}
	if now := desk.server.Shell(0).Typed(); now != typed {
		t.Errorf("typed %q since, want nothing", strings.TrimPrefix(now, typed))
	}
	desk.handBack(t)
	if read := desk.readable(t); !strings.Contains(read, "after") || strings.Contains(read, "before") {
		t.Errorf("the agent reads %q, want only what came after", read)
	}
	desk.runs(t, "ls", "got ls", 2)
	desk.isLostToOther(t)
}

func (d *commandDesk) isLostToOther(t *testing.T) {
	t.Helper()
	if _, err := d.Find(t.Context(), otherOwner, d.id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() of another client error = %v, want ErrUnknownSession", err)
	}
}

// A shell repeats the line in its editor when the window gets another size, and a
// program its whole screen.
func TestWhatTheTerminalDrawsAgainAfterTheShareStaysHidden(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.press(t, "export TOKEN=before")
	desk.share(t, commandOwner)
	desk.shows(t, "\r$ export TOKEN=before")
	desk.press(t, "\x03")
	eventually(t, "a clean prompt", func() bool { return desk.HandBack(desk.id) == nil })
	if read := desk.readable(t); strings.Contains(read, "before") {
		t.Errorf("the agent reads %q, want nothing of the line that was there", read)
	}
	desk.runs(t, "ls", "got ls", 2)
}

func TestATabThatCannotBeSharedSaysWhy(t *testing.T) {
	refusalOf := func(err error) session.ShareRefusal {
		var refused *session.ShareError
		if !errors.As(err, &refused) || !errors.Is(err, session.ErrNotShared) {
			t.Errorf("Share() error = %v, want a *ShareError", err)
			return ""
		}
		return refused.Refusal
	}
	for want, prepare := range map[session.ShareRefusal]func(*testing.T, *commandDesk) (session.OwnerID, session.ID){
		session.ShareHostNotEnabled: func(_ *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.switches.AgentOff.Store(true)
			return commandOwner, d.id
		},
		session.ShareAgentGone: func(_ *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.Release(commandOwner)
			return commandOwner, d.id
		},
		session.ShareAlreadyShared: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.share(t, otherOwner)
			return commandOwner, d.id
		},
		session.ShareTabPrivate: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.setPrivate(t, d.id, true)
			return commandOwner, d.id
		},
		session.ShareSessionOver: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			if err := d.registry.Sessions().Close(d.id); err != nil {
				t.Fatal(err)
			}
			return commandOwner, d.id
		},
		session.ShareOfAgent: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.setPrivate(t, d.id, true)
			return commandOwner, d.open(t).id
		},
		session.ShareNoIntegration: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.switches.IntegrationOff.Store(true)
			id, err := d.hosts.Open(t.Context(), savedHostID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
			if err != nil {
				t.Fatal(err)
			}
			return commandOwner, id
		},
		session.ShareNoSavedHost: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			request := openRequest(session.TypedPassword{Password: "x"})
			request.ShellIntegration = true
			id, err := d.registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, request)
			if err != nil {
				t.Fatal(err)
			}
			return commandOwner, id
		},
		session.ShareTooMany: func(t *testing.T, d *commandDesk) (session.OwnerID, session.ID) {
			d.crowd(t, session.MaxAgentSessions)
			return commandOwner, d.id
		},
	} {
		t.Run(string(want), func(t *testing.T) {
			desk := tabDesk(t, echoing)
			owner, id := prepare(t, desk)
			before := desk.Controls()
			if got := refusalOf(desk.Share(t.Context(), owner, id)); got != want {
				t.Errorf("refusal = %q, want %q", got, want)
			}
			if !slices.Equal(desk.Controls(), before) {
				t.Errorf("Controls() = %+v after a refusal, want %+v", desk.Controls(), before)
			}
		})
	}
}

func TestATabIsNotSharedBeforeItsFirstPrompt(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing)
	desk.server.LoginShell = "/bin/fish"
	id, err := desk.hosts.Open(t.Context(), savedHostID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	seen := []string{}
	eventually(t, "the end of the opening", func() bool {
		seen = append(seen, desk.CheckShare(t.Context(), id).Error())
		return strings.HasSuffix(seen[len(seen)-1], string(session.ShareNoIntegration))
	})
	for _, refusal := range seen[:len(seen)-1] {
		if !strings.HasSuffix(refusal, string(session.ShareNotReady)) {
			t.Errorf("CheckShare() error = %q, want %q until then", refusal, session.ShareNotReady)
		}
	}
}

func TestStoppingToShareEndsTheCallAndNotTheCommand(t *testing.T) {
	finish := make(chan struct{})
	desk := tabDesk(t, func(command string, print func(string)) int {
		print("so far\r\n")
		if command == "make" {
			<-finish
			print("made\r\n")
		}
		return 0
	})
	desk.share(t, commandOwner)
	desk.handBack(t)
	failures := make(chan error, 1)
	go func() {
		_, err := desk.RunCommand(t.Context(), commandOwner, desk.id, "make")
		failures <- err
	}()
	eventually(t, "the command", func() bool { return strings.Contains(desk.observer.Output(), "so far") })
	stopped := time.Now()
	if err := desk.StopSharing(desk.id); err != nil {
		t.Fatalf("StopSharing() error = %v", err)
	}
	err := <-failures
	if !errors.Is(err, session.ErrCommandOutcomeUnknown) || !errors.Is(err, session.ErrUnknownSession) || time.Since(stopped) > time.Second {
		t.Errorf("RunCommand() error = %v after %s, want the session lost at once", err, time.Since(stopped))
	}
	desk.isLost(t)
	close(finish)
	eventually(t, "the end of the command", func() bool { return strings.Contains(desk.observer.Output(), "made") })
	desk.isTheUsers(t)

	// The same client again: nothing of the time in between, nor of its old command.
	desk.share(t, commandOwner)
	desk.handBack(t)
	if read := desk.readable(t); strings.Contains(read, "made") || strings.Contains(read, "so far") || strings.Contains(read, "mine") {
		t.Errorf("the agent reads %q, want nothing from before the second share", read)
	}
	desk.runs(t, "ls", "so far", 0)
}

func TestClosingASharedTabOnlyGivesItBack(t *testing.T) {
	desk := tabDesk(t, echoing)
	closed := []session.ID{}
	desk.OnClosed(func(gone session.ClosedByAgent) { closed = append(closed, gone.SessionID) })
	desk.share(t, commandOwner)
	if err := desk.Close(t.Context(), commandOwner, desk.id); err != nil || len(closed) != 0 {
		t.Errorf("Close() error = %v with tabs %q closed, want none", err, closed)
	}
	desk.isLost(t)
	desk.isTheUsers(t)
}

func TestAnAgentThatLeavesTakesNoTabAlong(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.share(t, commandOwner)
	desk.handBack(t)
	desk.Release(commandOwner)
	desk.isLost(t)
	desk.isTheUsers(t)
	if owned := desk.OwnedCounts(); len(owned) != 0 {
		t.Errorf("OwnedCounts() = %v, want nobody with a session", owned)
	}
	desk.share(t, otherOwner)
	if owned := desk.OwnedCounts(); len(owned) != 1 || owned[otherOwner] != 1 {
		t.Errorf("OwnedCounts() = %v, want one for the client that stayed", owned)
	}
}

func TestDisablingAHostEndsTheSharingForGood(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.share(t, commandOwner)
	desk.StopSharingHost("another")
	desk.expectController(t, session.ControllerUser)
	desk.switches.AgentOff.Store(true)
	desk.StopSharingHost(savedHostID)
	desk.switches.AgentOff.Store(false)
	desk.isLost(t)
	desk.isTheUsers(t)
}

func TestAClientHearsAtOnceThatItLostASession(t *testing.T) {
	isLost := func(lost <-chan struct{}) bool {
		select {
		case <-lost:
			return true
		default:
			return false
		}
	}
	for name, lose := range map[string]func(*commandDesk) error{
		"sharing stopped": func(d *commandDesk) error { return d.StopSharing(d.id) },
		"it gave the tab": func(d *commandDesk) error { return d.Close(t.Context(), commandOwner, d.id) },
		"it left":         func(d *commandDesk) error { d.Release(commandOwner); return nil },
		"the host is off": func(d *commandDesk) error { d.StopSharingHost(savedHostID); return nil },
		"the tab is gone": func(d *commandDesk) error { _ = d.registry.Sessions().Close(d.id); _ = d.open(t); return nil },
		"shared once more": func(d *commandDesk) error {
			return errors.Join(d.StopSharing(d.id), d.Share(t.Context(), commandOwner, d.id))
		},
	} {
		t.Run(name, func(t *testing.T) {
			desk := tabDesk(t, echoing)
			desk.share(t, commandOwner)
			lost := desk.SessionLoss(commandOwner, desk.id)
			if isLost(lost) || !isLost(desk.SessionLoss(otherOwner, desk.id)) || !isLost(desk.SessionLoss(commandOwner, "none")) {
				t.Error("SessionLoss() does not tell the session of a client from any other")
			}
			if err := lose(desk); err != nil || !isLost(lost) {
				t.Errorf("error = %v, lost = %t; want it lost", err, isLost(lost))
			}
		})
	}
}

// A key of the user that a server does not take holds up its own tab alone.
func TestATabWhoseServerHangsKeepsNoOtherOneShared(t *testing.T) {
	for name, stop := range map[string]func(*commandDesk, session.ID){
		"the agent leaves":      func(d *commandDesk, _ session.ID) { d.Release(commandOwner); d.Release(otherOwner) },
		"the host is disabled":  func(d *commandDesk, _ session.ID) { d.StopSharingHost(savedHostID) },
		"the user stops in one": func(d *commandDesk, other session.ID) { _ = d.StopSharing(other); _ = d.StopSharing(d.id) },
	} {
		t.Run(name, func(t *testing.T) {
			desk := tabDesk(t, echoing)
			hung := desk.id
			desk.share(t, commandOwner)
			desk.handBack(t)
			desk.id = desk.openTab(t)
			desk.share(t, otherOwner)
			desk.handBack(t)
			desk.server.Shell(0).Hang()
			defer desk.server.Shell(0).Resume()
			go func() { _, _ = desk.RunCommand(t.Context(), commandOwner, hung, "ls") }()
			eventually(t, "a command on its way", func() bool { return desk.isHeldUp(t, hung) })
			stopped := make(chan struct{})
			go func() { defer close(stopped); stop(desk, hung) }()
			select {
			case <-stopped:
			case <-time.After(5 * time.Second):
				t.Error("still waits for the server that hangs")
			}
			for _, state := range desk.Controls() {
				if state.Controller != session.ControllerUser || !state.AgentGone {
					t.Errorf("control = %+v, want the user alone with their tab", state)
				}
			}
			if listed := desk.registry.List(); listed[0].Shared || listed[1].Shared {
				t.Errorf("registered %+v, want nothing shared", listed)
			}
		})
	}
}

// isHeldUp tells whether the session is busy with a command of the agent.
func (d *commandDesk) isHeldUp(t *testing.T, id session.ID) bool {
	t.Helper()
	_, err := d.CheckCommand(t.Context(), commandOwner, id, "ls")
	return errors.Is(err, session.ErrCommandRunning)
}

func TestSharedTabsCountAsSessionsOfAgents(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.share(t, commandOwner)
	desk.crowd(t, session.MaxAgentSessions-1)
	if _, err := desk.Open(t.Context(), otherOwner, savedHostID); !errors.Is(err, session.ErrTooManyAgentSessions) {
		t.Errorf("Open() error = %v, want ErrTooManyAgentSessions", err)
	}
	if err := desk.StopSharing(desk.id); err != nil {
		t.Fatal(err)
	}
	desk.open(t)
}

func TestASharedTabEndsWithItsSession(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.share(t, commandOwner)
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	desk.isLost(t)
	if len(desk.Controls()) != 0 || len(desk.OwnedCounts()) != 0 {
		t.Errorf("%+v controlled and %v owned, want no session left", desk.Controls(), desk.OwnedCounts())
	}
	// A reconnection is another session.
	desk.id = desk.openTab(t)
	desk.isLost(t)
}

func TestOnlyATabTheAgentControlsGetsTheCtrlCOfThePanicControl(t *testing.T) {
	desk := tabDesk(t, echoing)
	interrupts := func() int { return strings.Count(desk.server.Shell(0).Typed(), "\x03") }
	expect := func(want int) {
		t.Helper()
		before := interrupts()
		if sent, err := desk.registry.InterruptAgentSessions(); err != nil || sent != want || interrupts()-before != want {
			t.Errorf("InterruptAgentSessions() = %d, %v with %d typed; want %d", sent, err, interrupts()-before, want)
		}
	}
	expect(0)
	desk.share(t, commandOwner)
	expect(0)
	desk.handBack(t)
	expect(1)
	desk.expectController(t, session.ControllerUser)
	expect(0)
}

// Whatever comes first, a session without an owner has no agent, and one with an
// owner is found.
func TestSharingAndStoppingAtTheSameTime(t *testing.T) {
	desk := tabDesk(t, echoing)
	for range 300 {
		desk.Connect(commandOwner)
		all := sync.WaitGroup{}
		for _, act := range []func(){
			func() { _ = desk.Share(t.Context(), commandOwner, desk.id) },
			func() { _ = desk.Share(t.Context(), otherOwner, desk.id) },
			func() { _ = desk.StopSharing(desk.id) },
			func() { desk.Release(commandOwner) },
			func() { _ = desk.Close(t.Context(), otherOwner, desk.id) },
		} {
			all.Go(act)
		}
		all.Wait()
		_, one := desk.Find(t.Context(), commandOwner, desk.id)
		_, two := desk.Find(t.Context(), otherOwner, desk.id)
		if isShared := desk.registry.List()[0].Shared; one == nil || isShared != (two == nil) {
			t.Fatalf("shared = %t, found by the client that left: %v, by the other: %v", isShared, one, two)
		}
	}
}
