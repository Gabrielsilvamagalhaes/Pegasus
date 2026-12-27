package session

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Reasons AgentSessions.OfferTabs fails that callers branch on with errors.Is,
// besides ErrHostNotEnabled and ErrTooManyAgentSessions.
var (
	// ErrNoTabToShare means that the user has no tab on the host that they could
	// share and do not share yet.
	ErrNoTabToShare = errors.New("no tab on the host can be shared")
	// ErrTabsAlreadyOffered means that the user is being asked about a tab on the
	// host already, whichever client asked.
	ErrTabsAlreadyOffered = errors.New("a request for a tab on the host waits already")
	// ErrTabsRefused means that such a request was refused, or not answered, less
	// than AgentHostCooldown ago.
	ErrTabsRefused = errors.New("a request for a tab on the host was refused a moment ago")
	// ErrNoTabChosen means that the user has more than one tab on the host and that
	// none was chosen, or that a tab was not among those offered.
	ErrNoTabChosen = errors.New("no offered tab was chosen")
)

// TabOffer is the request of an agent for a tab of the user on one host, for as
// long as the user takes to answer. The agent names the host alone, and never learns
// which tabs there are: the user chooses.
//
//	offer, err := agentSessions.OfferTabs(ctx, owner, hostID)
//	defer offer.Close(session.OfferAnswered)
type TabOffer struct {
	sessions *AgentSessions
	owner    OwnerID
	hostID   host.ID
	// HostName is the name of the host, for the question.
	HostName string
	tabs     []ID
	// chosen is empty until the user chose. The mutex of sessions guards it.
	chosen ID
}

// OfferOutcome is how the request for a tab ended.
//
//	offer.Close(session.OfferRefused)
type OfferOutcome bool

// Refused requests, and those nobody answered, keep all agents from asking for a tab
// on the host again for AgentHostCooldown.
const (
	OfferAnswered OfferOutcome = false
	OfferRefused  OfferOutcome = true
)

// OfferTabs starts the request of a client for a tab on an enabled host. Close it
// once the user answered.
//
//	offer, err := agentSessions.OfferTabs(ctx, owner, hostID)
func (a *AgentSessions) OfferTabs(ctx context.Context, owner OwnerID, id host.ID) (*TabOffer, error) {
	if err := a.requireEnabled(ctx, id); err != nil {
		return nil, err
	}
	offer := &TabOffer{sessions: a, owner: owner, hostID: id}
	for _, entry := range a.registry.List() {
		if entry.HostID == id && entry.Opener == OpenerUser && a.CheckShare(ctx, entry.SessionID) == nil {
			offer.tabs, offer.HostName = append(offer.tabs, entry.SessionID), entry.Label
		}
	}
	if err := a.placeOffer(offer); err != nil {
		return nil, fmt.Errorf("ask for a tab on host %q: %w", id, err)
	}
	return offer, nil
}

func (a *AgentSessions) placeOffer(offer *TabOffer) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	for _, other := range a.sharing.offers {
		if other.hostID == offer.hostID {
			return ErrTabsAlreadyOffered
		}
	}
	switch {
	case a.clock.Now().Before(a.sharing.quietUntil[offer.hostID]):
		return ErrTabsRefused
	case len(offer.tabs) == 0:
		return ErrNoTabToShare
	case a.sessionsOfAgents() >= MaxAgentSessions:
		return ErrTooManyAgentSessions
	}
	if len(offer.tabs) == 1 {
		offer.chosen = offer.tabs[0]
	}
	a.sharing.offers[offer.Anchor()] = offer
	return nil
}

// Anchor is the tab the question is shown in, the one opened last. It stands for
// the offer in OfferedTabs and ChooseTab.
//
//	request := approval.Request{Kind: approval.AttachKind, SessionID: offer.Anchor()}
func (o *TabOffer) Anchor() ID { return o.tabs[len(o.tabs)-1] }

// Accept shares the tab the user chose, as AgentSessions.Share does. Call it only
// once the user approved the request.
//
//	id, err := offer.Accept(ctx)
func (o *TabOffer) Accept(ctx context.Context) (ID, error) {
	o.sessions.mutex.Lock()
	chosen := o.chosen
	o.sessions.mutex.Unlock()
	if chosen == "" {
		return "", ErrNoTabChosen
	}
	return chosen, o.sessions.Share(ctx, o.owner, chosen)
}

// Close ends the offer.
//
//	offer.Close(session.OfferRefused)
func (o *TabOffer) Close(outcome OfferOutcome) {
	a := o.sessions
	a.mutex.Lock()
	defer a.mutex.Unlock()
	delete(a.sharing.offers, o.Anchor())
	if outcome == OfferRefused {
		a.sharing.quietUntil[o.hostID] = a.clock.Now().Add(AgentHostCooldown)
	}
}

// TabChoice is what the user can choose from, and what is chosen.
//
//	session.TabChoice{Tabs: []session.ID{first, second}}
type TabChoice struct {
	Tabs []ID `json:"tabs"`
	// Chosen is empty until the user chose one, unless there is only one.
	Chosen ID `json:"chosen"`
}

// OfferedTabs returns the choice of the request that is shown in a tab. Those that
// ended since are left out. It is for the interface: no tool may reach it.
//
//	choice := agentSessions.OfferedTabs(asked.SessionID)
func (a *AgentSessions) OfferedTabs(anchor ID) TabChoice {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	choice := TabChoice{Tabs: []ID{}}
	offer, isWaiting := a.sharing.offers[anchor]
	if !isWaiting {
		return choice
	}
	for _, id := range offer.tabs {
		if _, isRunning := a.registry.runningEntry(id); isRunning {
			choice.Tabs = append(choice.Tabs, id)
		}
	}
	choice.Chosen = offer.chosen
	return choice
}

// ChooseTab has the request that is shown in a tab be about another one of those
// offered. It shares nothing: the user still has to approve. It is for a gesture of
// the user alone, and fails with ErrNoTabChosen.
//
//	err := agentSessions.ChooseTab(asked.SessionID, chosen)
func (a *AgentSessions) ChooseTab(anchor, chosen ID) error {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	offer, isWaiting := a.sharing.offers[anchor]
	if !isWaiting || !slices.Contains(offer.tabs, chosen) {
		return fmt.Errorf("choose session %q: %w", chosen, ErrNoTabChosen)
	}
	offer.chosen = chosen
	return nil
}
