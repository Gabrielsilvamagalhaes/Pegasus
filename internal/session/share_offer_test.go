package session_test

import (
	"errors"
	"slices"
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

func TestTheOnlyTabOnTheHostNeedsNoChoice(t *testing.T) {
	desk := tabDesk(t, echoing)
	offer := desk.offer(t, commandOwner)
	if got := desk.OfferedTabs(offer.Anchor()); got.Chosen != desk.id || !slices.Equal(got.Tabs, []session.ID{desk.id}) {
		t.Errorf("OfferedTabs() = %+v, want the only tab chosen", got)
	}
	desk.isLost(t)
	shared, err := offer.Accept(t.Context())
	offer.Close(session.OfferAnswered)
	if err != nil || shared != desk.id || offer.HostName != "web-1" {
		t.Errorf("Accept() = %q, %v for %q; want the tab", shared, err, offer.HostName)
	}
	desk.expectController(t, session.ControllerUser)
	desk.offerFails(t, session.ErrNoTabToShare)
}

func TestTheUserChoosesAmongTheirTabsOnThatHost(t *testing.T) {
	desk := tabDesk(t, echoing)
	first, second, gone := desk.id, desk.openTab(t), desk.openTab(t)
	desk.open(t) // the agent has one of its own
	offer := desk.offer(t, commandOwner)
	if got := desk.OfferedTabs(offer.Anchor()); got.Chosen != "" || !slices.Equal(got.Tabs, []session.ID{first, second, gone}) {
		t.Errorf("OfferedTabs() = %+v, want the tabs of the user and none chosen", got)
	}
	if _, err := offer.Accept(t.Context()); !errors.Is(err, session.ErrNoTabChosen) {
		t.Errorf("Accept() error = %v, want ErrNoTabChosen", err)
	}
	for _, id := range []session.ID{desk.id, "made up", ""} {
		if err := desk.ChooseTab(offer.Anchor(), id); !errors.Is(err, session.ErrNoTabChosen) {
			t.Errorf("ChooseTab(%q) error = %v, want ErrNoTabChosen", id, err)
		}
	}
	if err := desk.ChooseTab(offer.Anchor(), first); err != nil {
		t.Fatal(err)
	}
	if err := desk.registry.Sessions().Close(gone); err != nil {
		t.Fatal(err)
	}
	if got := desk.OfferedTabs(offer.Anchor()); got.Chosen != first || !slices.Equal(got.Tabs, []session.ID{first, second}) {
		t.Errorf("OfferedTabs() = %+v, want the first chosen among those left", got)
	}
	if shared, err := offer.Accept(t.Context()); shared != first || err != nil {
		t.Errorf("Accept() = %q, %v; want the first", shared, err)
	}
	offer.Close(session.OfferAnswered)
	if got := desk.OfferedTabs(offer.Anchor()); len(got.Tabs) != 0 || desk.ChooseTab(offer.Anchor(), second) == nil {
		t.Errorf("OfferedTabs() = %+v after the answer, want nothing to choose", got)
	}
}

func TestATabThatWentAwayMeanwhileIsNotShared(t *testing.T) {
	desk := tabDesk(t, echoing)
	offer := desk.offer(t, commandOwner)
	if err := desk.registry.Sessions().Close(desk.id); err != nil {
		t.Fatal(err)
	}
	if _, err := offer.Accept(t.Context()); !errors.Is(err, session.ErrNotShared) {
		t.Errorf("Accept() error = %v, want ErrNotShared", err)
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
