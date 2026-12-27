package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeIntegrationSwitch holds the switch of one host. Err fails every call.
type FakeIntegrationSwitch struct {
	On  bool
	Err error
}

func (f *FakeIntegrationSwitch) ShellIntegration(context.Context, host.ID) (bool, error) {
	return f.On, f.Err
}

func (f *FakeIntegrationSwitch) SetShellIntegration(_ context.Context, _ host.ID, isOn bool) error {
	if f.Err == nil {
		f.On = isOn
	}
	return f.Err
}

func TestShellIntegrationServiceReadsAndWritesTheSwitch(t *testing.T) {
	service := NewShellIntegrationService(&FakeIntegrationSwitch{On: true})
	if err := service.SetShellIntegration(t.Context(), "h", false); err != nil {
		t.Fatalf("SetShellIntegration() error = %v", err)
	}
	if isOn, err := service.ShellIntegration(t.Context(), "h"); isOn || err != nil {
		t.Errorf("ShellIntegration() = %t, %v; want false", isOn, err)
	}
}

func TestShellIntegrationServiceCodesItsFailures(t *testing.T) {
	service := NewShellIntegrationService(&FakeIntegrationSwitch{Err: errors.New("disk full")})
	_, readErr := service.ShellIntegration(t.Context(), "h")
	for _, err := range []error{readErr, service.SetShellIntegration(t.Context(), "h", true)} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeShellIntegrationStorage {
			t.Errorf("error = %v, want %s", err, codeShellIntegrationStorage)
		}
	}
}
