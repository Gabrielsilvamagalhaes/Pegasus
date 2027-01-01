package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Failures of the saved hosts, translated under errors in
// locales/en/hosts.json. The invalid input codes come from package host.
const codeHostStorage ErrorCode = "hosts.storage"

// hostRepository is the part of host.Repository this service uses.
type hostRepository interface {
	List(ctx context.Context) ([]host.Host, error)
	Create(ctx context.Context, details host.Details) (host.Host, error)
	Update(ctx context.Context, id host.ID, details host.Details) (host.Host, error)
	Delete(ctx context.Context, id host.ID) error
}

// hostDeletionHook removes what a feature keeps for a host. It runs while the
// host still exists; an error keeps the host and is shown to the user.
type hostDeletionHook func(ctx context.Context, id host.ID) error

// hostDeletionHooks lists what goes away with a host, one line per feature.
func hostDeletionHooks(deps dependencies) []hostDeletionHook {
	return []hostDeletionHook{
		// Every kind of saved secret: password, passphrase, sudo password.
		deps.hostSecrets.ForgetHost,
		forgetSharing(deps.agentSessions),
		deps.agentsMD.Forget,
	}
}

// HostService is the frontend's access to the saved hosts. Connecting to one
// goes through TerminalService.
//
//	service := NewHostService(repository)
type HostService struct {
	hosts hostRepository
	// beforeDelete runs in order, and stops at the first error.
	beforeDelete []hostDeletionHook
}

// NewHostService returns the service over hosts.
//
//	application.NewService(NewHostService(deps.hosts))
func NewHostService(hosts hostRepository) *HostService {
	return &HostService{hosts: hosts}
}

// withDeletionHooks makes DeleteHost run hooks before it removes the host.
func (h *HostService) withDeletionHooks(hooks []hostDeletionHook) *HostService {
	h.beforeDelete = hooks
	return h
}

// ListHosts returns every saved host, ordered by name.
//
//	saved, err := service.ListHosts(ctx)
func (h *HostService) ListHosts(ctx context.Context) ([]host.Host, error) {
	saved, err := h.hosts.List(ctx)
	if err != nil {
		return nil, codeError(err, hostFailureCode)
	}
	return saved, nil
}

// CreateHost saves a new host.
//
//	saved, err := service.CreateHost(ctx, details)
func (h *HostService) CreateHost(ctx context.Context, details host.Details) (host.Host, error) {
	saved, err := h.hosts.Create(ctx, details)
	if err != nil {
		return host.Host{}, codeError(err, hostFailureCode)
	}
	slog.Info("host_created", "host_id", saved.ID)
	return saved, nil
}

// UpdateHost replaces the details of a saved host.
//
//	saved, err := service.UpdateHost(ctx, id, details)
func (h *HostService) UpdateHost(ctx context.Context, id host.ID, details host.Details) (host.Host, error) {
	saved, err := h.hosts.Update(ctx, id, details)
	if err != nil {
		return host.Host{}, codeError(err, hostFailureCode)
	}
	slog.Info("host_updated", "host_id", id)
	return saved, nil
}

// DeleteHost removes a saved host and what the features keep for it. The
// interface confirms with the user first.
//
//	err := service.DeleteHost(ctx, id)
func (h *HostService) DeleteHost(ctx context.Context, id host.ID) error {
	for _, forget := range h.beforeDelete {
		if err := forget(ctx, id); err != nil {
			return codeError(err, hostFailureCode)
		}
	}
	if err := h.hosts.Delete(ctx, id); err != nil {
		return codeError(err, hostFailureCode)
	}
	slog.Info("host_deleted", "host_id", id)
	return nil
}

// hostFailureCode covers what carries no code of its own: the database.
func hostFailureCode(error) ErrorCode { return codeHostStorage }
