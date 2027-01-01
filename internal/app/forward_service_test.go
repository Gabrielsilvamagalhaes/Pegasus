package app

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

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
	Resumed []session.ID
	Closed  bool
	// Calls lists starts and stops in the order they arrived.
	Calls []string
}

func (f *FakeForwardRunner) Start(_ context.Context, saved forward.Forward) error {
	f.Started = append(f.Started, saved.ID)
	f.Calls = append(f.Calls, "start "+string(saved.ID))
	return f.Err
}

func (f *FakeForwardRunner) Stop(id forward.ID) {
	f.Stopped = append(f.Stopped, id)
	f.Calls = append(f.Calls, "stop "+string(id))
}

func (f *FakeForwardRunner) Resume(_ context.Context, ended session.ID) {
	f.Resumed = append(f.Resumed, ended)
}

func (f *FakeForwardRunner) Statuses() []forward.Status {
	return []forward.Status{{ForwardID: "f1", State: forward.StateActive}}
}

func (f *FakeForwardRunner) Close() { f.Closed = true }

func TestForwardServiceResumesWhatASessionInterrupted(t *testing.T) {
	runner := &FakeForwardRunner{}
	NewForwardService(&FakeForwardRepository{}, runner).resumeForwards(t.Context(), "old")
	if !slices.Equal(runner.Resumed, []session.ID{"old"}) {
		t.Errorf("resumed %v, want the forwards of old", runner.Resumed)
	}
}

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

// PausingForwardRepository holds Get until Resume is closed.
type PausingForwardRepository struct {
	FakeForwardRepository
	Reading chan struct{}
	Resume  chan struct{}
}

func (p *PausingForwardRepository) Get(ctx context.Context, id forward.ID) (forward.Forward, error) {
	close(p.Reading)
	<-p.Resume
	return p.FakeForwardRepository.Get(ctx, id)
}

// startWhile runs change between the read and the start of a StartForward, and
// returns what the runner was told, in order.
func startWhile(t *testing.T, change func(*ForwardService) error) []string {
	t.Helper()
	repository := &PausingForwardRepository{Reading: make(chan struct{}), Resume: make(chan struct{})}
	repository.Saved.ID = "f1"
	runner := &FakeForwardRunner{}
	service := NewForwardService(repository, runner)
	started, changed := make(chan error, 1), make(chan error, 1)
	go func() { started <- service.StartForward(context.Background(), "f1") }()
	<-repository.Reading
	go func() { changed <- change(service) }()
	// Time for a change that does not wait to get ahead of the start.
	time.Sleep(100 * time.Millisecond)
	close(repository.Resume)
	if err := errors.Join(<-started, <-changed); err != nil {
		t.Fatalf("calls failed: %v", err)
	}
	return runner.Calls
}

func TestForwardChangesWaitForAStartInProgress(t *testing.T) {
	ctx := context.Background()
	changes := map[string]func(*ForwardService) error{
		"delete": func(s *ForwardService) error { return s.DeleteForward(ctx, "f1") },
		"update": func(s *ForwardService) error {
			_, err := s.UpdateForward(ctx, "f1", forward.Details{Label: "web"})
			return err
		},
	}
	for name, change := range changes {
		if calls := startWhile(t, change); !slices.Equal(calls, []string{"start f1", "stop f1"}) {
			t.Errorf("%s: runner was told %v, want the start and then the stop", name, calls)
		}
	}
}
