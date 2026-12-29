package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeUsedCommands holds the commands of one host. Err fails every call.
type FakeUsedCommands struct {
	Added    []string
	Commands []string
	Err      error
}

func (f *FakeUsedCommands) List(context.Context, host.ID) (commandhistory.Suggestions, error) {
	return commandhistory.Suggestions{Added: f.Added, Ran: f.Commands}, f.Err
}

func (f *FakeUsedCommands) Add(_ context.Context, _ host.ID, command string) error {
	f.Added = append([]string{command}, f.Added...)
	return f.Err
}

func (f *FakeUsedCommands) Replace(ctx context.Context, id host.ID, old, command string) error {
	_ = f.Remove(ctx, id, old)
	return f.Add(ctx, id, command)
}

func (f *FakeUsedCommands) Remove(_ context.Context, _ host.ID, command string) error {
	f.Added = slices.DeleteFunc(f.Added, func(added string) bool { return added == command })
	return f.Err
}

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
	if got, err := service.SuggestedCommands(t.Context(), "h"); err != nil || !slices.Equal(got.Ran, []string{"ls"}) {
		t.Errorf("SuggestedCommands() = %+v, %v", got, err)
	}
	if err := service.ForgetCommands(t.Context(), "h"); err != nil {
		t.Fatalf("ForgetCommands() error = %v", err)
	}
	if got, _ := service.SuggestedCommands(t.Context(), "h"); len(got.Ran) != 0 {
		t.Errorf("SuggestedCommands() = %+v after ForgetCommands()", got)
	}
}

func TestCommandHistoryServiceCodesItsFailures(t *testing.T) {
	service := NewCommandHistoryService(&FakeUsedCommands{Err: errors.New("disk full")})
	_, listErr := service.SuggestedCommands(t.Context(), "h")
	_, rememberErr := service.RememberCommand(t.Context(), "h", "ls")
	for _, err := range []error{listErr, rememberErr, service.ForgetCommands(t.Context(), "h")} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeCommandHistoryStorage {
			t.Errorf("error = %v, want %s", err, codeCommandHistoryStorage)
		}
	}
}

func TestCommandHistoryServiceChangesTheAddedOnes(t *testing.T) {
	service := NewCommandHistoryService(&FakeUsedCommands{})
	for _, err := range []error{
		service.AddCommand(t.Context(), "h", "ls"), service.AddCommand(t.Context(), "h", "df"),
		service.ReplaceCommand(t.Context(), "h", "df", "df -h"), service.RemoveCommand(t.Context(), "h", "ls"),
	} {
		if err != nil {
			t.Fatalf("error = %v", err)
		}
	}
	if got, err := service.SuggestedCommands(t.Context(), "h"); err != nil || !slices.Equal(got.Added, []string{"df -h"}) {
		t.Errorf("SuggestedCommands() = %+v, %v", got, err)
	}
}

func TestCommandHistoryServiceSaysWhyItRefuses(t *testing.T) {
	for err, want := range map[error]ErrorCode{
		commandhistory.ErrMayHoldSecret: codeCommandSecret, commandhistory.ErrAlreadyAdded: codeCommandAdded,
		commandhistory.ErrNotSuggestable: codeCommandInvalid, errors.New("disk full"): codeCommandHistoryStorage,
	} {
		service := NewCommandHistoryService(&FakeUsedCommands{Err: err})
		var coded *CodedError
		if got := service.AddCommand(t.Context(), "h", "x"); !errors.As(got, &coded) || coded.Code != want {
			t.Errorf("AddCommand() error = %v, want %s", got, want)
		}
	}
}
