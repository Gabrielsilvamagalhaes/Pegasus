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
)

// FakeSharedSessions records what the user does with their tabs, and fails with Err.
type FakeSharedSessions struct {
	Connected []session.AgentClient
	Choice    session.TabChoice
	Err       error
	Calls     []string
}

func (f *FakeSharedSessions) Clients() []session.AgentClient { return f.Connected }

func (f *FakeSharedSessions) CheckShare(context.Context, session.ID) error { return f.Err }

func (f *FakeSharedSessions) Share(_ context.Context, owner session.OwnerID, id session.ID) error {
	f.Calls = append(f.Calls, fmt.Sprintf("share %s with %s", id, owner))
	return f.Err
}

func (f *FakeSharedSessions) StopSharing(id session.ID) error {
	f.Calls = append(f.Calls, fmt.Sprintf("stop %s", id))
	return f.Err
}

func (f *FakeSharedSessions) OfferedTabs(session.ID) session.TabChoice { return f.Choice }

func (f *FakeSharedSessions) ChooseTab(anchor, chosen session.ID) error {
	f.Calls = append(f.Calls, fmt.Sprintf("choose %s for %s", chosen, anchor))
	return f.Err
}

func TestShareServiceCarriesOutWhatTheUserDoes(t *testing.T) {
	sessions := &FakeSharedSessions{
		Connected: []session.AgentClient{{ID: "one", ConnectedAt: time.UnixMilli(1000), Sessions: 2}},
		Choice:    session.TabChoice{Tabs: []session.ID{"a", "b"}, Chosen: "a"},
	}
	service := NewShareService(sessions)
	agents, err := service.ListShareAgents(t.Context(), "a")
	if want := []ShareAgent{{ID: "one", ConnectedAt: 1000, Sessions: 2}}; err != nil || !slices.Equal(agents, want) {
		t.Errorf("ListShareAgents() = %+v, %v; want %+v", agents, err, want)
	}
	if got := service.OfferedTabs("a"); got.Chosen != "a" || len(got.Tabs) != 2 {
		t.Errorf("OfferedTabs() = %+v, want %+v", got, sessions.Choice)
	}
	failed := errors.Join(service.ShareTab(t.Context(), "a", "one"), service.ChooseOfferedTab("a", "b"), service.StopSharingTab("a"))
	if want := []string{"share a with one", "choose b for a", "stop a"}; failed != nil || !slices.Equal(sessions.Calls, want) {
		t.Errorf("calls = %q, %v; want %q", sessions.Calls, failed, want)
	}
}

func TestShareServiceExplainsEveryFailure(t *testing.T) {
	refused := &session.ShareError{Refusal: session.ShareNoSavedHost}
	for err, want := range map[error]ErrorCode{refused: "share.no_saved_host", errors.New("disk full"): codeShareFailure} {
		service := NewShareService(&FakeSharedSessions{Err: fmt.Errorf("wrapped: %w", err)})
		_, listed := service.ListShareAgents(t.Context(), "a")
		for _, failure := range []error{listed, service.ShareTab(t.Context(), "a", "one"), service.StopSharingTab("a")} {
			assertCode(t, failure, want)
		}
	}
	service := NewShareService(&FakeSharedSessions{Err: session.ErrNoTabChosen})
	assertCode(t, service.ChooseOfferedTab("a", "b"), codeShareNotOffered)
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
