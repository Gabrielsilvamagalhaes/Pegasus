package app

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// Translated under errors in locales/en/commandhistory.json.
const (
	codeCommandHistoryStorage ErrorCode = "commandhistory.storage"
	codeCommandSecret         ErrorCode = "commandhistory.secret"
	codeCommandAdded          ErrorCode = "commandhistory.added"
	codeCommandInvalid        ErrorCode = "commandhistory.invalid"
)

// usedCommands is commandhistory.Repository.
type usedCommands interface {
	List(ctx context.Context, id host.ID) (commandhistory.Suggestions, error)
	Remember(ctx context.Context, id host.ID, command string) (bool, error)
	Add(ctx context.Context, id host.ID, command string) error
	Replace(ctx context.Context, id host.ID, old, command string) error
	Remove(ctx context.Context, id host.ID, command string) error
	Forget(ctx context.Context, id host.ID) error
}

// CommandHistoryService is the frontend's access to the commands that the user ran on
// each saved host or added to its suggestions. An agent has none: there is no MCP counterpart.
//
//	service := NewCommandHistoryService(commandhistory.NewRepository(database))
type CommandHistoryService struct{ history usedCommands }

// NewCommandHistoryService returns the service over history.
//
//	application.NewService(NewCommandHistoryService(deps.history))
func NewCommandHistoryService(history usedCommands) *CommandHistoryService {
	return &CommandHistoryService{history: history}
}

// SuggestedCommands returns the commands of the host, the added ones apart.
//
//	suggestions, err := service.SuggestedCommands(ctx, id)
func (c *CommandHistoryService) SuggestedCommands(ctx context.Context, id host.ID) (commandhistory.Suggestions, error) {
	suggestions, err := c.history.List(ctx, id)
	if err != nil {
		return commandhistory.Suggestions{}, codeError(err, commandHistoryFailureCode)
	}
	return suggestions, nil
}

// RememberCommand reports whether the command was kept. One that may hold a secret
// is not, and must not be suggested either.
//
//	isKept, err := service.RememberCommand(ctx, id, "df -h")
func (c *CommandHistoryService) RememberCommand(ctx context.Context, id host.ID, command string) (bool, error) {
	isKept, err := c.history.Remember(ctx, id, command)
	if err != nil {
		return false, codeError(err, commandHistoryFailureCode)
	}
	return isKept, nil
}

// AddCommand keeps a command among those that the user added.
//
//	err := service.AddCommand(ctx, id, "docker compose logs -f")
func (c *CommandHistoryService) AddCommand(ctx context.Context, id host.ID, command string) error {
	return codeCommandFailure(c.history.Add(ctx, id, command))
}

// ReplaceCommand changes a command, which is then one that the user added.
//
//	err := service.ReplaceCommand(ctx, id, "df -h", "df -h /srv")
func (c *CommandHistoryService) ReplaceCommand(ctx context.Context, id host.ID, old, command string) error {
	return codeCommandFailure(c.history.Replace(ctx, id, old, command))
}

// RemoveCommand takes one command away.
//
//	err := service.RemoveCommand(ctx, id, "df -h")
func (c *CommandHistoryService) RemoveCommand(ctx context.Context, id host.ID, command string) error {
	return codeCommandFailure(c.history.Remove(ctx, id, command))
}

// ForgetCommands removes every command of the host that the user did not add.
//
//	err := service.ForgetCommands(ctx, id)
func (c *CommandHistoryService) ForgetCommands(ctx context.Context, id host.ID) error {
	return codeCommandFailure(c.history.Forget(ctx, id))
}

// codeCommandFailure keeps nil a nil error: codeError returns a pointer.
func codeCommandFailure(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, commandHistoryFailureCode)
}

// commandHistoryFailureCode takes what it does not know for a failure of the database.
func commandHistoryFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, commandhistory.ErrMayHoldSecret):
		return codeCommandSecret
	case errors.Is(err, commandhistory.ErrAlreadyAdded):
		return codeCommandAdded
	case errors.Is(err, commandhistory.ErrNotSuggestable):
		return codeCommandInvalid
	}
	return codeCommandHistoryStorage
}
