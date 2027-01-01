package app

import (
	"context"
	"log/slog"
	"net"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of the forwards, translated under errors in
// locales/en/forward.json. The others come from package forward.
const codeForwardStorage ErrorCode = "forward.storage"

// forwardRepository is the part of forward.Repository this service uses.
type forwardRepository interface {
	List(ctx context.Context, hostID host.ID) ([]forward.Forward, error)
	Get(ctx context.Context, id forward.ID) (forward.Forward, error)
	Create(ctx context.Context, hostID host.ID, details forward.Details) (forward.Forward, error)
	Update(ctx context.Context, id forward.ID, details forward.Details) (forward.Forward, error)
	Delete(ctx context.Context, id forward.ID) error
}

// forwardRunner is the part of forward.Runner this service drives.
type forwardRunner interface {
	Start(ctx context.Context, saved forward.Forward) error
	Stop(id forward.ID)
	Resume(ctx context.Context, ended session.ID)
	Statuses() []forward.Status
	Close()
}

// ForwardService is the frontend's access to local port forwards. Changes of
// state arrive as "forward:changed" events. It has no MCP counterpart.
//
//	service := NewForwardService(repository, runner)
type ForwardService struct {
	forwards forwardRepository
	runner   forwardRunner
	// changing serializes Start, Update and Delete. Wails runs calls
	// concurrently, and a start that read a forward before its removal would
	// open a port nothing can stop.
	changing sync.Mutex
}

// NewForwardService returns the service over saved and running forwards.
//
//	application.NewService(NewForwardService(repository, runner))
func NewForwardService(forwards forwardRepository, runner forwardRunner) *ForwardService {
	return &ForwardService{forwards: forwards, runner: runner}
}

// composeForwards builds the service over the sessions of registry. emit is
// (*application.EventManager).Emit, whose data is untyped.
func composeForwards(
	database forward.Database, registry *session.Registry, emit func(string, ...any) bool,
) *ForwardService {
	notify := func(status forward.Status) { emit("forward:changed", status) }
	runner := forward.NewRunner(&net.ListenConfig{}, forward.OverSessions(registry), notify)
	return NewForwardService(forward.NewRepository(database), runner)
}

// ListForwards returns the saved forwards of a host, ordered by label.
//
//	saved, err := service.ListForwards(ctx, hostID)
func (f *ForwardService) ListForwards(ctx context.Context, hostID host.ID) ([]forward.Forward, error) {
	saved, err := f.forwards.List(ctx, hostID)
	if err != nil {
		return nil, codeError(err, forwardFailureCode)
	}
	return saved, nil
}

// CreateForward saves a new forward of a host.
//
//	saved, err := service.CreateForward(ctx, hostID, details)
func (f *ForwardService) CreateForward(
	ctx context.Context, hostID host.ID, details forward.Details,
) (forward.Forward, error) {
	saved, err := f.forwards.Create(ctx, hostID, details)
	if err != nil {
		return forward.Forward{}, codeError(err, forwardFailureCode)
	}
	slog.Info("forward_created", "forward_id", saved.ID, "host_id", hostID)
	return saved, nil
}

// UpdateForward replaces the details of a forward, stopping it if it runs.
//
//	saved, err := service.UpdateForward(ctx, id, details)
func (f *ForwardService) UpdateForward(
	ctx context.Context, id forward.ID, details forward.Details,
) (forward.Forward, error) {
	f.changing.Lock()
	defer f.changing.Unlock()
	saved, err := f.forwards.Update(ctx, id, details)
	if err != nil {
		return forward.Forward{}, codeError(err, forwardFailureCode)
	}
	f.runner.Stop(id)
	slog.Info("forward_updated", "forward_id", id)
	return saved, nil
}

// DeleteForward stops a forward and removes it.
//
//	err := service.DeleteForward(ctx, id)
func (f *ForwardService) DeleteForward(ctx context.Context, id forward.ID) error {
	f.changing.Lock()
	defer f.changing.Unlock()
	f.runner.Stop(id)
	if err := f.forwards.Delete(ctx, id); err != nil {
		return codeError(err, forwardFailureCode)
	}
	slog.Info("forward_deleted", "forward_id", id)
	return nil
}

// StartForward starts a forward through a connected session of its host.
//
//	err := service.StartForward(ctx, id)
func (f *ForwardService) StartForward(ctx context.Context, id forward.ID) error {
	f.changing.Lock()
	defer f.changing.Unlock()
	saved, err := f.forwards.Get(ctx, id)
	if err != nil {
		return codeError(err, forwardFailureCode)
	}
	if err := f.runner.Start(ctx, saved); err != nil {
		return codeError(err, forwardFailureCode)
	}
	return nil
}

// StopForward stops a forward. Stopping a stopped one does nothing.
//
//	service.StopForward(id)
func (f *ForwardService) StopForward(id forward.ID) { f.runner.Stop(id) }

// resumeForwards starts the forwards that the end of a session interrupted, once
// another session took its place.
func (f *ForwardService) resumeForwards(ctx context.Context, ended session.ID) {
	f.changing.Lock()
	defer f.changing.Unlock()
	f.runner.Resume(ctx, ended)
}

// ForwardStatuses returns every forward that is not stopped.
//
//	statuses := service.ForwardStatuses()
func (f *ForwardService) ForwardStatuses() []forward.Status { return f.runner.Statuses() }

// ServiceShutdown stops every forward when the application quits. Wails calls
// it.
//
//	err := service.ServiceShutdown()
func (f *ForwardService) ServiceShutdown() error {
	f.runner.Close()
	return nil
}

// forwardFailureCode covers what carries no code of its own: the database.
func forwardFailureCode(error) ErrorCode { return codeForwardStorage }
