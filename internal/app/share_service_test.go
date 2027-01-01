package app

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeTabAccess records what the user does with the switch, and fails with Err.
type FakeTabAccess struct {
	Err   error
	Calls []string
}

func (f *FakeTabAccess) TabAccess(_ context.Context, id session.ID) session.TabAccess {
	f.Calls = append(f.Calls, fmt.Sprintf("read %s", id))
	return session.TabPrivate
}

func (f *FakeTabAccess) SetTabPrivate(id session.ID, isPrivate bool) error {
	f.Calls = append(f.Calls, fmt.Sprintf("private %s %t", id, isPrivate))
	return f.Err
}

func (f *FakeTabAccess) NoteShownTab(id session.ID) {
	f.Calls = append(f.Calls, fmt.Sprintf("shown %s", id))
}

func TestShareServiceCarriesOutWhatTheUserDoes(t *testing.T) {
	sessions := &FakeTabAccess{}
	service := NewShareService(sessions)
	if got := service.TabAccess(t.Context(), "a"); got != session.TabPrivate {
		t.Errorf("TabAccess() = %q, want %q", got, session.TabPrivate)
	}
	err := service.SetTabPrivate("a", true)
	service.NoteShownTab("b")
	if want := []string{"read a", "private a true", "shown b"}; err != nil || !slices.Equal(sessions.Calls, want) {
		t.Errorf("calls = %q, %v; want %q", sessions.Calls, err, want)
	}
}

func TestShareServiceExplainsEveryFailure(t *testing.T) {
	refused := &session.ShareError{Refusal: session.ShareSessionOver}
	for err, want := range map[error]ErrorCode{refused: "share.session_over", errors.New("disk full"): codeShareFailure} {
		service := NewShareService(&FakeTabAccess{Err: fmt.Errorf("wrapped: %w", err)})
		assertCode(t, service.SetTabPrivate("a", true), want)
	}
}

// FakeHostSharing records the hosts whose sharing ended.
type FakeHostSharing struct{ Stopped []host.ID }

func (f *FakeHostSharing) StopSharingHost(id host.ID) { f.Stopped = append(f.Stopped, id) }

func TestTheSharingOnAHostEndsWithTheAccessOfTheAgentAndTheHost(t *testing.T) {
	sharing, access := &FakeHostSharing{}, &FakeAgentAccess{Allowed: map[host.ID]bool{}}
	service := NewAgentBridgeService(nil, sharingAccess{access, sharing}, "")
	for id, allowed := range map[host.ID]bool{"on": true, "off": false} {
		if err := service.SetAgentAllowed(t.Context(), id, allowed); err != nil || access.Allowed[id] != allowed {
			t.Errorf("SetAgentAllowed(%q, %t) error = %v", id, allowed, err)
		}
	}
	access.Err = errors.New("disk full")
	if err := service.SetAgentAllowed(t.Context(), "kept", false); err == nil {
		t.Error("SetAgentAllowed() error = nil, want the failure")
	}
	if err := forgetSharing(sharing)(t.Context(), "deleted"); err != nil {
		t.Error(err)
	}
	if want := []host.ID{"off", "deleted"}; !slices.Equal(sharing.Stopped, want) {
		t.Errorf("stopped on %q, want %q", sharing.Stopped, want)
	}
}

// The hook of the deletion as the application composes it.
func TestDeletingAHostTakesItsTabsFromTheAgent(t *testing.T) {
	desk := newSudoDesk(t)
	sessions := desk.deps.agentSessions
	id, err := desk.deps.hostSessions.Open(t.Context(), desk.saved.ID, session.OpenerUser, ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	for limit := time.Now().Add(10 * time.Second); sessions.CheckShare(t.Context(), id) != nil && time.Now().Before(limit); {
		time.Sleep(time.Millisecond)
	}
	if err := sessions.Share(t.Context(), sudoAgent, id); err != nil {
		t.Fatal(err)
	}
	if err := desk.hosts.DeleteHost(t.Context(), desk.saved.ID); err != nil {
		t.Fatal(err)
	}
	if live := desk.deps.registry.List(); sessions.IsSharedWith(sudoAgent, id) || len(live) != 1 || live[0].Shared {
		t.Errorf("registered %+v, want the tab open and not shared", live)
	}
}

func TestAPrivateTabConnectsAgainAsAPrivateOne(t *testing.T) {
	desk := newSudoDesk(t)
	terminal, sessions := composeTerminalService(desk.deps), desk.deps.agentSessions
	size := TerminalSize{Columns: 80, Rows: 24}
	id, err := terminal.OpenSavedHost(t.Context(), desk.saved.ID, size)
	if err != nil {
		t.Fatal(err)
	}
	for _, isPrivate := range []bool{true, true, false} {
		if err := sessions.SetTabPrivate(id, isPrivate); err != nil {
			t.Fatal(err)
		}
		if err := desk.deps.registry.Sessions().Close(id); err != nil {
			t.Fatal(err)
		}
		if id, err = terminal.ReopenSavedHost(t.Context(), desk.saved.ID, size, id); err != nil {
			t.Fatal(err)
		}
		if sessions.IsKeptPrivate(id) != isPrivate {
			t.Errorf("IsKeptPrivate() = %t after the reconnect, want %t", !isPrivate, isPrivate)
		}
	}
}

func TestATabOfTheLastTimeOpensAsTheUserLeftIt(t *testing.T) {
	desk := newSudoDesk(t)
	terminal := composeTerminalService(desk.deps)
	for _, isPrivate := range []bool{true, false} {
		last := session.LastTab{Directory: "/srv", Private: isPrivate}
		id, err := terminal.OpenLastTab(t.Context(), desk.saved.ID, TerminalSize{Columns: 80, Rows: 24}, last)
		if err != nil {
			t.Fatal(err)
		}
		if got := desk.deps.agentSessions.IsKeptPrivate(id); got != isPrivate {
			t.Errorf("IsKeptPrivate() = %t, want %t", got, isPrivate)
		}
	}
	_, err := terminal.OpenLastTab(t.Context(), "gone", TerminalSize{Columns: 80, Rows: 24}, session.LastTab{})
	if coded := new(CodedError); !errors.As(err, &coded) {
		t.Errorf("OpenLastTab() error = %v for a host that is gone, want a coded one", err)
	}
}
