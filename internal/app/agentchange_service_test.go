package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

var deployLogin = agentchange.Login{HostID: "h1", Address: "10.0.0.1", Port: 22, User: "deploy"}

// FakeAgentHistory has Changes and answers every undo and redo with Outcome or Err.
type FakeAgentHistory struct {
	Changes []agentchange.Change
	Outcome agentchange.Outcome
	Err     error
	// Batch is the answer of every undo and redo of a folder.
	Batch agentchange.BatchOutcome

	// Turned is what was undone and redone, and Expired hears of every Expire.
	Turned  []string
	Expired chan struct{}
	Deleted bool
}

func (f *FakeAgentHistory) List(context.Context) ([]agentchange.Change, error) {
	return f.Changes, f.Err
}

func (f *FakeAgentHistory) Difference(context.Context, agentchange.ID) (linediff.Comparison, error) {
	return linediff.Comparison{Outcome: linediff.Lines}, f.Err
}

func (f *FakeAgentHistory) Login(context.Context, agentchange.ID) (agentchange.Login, error) {
	return deployLogin, nil
}

func (f *FakeAgentHistory) turn(name string, through session.ID, seen files.Version) (agentchange.Outcome, error) {
	f.Turned = append(f.Turned, name+" through "+string(through)+" seen "+string(seen))
	return f.Outcome, f.Err
}

func (f *FakeAgentHistory) Undo(_ context.Context, _ agentchange.ID, through session.ID, seen files.Version) (agentchange.Outcome, error) {
	return f.turn("undo", through, seen)
}

func (f *FakeAgentHistory) Redo(_ context.Context, _ agentchange.ID, through session.ID, seen files.Version) (agentchange.Outcome, error) {
	return f.turn("redo", through, seen)
}

func (f *FakeAgentHistory) BatchLogin(context.Context, agentchange.BatchID) (agentchange.Login, error) {
	return deployLogin, nil
}

func (f *FakeAgentHistory) UndoBatch(_ context.Context, batch agentchange.BatchID, through session.ID) (agentchange.BatchOutcome, error) {
	f.Turned = append(f.Turned, "undo "+string(batch)+" through "+string(through))
	return f.Batch, f.Err
}

func (f *FakeAgentHistory) RedoBatch(_ context.Context, batch agentchange.BatchID, through session.ID) (agentchange.BatchOutcome, error) {
	f.Turned = append(f.Turned, "redo "+string(batch)+" through "+string(through))
	return f.Batch, f.Err
}

func (f *FakeAgentHistory) DeleteAll(context.Context) error {
	f.Deleted = true
	return f.Err
}

func (f *FakeAgentHistory) Expire(context.Context) error {
	if f.Expired != nil {
		f.Expired <- struct{}{}
	}
	return f.Err
}

// FakeOpenSessions are the live sessions.
type FakeOpenSessions []session.Entry

func (f FakeOpenSessions) List() []session.Entry { return f }

// FakeSavedHosts are the hosts of the user.
type FakeSavedHosts []host.Host

func (f FakeSavedHosts) List(context.Context) ([]host.Host, error) { return f, nil }

func deploySession(user string) session.Entry {
	return session.Entry{SessionID: session.ID("s-" + user), HostID: "h1", Address: "10.0.0.1", Port: 22, User: user}
}

func deployHost(address string) host.Host {
	return host.Host{ID: "h1", Details: host.Details{Name: "web-1", Address: address, Port: 22, User: "deploy"}}
}

func createdChange() agentchange.Change {
	return agentchange.Change{ID: 7, At: time.UnixMilli(1000), HasLines: true, LinesAdded: 2, Attempt: agentchange.Attempt{
		Tool: agentchange.Edited, Approval: agentchange.ByUser, Login: deployLogin, HostName: "web-1", Path: "/srv/new",
		Before: agentchange.NoFile(),
	}}
}

func TestAgentChangesTellHowTheirServerIsReached(t *testing.T) {
	cases := map[string]struct {
		sessions FakeOpenSessions
		hosts    FakeSavedHosts
		want     AgentChangeReach
	}{
		"open":            {FakeOpenSessions{deploySession("root"), deploySession("deploy")}, nil, ReachConnected},
		"open as another": {FakeOpenSessions{deploySession("root")}, FakeSavedHosts{deployHost("10.0.0.1")}, ReachSaved},
		"saved":           {nil, FakeSavedHosts{deployHost("10.0.0.1")}, ReachSaved},
		"moved elsewhere": {nil, FakeSavedHosts{deployHost("10.0.0.2")}, ReachGone},
		"deleted":         {nil, nil, ReachGone},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			history := &FakeAgentHistory{Changes: []agentchange.Change{createdChange()}}
			listed, err := NewAgentChangesService(history, test.sessions, test.hosts).ListAgentChanges(t.Context())
			if err != nil || len(listed) != 1 {
				t.Fatalf("ListAgentChanges() = %+v, %v", listed, err)
			}
			want := AgentChange{
				ID: 7, At: 1000, Tool: agentchange.Edited, Approval: agentchange.ByUser, HostID: "h1", HostName: "web-1",
				User: "deploy", Path: "/srv/new", Created: true, HasLines: true, Added: 2, CanTurn: true, Reach: test.want,
			}
			if listed[0] != want {
				t.Errorf("listed %+v, want %+v", listed[0], want)
			}
		})
	}
}

func TestAnUndoGoesThroughTheSessionOfTheSameLogin(t *testing.T) {
	history := &FakeAgentHistory{}
	service := NewAgentChangesService(history, FakeOpenSessions{deploySession("root"), deploySession("deploy")}, nil)
	if outcome, err := service.UndoAgentChange(t.Context(), 7, ""); err != nil || outcome.Changed != nil {
		t.Errorf("UndoAgentChange() = %+v, %v", outcome, err)
	}
	if _, err := service.RedoAgentChange(t.Context(), 7, "v1"); err != nil {
		t.Errorf("RedoAgentChange() error = %v", err)
	}
	if len(history.Turned) != 2 || history.Turned[0] != "undo through s-deploy seen " || history.Turned[1] != "redo through s-deploy seen v1" {
		t.Errorf("turned %q", history.Turned)
	}
}

func TestAnUndoWithoutASessionChangesNothing(t *testing.T) {
	history := &FakeAgentHistory{}
	service := NewAgentChangesService(history, FakeOpenSessions{deploySession("root")}, nil)
	var failure *CodedError
	if _, err := service.UndoAgentChange(t.Context(), 7, ""); !errors.As(err, &failure) || failure.Code != codeAgentChangeNotConnected {
		t.Errorf("UndoAgentChange() error = %v, want %s", err, codeAgentChangeNotConnected)
	}
	if len(history.Turned) != 0 {
		t.Errorf("turned %q, want nothing", history.Turned)
	}
}

func TestAnUndoTellsWhatSomebodyChangedSince(t *testing.T) {
	history := &FakeAgentHistory{Outcome: agentchange.Outcome{Changed: &agentchange.Interference{
		Exists: true, ModifiedAt: time.UnixMilli(5000), Version: "v2", Effect: linediff.Comparison{Outcome: linediff.Lines},
	}}}
	service := NewAgentChangesService(history, FakeOpenSessions{deploySession("deploy")}, nil)
	outcome, err := service.UndoAgentChange(t.Context(), 7, "")
	if err != nil || outcome.Changed == nil || outcome.Changed.ModifiedAt != 5000 || outcome.Changed.Version != "v2" || !outcome.Changed.Exists {
		t.Errorf("UndoAgentChange() = %+v, %v", outcome.Changed, err)
	}
	history.Outcome.Changed.Exists = false
	if outcome, _ = service.UndoAgentChange(t.Context(), 7, ""); outcome.Changed.ModifiedAt != 0 {
		t.Errorf("a file that is gone was changed at %d", outcome.Changed.ModifiedAt)
	}
}

func TestFailuresOfAgentChangesHaveACode(t *testing.T) {
	history := &FakeAgentHistory{Err: errors.New("disk is full")}
	service := NewAgentChangesService(history, FakeOpenSessions{deploySession("deploy")}, nil)
	_, listErr := service.ListAgentChanges(t.Context())
	_, differenceErr := service.AgentChangeDifference(t.Context(), 7)
	_, undoErr := service.UndoAgentChange(t.Context(), 7, "")
	for _, err := range []error{listErr, differenceErr, undoErr, service.DeleteAgentChanges(t.Context())} {
		var failure *CodedError
		if !errors.As(err, &failure) || failure.Code != codeAgentChangeUnknown {
			t.Errorf("error = %v, want %s", err, codeAgentChangeUnknown)
		}
	}
}

func TestOldVersionsAreDeletedFromTheStartUntilTheEnd(t *testing.T) {
	history := &FakeAgentHistory{Expired: make(chan struct{})}
	service := NewAgentChangesService(history, nil, nil)
	ended := false
	service.atEnd = func() { ended = true }
	if err := service.ServiceStartup(t.Context(), application.ServiceOptions{}); err != nil {
		t.Fatal(err)
	}
	<-history.Expired
	if err := service.ServiceShutdown(); err != nil || !ended {
		t.Errorf("ServiceShutdown() = %v, released = %t", err, ended)
	}
}
