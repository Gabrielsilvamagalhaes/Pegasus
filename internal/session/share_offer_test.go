package session_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func (d *commandDesk) offer(t *testing.T, owner session.OwnerID) *session.TabOffer {
	t.Helper()
	offer, err := d.OfferTabs(t.Context(), owner, savedHostID)
	if err != nil {
		t.Fatalf("OfferTabs() error = %v", err)
	}
	return offer
}

func (d *commandDesk) offerFails(t *testing.T, want error) {
	t.Helper()
	if _, err := d.OfferTabs(t.Context(), otherOwner, savedHostID); !errors.Is(err, want) {
		t.Errorf("OfferTabs() error = %v, want %v", err, want)
	}
}

// offered returns the IDs of what the user can choose from, in the request of owner.
func (d *commandDesk) offered(t *testing.T, offer *session.TabOffer, owner session.OwnerID) []session.ID {
	t.Helper()
	question, ids := d.OfferedTabs(offer.Anchor()), []session.ID{}
	if question.Client.ID != owner || question.Client.ConnectedAt.IsZero() {
		t.Errorf("OfferedTabs() is of the client %+v, want %q", question.Client, owner)
	}
	for _, tab := range question.Tabs {
		ids = append(ids, tab.ID)
	}
	return ids
}

func TestAnApprovedTabIsShared(t *testing.T) {
	desk := tabDesk(t, echoing)
	offer := desk.offer(t, commandOwner)
	if got := desk.offered(t, offer, commandOwner); !slices.Equal(got, []session.ID{desk.id}) {
		t.Errorf("OfferedTabs() = %q, want the only tab", got)
	}
	desk.isLost(t)
	err := offer.Accept(t.Context(), desk.id)
	offer.Close(session.OfferAnswered)
	if err != nil || !desk.IsSharedWith(commandOwner, desk.id) || offer.HostName != "web-1" {
		t.Errorf("Accept() error = %v for %q, want the tab shared", err, offer.HostName)
	}
	desk.expectController(t, session.ControllerUser)
	desk.offerFails(t, session.ErrNoTabToShare)
}

func TestTheUserChoosesAmongTheirTabsOnThatHost(t *testing.T) {
	desk := tabDesk(t, echoing)
	first, second, gone := desk.id, desk.openTab(t), desk.openTab(t)
	desk.open(t) // the agent has one of its own
	offer := desk.offer(t, otherOwner)
	if got := desk.offered(t, offer, otherOwner); !slices.Equal(got, []session.ID{first, second, gone}) {
		t.Errorf("OfferedTabs() = %q, want the tabs of the user", got)
	}
	for _, id := range []session.ID{desk.id, "made up", ""} {
		if err := offer.Accept(t.Context(), id); !errors.Is(err, session.ErrNoTabChosen) {
			t.Errorf("Accept(%q) error = %v, want ErrNoTabChosen", id, err)
		}
	}
	if err := desk.registry.Sessions().Close(gone); err != nil {
		t.Fatal(err)
	}
	if err := offer.Accept(t.Context(), gone); !errors.Is(err, session.ErrNotShared) {
		t.Errorf("Accept() error = %v for a tab that ended, want ErrNotShared", err)
	}
	if got := desk.offered(t, offer, otherOwner); !slices.Equal(got, []session.ID{first, second}) {
		t.Errorf("OfferedTabs() = %q, want those left", got)
	}
	if err := offer.Accept(t.Context(), first); err != nil || !desk.IsSharedWith(otherOwner, first) || desk.IsSharedWith(otherOwner, second) {
		t.Errorf("Accept() error = %v, want the first shared alone", err)
	}
	offer.Close(session.OfferAnswered)
	if got := desk.OfferedTabs(offer.Anchor()); len(got.Tabs) != 0 || got.Client.ID != "" {
		t.Errorf("OfferedTabs() = %+v after the answer, want nothing to choose", got)
	}
}

func TestAnOfferTellsInWhichTabACommandRuns(t *testing.T) {
	finish := make(chan struct{})
	desk := tabDesk(t, func(_ string, print func(string)) int { print("making"); <-finish; return 0 })
	defer close(finish)
	busy, free := desk.id, desk.openTab(t)
	desk.share(t, commandOwner)
	desk.handBack(t)
	go func() { _, _ = desk.RunCommand(t.Context(), commandOwner, busy, "make") }()
	eventually(t, "the command", func() bool { return strings.HasSuffix(desk.observer.Output(), "making") })
	if err := desk.StopSharing(busy); err != nil {
		t.Fatal(err)
	}
	desk.id = free
	desk.press(t, "half a line")
	offer := desk.offer(t, commandOwner)
	want := []session.OfferedTab{{ID: busy, IsBusy: true}, {ID: free}}
	if got := desk.OfferedTabs(offer.Anchor()).Tabs; !slices.Equal(got, want) {
		t.Errorf("OfferedTabs() = %+v, want %+v", got, want)
	}
}

func TestAgentsAskForATabOnAHostOnceAtATime(t *testing.T) {
	desk := tabDesk(t, echoing)
	clock := &FakeWallClock{now: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)}
	desk.WithClock(clock)
	offer := desk.offer(t, commandOwner)
	desk.offerFails(t, session.ErrTabsAlreadyOffered)
	desk.openTab(t) // shows the next question in another tab
	desk.offerFails(t, session.ErrTabsAlreadyOffered)
	offer.Close(session.OfferRefused)
	desk.offerFails(t, session.ErrTabsRefused)
	clock.now = clock.now.Add(session.AgentHostCooldown)
	desk.offer(t, otherOwner).Close(session.OfferAnswered)
	desk.offer(t, otherOwner)
}

func TestNoTabIsOfferedOnAHostThatIsOffOrPastTheLimit(t *testing.T) {
	desk := tabDesk(t, echoing)
	desk.switches.AgentOff.Store(true)
	desk.offerFails(t, session.ErrHostNotEnabled)
	desk.switches.AgentOff.Store(false)
	desk.crowd(t, session.MaxAgentSessions)
	desk.offerFails(t, session.ErrTooManyAgentSessions)
}
