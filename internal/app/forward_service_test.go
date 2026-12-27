package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeForwardRepository keeps one forward, and fails with Err.
type FakeForwardRepository struct {
	Err   error
	Saved forward.Forward
}

func (f *FakeForwardRepository) List(context.Context, host.ID) ([]forward.Forward, error) {
	return []forward.Forward{f.Saved}, f.Err
}

func (f *FakeForwardRepository) Get(context.Context, forward.ID) (forward.Forward, error) {
	return f.Saved, f.Err
}

func (f *FakeForwardRepository) Create(
	_ context.Context, hostID host.ID, details forward.Details,
) (forward.Forward, error) {
	f.Saved = forward.Forward{ID: "f1", HostID: hostID, Details: details}
	return f.Saved, f.Err
}

func (f *FakeForwardRepository) Update(
	_ context.Context, _ forward.ID, details forward.Details,
) (forward.Forward, error) {
	f.Saved.Details = details
	return f.Saved, f.Err
}

func (f *FakeForwardRepository) Delete(context.Context, forward.ID) error { return f.Err }

// FakeForwardRunner records what it was told, and fails to start with Err.
type FakeForwardRunner struct {
	Err     error
	Started []forward.ID
	Stopped []forward.ID
	Closed  bool
}

func (f *FakeForwardRunner) Start(_ context.Context, saved forward.Forward) error {
	f.Started = append(f.Started, saved.ID)
	return f.Err
}

func (f *FakeForwardRunner) Stop(id forward.ID) { f.Stopped = append(f.Stopped, id) }

func (f *FakeForwardRunner) Statuses() []forward.Status {
	return []forward.Status{{ForwardID: "f1", State: forward.StateActive}}
}

func (f *FakeForwardRunner) Close() { f.Closed = true }

func TestForwardServiceStopsWhatItChangesOrDeletes(t *testing.T) {
	repository, runner := &FakeForwardRepository{}, &FakeForwardRunner{}
	service, ctx := NewForwardService(repository, runner), context.Background()
	saved, createErr := service.CreateForward(ctx, "h1", forward.Details{Label: "db"})
	_, updateErr := service.UpdateForward(ctx, saved.ID, forward.Details{Label: "web"})
	startErr := service.StartForward(ctx, saved.ID)
	service.StopForward(saved.ID)
	deleteErr := service.DeleteForward(ctx, saved.ID)
	listed, listErr := service.ListForwards(ctx, "h1")
	if err := errors.Join(createErr, updateErr, startErr, deleteErr, listErr); err != nil {
		t.Fatalf("calls failed: %v", err)
	}
	if len(runner.Stopped) != 3 || len(runner.Started) != 1 || listed[0].Label != "web" {
		t.Errorf("stopped %v, started %v, listed %+v", runner.Stopped, runner.Started, listed)
	}
	if err := service.ServiceShutdown(); err != nil || !runner.Closed || len(service.ForwardStatuses()) != 1 {
		t.Errorf("ServiceShutdown() = %v, closed %v", err, runner.Closed)
	}
}

func expectCode(t *testing.T, err error, wanted ErrorCode) {
	t.Helper()
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != wanted {
		t.Errorf("error = %v, want code %s", err, wanted)
	}
}

func TestForwardServiceCodesItsFailures(t *testing.T) {
	broken := errors.New("disk on fire")
	service := NewForwardService(&FakeForwardRepository{Err: broken}, &FakeForwardRunner{})
	ctx := context.Background()
	_, listErr := service.ListForwards(ctx, "h")
	_, createErr := service.CreateForward(ctx, "h", forward.Details{})
	_, updateErr := service.UpdateForward(ctx, "f", forward.Details{})
	for _, err := range []error{listErr, createErr, updateErr, service.DeleteForward(ctx, "f"), service.StartForward(ctx, "f")} {
		expectCode(t, err, codeForwardStorage)
	}
}

// The real packages together: a host without a session cannot forward.
func TestComposedForwardsNeedASessionAndAnnounceTheState(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations(), forward.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	web, err := host.NewRepository(database).Create(t.Context(), host.Details{Name: "w", Address: "w", Port: 22, User: "u"})
	if err != nil {
		t.Fatal(err)
	}
	var events []string
	emit := func(name string, _ ...any) bool { events = append(events, name); return true }
	registry := session.NewRegistry(&sshtest.FakeSSHDialer{}, sessiontest.NewFakeObserver())
	service := composeForwards(database, registry, emit)
	details := forward.Details{Label: "db", LocalPort: 15432, RemoteHost: "db", RemotePort: 5432}
	saved, err := service.CreateForward(t.Context(), web.ID, details)
	if err != nil {
		t.Fatal(err)
	}
	expectCode(t, service.StartForward(t.Context(), saved.ID), "forward.no_session")
	if len(events) != 1 || events[0] != "forward:changed" {
		t.Errorf("events = %v, want one forward:changed", events)
	}
}
