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

// HostService is the frontend's access to the saved hosts. Connecting to one
// goes through TerminalService.
//
//	service := NewHostService(repository)
type HostService struct {
	hosts hostRepository
}

// NewHostService returns the service over hosts.
//
//	application.NewService(NewHostService(deps.hosts))
func NewHostService(hosts hostRepository) *HostService {
	return &HostService{hosts: hosts}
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

// DeleteHost removes a saved host. The interface confirms with the user first.
//
//	err := service.DeleteHost(ctx, id)
func (h *HostService) DeleteHost(ctx context.Context, id host.ID) error {
	if err := h.hosts.Delete(ctx, id); err != nil {
		return codeError(err, hostFailureCode)
	}
	slog.Info("host_deleted", "host_id", id)
	return nil
}

// hostFailureCode covers what carries no code of its own: the database.
func hostFailureCode(error) ErrorCode { return codeHostStorage }
