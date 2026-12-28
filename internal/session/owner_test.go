package session_test

import (
	"errors"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

func TestOneClientLeavesRoomForTheOthers(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	first := f.open(t, "one")
	for range session.MaxAgentSessionsPerClient - 1 {
		f.open(t, "one")
	}
	if _, err := f.Open(t.Context(), "one", savedHostID); !errors.Is(err, session.ErrTooManyClientSessions) {
		t.Errorf("Open() past the share error = %v, want ErrTooManyClientSessions", err)
	}
	for range session.MaxAgentSessions - session.MaxAgentSessionsPerClient {
		f.open(t, "two")
	}
	if _, err := f.Open(t.Context(), "two", savedHostID); !errors.Is(err, session.ErrTooManyAgentSessions) {
		t.Errorf("Open() past the total error = %v, want ErrTooManyAgentSessions", err)
	}
	if err := f.Close(t.Context(), "one", first); err != nil {
		t.Fatal(err)
	}
	f.open(t, "one")
}

func TestOwnedCountsForgetsWhatEndedAndWhoLeft(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	ended := f.open(t, "one")
	f.open(t, "one")
	f.open(t, "two")
	if want, got := (map[session.OwnerID]int{"one": 2, "two": 1}), f.OwnedCounts(); !maps.Equal(got, want) {
		t.Errorf("OwnedCounts() = %v, want %v", got, want)
	}
	if err := f.registry.Sessions().Close(ended); err != nil {
		t.Fatal(err)
	}
	f.Release("two")
	if want, got := (map[session.OwnerID]int{"one": 1}), f.OwnedCounts(); !maps.Equal(got, want) {
		t.Errorf("OwnedCounts() = %v, want %v", got, want)
	}
}

func TestOnOwnedComesOnceTheSessionIsCounted(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	counts := []int{}
	f.OnOwned(func() { counts = append(counts, f.OwnedCounts()["one"]) })
	f.open(t, "one")
	f.open(t, "one")
	if len(counts) != 2 || counts[0] != 1 || counts[1] != 2 {
		t.Errorf("counts when told = %v, want 1 and 2", counts)
	}
}

// A session without an owner is nobody's, whoever asks and however they are called.
func TestASessionOfAClientThatLeftIsInheritedByNobody(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing).open(t)
	desk.atPrompt(t)
	desk.Release(commandOwner)
	for _, owner := range []session.OwnerID{"two", "", commandOwner} {
		_, found := desk.Find(t.Context(), owner, desk.id)
		_, ran := desk.RunCommand(t.Context(), owner, desk.id, "ls")
		_, read := desk.ReadScreen(t.Context(), owner, desk.id, 0)
		_, output := desk.CommandOutput(t.Context(), owner, desk.id, 0)
		_, turn := desk.ReadScreenOfUser(t.Context(), owner, desk.id)
		for _, err := range []error{found, ran, read, output, turn, desk.Close(t.Context(), owner, desk.id)} {
			if !errors.Is(err, session.ErrUnknownSession) {
				t.Errorf("client %q error = %v, want ErrUnknownSession", owner, err)
			}
		}
	}
	if err := desk.HandBack(desk.id); !errors.Is(err, session.ErrNoAgentInSession) {
		t.Errorf("HandBack() error = %v, want ErrNoAgentInSession", err)
	}
	if err := desk.registry.Sessions().Write(desk.id, []byte("whoami\r")); err != nil {
		t.Errorf("the user cannot type: %v", err)
	}
	eventually(t, "the line of the user", func() bool { return strings.Contains(desk.server.Shell(0).Typed(), "whoami\r") })
}

// Run with -race: clients come, open, look and leave at the same time.
func TestClientsWorkAndLeaveAtTheSameTime(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing)
	working := sync.WaitGroup{}
	for _, owner := range []session.OwnerID{"one", "two", "three", "four"} {
		desk.Connect(owner)
		working.Go(func() {
			defer desk.Release(owner)
			for range 3 { // the observer has room for the ends of 16 sessions
				id, err := desk.Open(t.Context(), owner, savedHostID)
				if err != nil {
					continue // a limit: the others are at it
				}
				listed, err := desk.List(t.Context(), owner)
				if err != nil || len(listed) != 1 || listed[0].ID != id {
					t.Errorf("List() of %q = %+v, %v; want only %q", owner, listed, err, id)
				}
				if err := desk.Close(t.Context(), owner, id); err != nil {
					t.Errorf("Close() error = %v", err)
				}
			}
		})
	}
	working.Wait()
	if len(desk.registry.List()) != 0 || len(desk.OwnedCounts()) != 0 {
		t.Errorf("%d sessions and %v left, want none", len(desk.registry.List()), desk.OwnedCounts())
	}
	desk.open(t) // nothing stayed reserved
}

// f95: the client leaves right when its session gets a tab, which is before the client
// owns it. A dead owner would keep it from everybody.
func TestASessionStillOpeningWhenItsClientLeavesIsTheUsers(t *testing.T) {
	desk := newCommandDesk(t, shortLimits(), echoing)
	told := 0
	desk.OnOwned(func() { told++ })
	desk.registry.OnOpened(func(session.Entry) { desk.Release(commandOwner) })
	desk.open(t)
	desk.isLost(t)
	if owned := desk.OwnedCounts(); len(owned) != 0 || told != 0 {
		t.Errorf("OwnedCounts() = %v, told %d times; want nobody to own it", owned, told)
	}
	want := session.ControlState{SessionID: desk.id, Controller: session.ControllerUser, AgentGone: true}
	if controls := desk.Controls(); len(controls) != 1 || controls[0].Controller != want.Controller || !controls[0].AgentGone {
		t.Errorf("Controls() = %+v, want %+v", controls, want)
	}
	if err := desk.HandBack(desk.id); !errors.Is(err, session.ErrNoAgentInSession) {
		t.Errorf("HandBack() error = %v, want ErrNoAgentInSession", err)
	}
	desk.press(t, "mine")
	eventually(t, "the keys of the user", func() bool { return strings.HasSuffix(desk.server.Shell(0).Typed(), "mine") })
}

func TestASharedTabCountsInTheShareOfItsClient(t *testing.T) {
	desk := tabDesk(t, echoing)
	shared := desk.id
	desk.share(t, commandOwner)
	for range session.MaxAgentSessionsPerClient - 1 {
		desk.open(t)
	}
	if _, err := desk.Open(t.Context(), commandOwner, savedHostID); !errors.Is(err, session.ErrTooManyClientSessions) {
		t.Errorf("Open() past the share error = %v, want ErrTooManyClientSessions", err)
	}
	desk.id = desk.openTab(t)
	refused := (*session.ShareError)(nil)
	if err := desk.Share(t.Context(), commandOwner, desk.id); !errors.As(err, &refused) || refused.Refusal != session.ShareAgentFull {
		t.Errorf("Share() past the share error = %v, want %q", err, session.ShareAgentFull)
	}
	if _, err := desk.OfferTabs(t.Context(), commandOwner, savedHostID); !errors.Is(err, session.ErrTooManyClientSessions) {
		t.Errorf("OfferTabs() past the share error = %v, want ErrTooManyClientSessions", err)
	}
	desk.share(t, otherOwner)
	if err := errors.Join(desk.StopSharing(desk.id), desk.StopSharing(shared)); err != nil {
		t.Fatal(err)
	}
	desk.share(t, commandOwner)
}

func TestOnOwnedFollowsTheTabsThatTheUserShares(t *testing.T) {
	desk := tabDesk(t, echoing)
	counts := []int{}
	desk.OnOwned(func() { counts = append(counts, desk.OwnedCounts()[commandOwner]) })
	desk.openTab(t) // a tab that is not shared is nobody's business
	desk.share(t, commandOwner)
	if err := desk.StopSharing(desk.id); err != nil {
		t.Fatal(err)
	}
	desk.share(t, commandOwner)
	if err := desk.Close(t.Context(), commandOwner, desk.id); err != nil {
		t.Fatal(err)
	}
	if want := []int{1, 0, 1, 0}; !slices.Equal(counts, want) {
		t.Errorf("counts when told = %v, want %v", counts, want)
	}
}
