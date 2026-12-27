package forward_test

import (
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

type fakeRegistry struct {
	entries []session.Entry
	ended   map[session.ID]bool
	asked   []session.ID
}

func (f *fakeRegistry) List() []session.Entry { return f.entries }

func (f *fakeRegistry) Tunnel(id session.ID) (session.Tunnel, error) {
	f.asked = append(f.asked, id)
	if f.ended[id] {
		return session.Tunnel{}, session.ErrUnknownSession
	}
	return session.Tunnel{}, nil
}

func TestTheOldestLiveSessionOfTheHostCarries(t *testing.T) {
	registry := &fakeRegistry{
		entries: []session.Entry{
			{SessionID: "other", HostID: "h2"}, {SessionID: "gone", HostID: "h1"},
			{SessionID: "old", HostID: "h1"}, {SessionID: "new", HostID: "h1"},
		},
		ended: map[session.ID]bool{"gone": true},
	}
	if _, err := forward.OverSessions(registry).TunnelTo("h1"); err != nil {
		t.Fatalf("TunnelTo() error = %v", err)
	}
	if got := registry.asked; len(got) != 2 || got[1] != "old" {
		t.Errorf("asked %v, want gone then old", got)
	}
	for _, missing := range []host.ID{"h3", ""} {
		if _, err := forward.OverSessions(registry).TunnelTo(missing); !errors.Is(err, forward.ErrNoSession) {
			t.Errorf("TunnelTo(%q) error = %v, want ErrNoSession", missing, err)
		}
	}
}
