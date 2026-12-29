package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeUsedCommands holds the commands of one host. Err fails every call.
type FakeUsedCommands struct {
	Commands []string
	Err      error
}

func (f *FakeUsedCommands) List(context.Context, host.ID) ([]string, error) { return f.Commands, f.Err }

func (f *FakeUsedCommands) Remember(_ context.Context, _ host.ID, command string) (bool, error) {
	f.Commands = append([]string{command}, f.Commands...)
	return f.Err == nil, f.Err
}

func (f *FakeUsedCommands) Forget(context.Context, host.ID) error {
	f.Commands = nil
	return f.Err
}

func TestCommandHistoryServiceKeepsAndForgets(t *testing.T) {
	service := NewCommandHistoryService(&FakeUsedCommands{})
	if isKept, err := service.RememberCommand(t.Context(), "h", "ls"); !isKept || err != nil {
		t.Fatalf("RememberCommand() = %t, %v", isKept, err)
	}
	if got, err := service.UsedCommands(t.Context(), "h"); err != nil || !slices.Equal(got, []string{"ls"}) {
		t.Errorf("UsedCommands() = %q, %v", got, err)
	}
	if err := service.ForgetCommands(t.Context(), "h"); err != nil {
		t.Fatalf("ForgetCommands() error = %v", err)
	}
	if got, _ := service.UsedCommands(t.Context(), "h"); len(got) != 0 {
		t.Errorf("UsedCommands() = %q after ForgetCommands()", got)
	}
}

func TestCommandHistoryServiceCodesItsFailures(t *testing.T) {
	service := NewCommandHistoryService(&FakeUsedCommands{Err: errors.New("disk full")})
	_, listErr := service.UsedCommands(t.Context(), "h")
	_, rememberErr := service.RememberCommand(t.Context(), "h", "ls")
	for _, err := range []error{listErr, rememberErr, service.ForgetCommands(t.Context(), "h")} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeCommandHistoryStorage {
			t.Errorf("error = %v, want %s", err, codeCommandHistoryStorage)
		}
	}
}
