package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// codeShellIntegrationStorage is translated under errors in
// locales/en/shellintegration.json. A host that is gone brings its code from
// package host.
const codeShellIntegrationStorage ErrorCode = "shellintegration.storage"

// shellIntegrationSwitches is the part of host.Repository this service uses.
type shellIntegrationSwitches interface {
	ShellIntegration(ctx context.Context, id host.ID) (bool, error)
	SetShellIntegration(ctx context.Context, id host.ID, isOn bool) error
}

// ShellIntegrationService is the frontend's access to the shell integration
// switch of each host.
//
//	service := NewShellIntegrationService(repository)
type ShellIntegrationService struct {
	hosts shellIntegrationSwitches
}

// NewShellIntegrationService returns the service over hosts.
//
//	application.NewService(NewShellIntegrationService(deps.hosts))
func NewShellIntegrationService(hosts shellIntegrationSwitches) *ShellIntegrationService {
	return &ShellIntegrationService{hosts: hosts}
}

// ShellIntegration reports whether new sessions on the host get it.
//
//	isOn, err := service.ShellIntegration(ctx, id)
func (s *ShellIntegrationService) ShellIntegration(ctx context.Context, id host.ID) (bool, error) {
	isOn, err := s.hosts.ShellIntegration(ctx, id)
	if err != nil {
		return false, codeError(err, shellIntegrationFailureCode)
	}
	return isOn, nil
}

// SetShellIntegration turns it on or off for the sessions opened from then on.
//
//	err := service.SetShellIntegration(ctx, id, false)
func (s *ShellIntegrationService) SetShellIntegration(ctx context.Context, id host.ID, isOn bool) error {
	if err := s.hosts.SetShellIntegration(ctx, id, isOn); err != nil {
		return codeError(err, shellIntegrationFailureCode)
	}
	slog.Info("shell_integration_changed", "host_id", id, "on", isOn)
	return nil
}

// shellIntegrationFailureCode covers what carries no code of its own: the
// database.
func shellIntegrationFailureCode(error) ErrorCode { return codeShellIntegrationStorage }
