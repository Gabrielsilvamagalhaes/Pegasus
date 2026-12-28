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

// FakeAgentList lists Connected.
type FakeAgentList struct{ Connected []AgentClient }

func (f FakeAgentList) ListAgentClients() []AgentClient { return f.Connected }

// FakeSharedSessions records what the user does with their tabs, and fails with Err.
type FakeSharedSessions struct {
	Question session.TabQuestion
	Err      error
	Calls    []string
}

func (f *FakeSharedSessions) CheckShare(context.Context, session.ID) error { return f.Err }

func (f *FakeSharedSessions) Share(_ context.Context, owner session.OwnerID, id session.ID) error {
	f.Calls = append(f.Calls, fmt.Sprintf("share %s with %s", id, owner))
	return f.Err
}

func (f *FakeSharedSessions) StopSharing(id session.ID) error {
	f.Calls = append(f.Calls, fmt.Sprintf("stop %s", id))
	return f.Err
}

func (f *FakeSharedSessions) OfferedTabs(session.ID) session.TabQuestion { return f.Question }

func TestShareServiceCarriesOutWhatTheUserDoes(t *testing.T) {
	sessions := &FakeSharedSessions{
		Question: session.TabQuestion{Client: "two", Tabs: []session.OfferedTab{{ID: "a"}, {ID: "b", IsBusy: true}}},
	}
	connected := []AgentClient{{ID: "one", ConnectedAt: 1000, Sessions: 2}, {ID: "two", ConnectedAt: 2000}}
	service := NewShareService(sessions, FakeAgentList{Connected: connected})
	agents, err := service.ListShareAgents(t.Context(), "a")
	if err != nil || !slices.Equal(agents, connected) {
		t.Errorf("ListShareAgents() = %+v, %v; want %+v", agents, err, connected)
	}
	got := service.OfferedTabs("a")
	if got.Agent != connected[1] || !slices.Equal(got.Tabs, []OfferedTab{{ID: "a"}, {ID: "b", IsBusy: true}}) {
		t.Errorf("OfferedTabs() = %+v, want %+v", got, sessions.Question)
	}
	sessions.Question.Client = "left"
	if got := service.OfferedTabs("a").Agent; got != (AgentClient{ID: "left"}) {
		t.Errorf("OfferedTabs() is of %+v, want the ID of the one that left", got)
	}
	failed := errors.Join(service.ShareTab(t.Context(), "a", "one"), service.StopSharingTab("a"))
	if want := []string{"share a with one", "stop a"}; failed != nil || !slices.Equal(sessions.Calls, want) {
		t.Errorf("calls = %q, %v; want %q", sessions.Calls, failed, want)
	}
}

func TestShareServiceExplainsEveryFailure(t *testing.T) {
	refused := &session.ShareError{Refusal: session.ShareNoSavedHost}
	for err, want := range map[error]ErrorCode{refused: "share.no_saved_host", errors.New("disk full"): codeShareFailure} {
		service := NewShareService(&FakeSharedSessions{Err: fmt.Errorf("wrapped: %w", err)}, FakeAgentList{})
		_, listed := service.ListShareAgents(t.Context(), "a")
		for _, failure := range []error{listed, service.ShareTab(t.Context(), "a", "one"), service.StopSharingTab("a")} {
			assertCode(t, failure, want)
		}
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
