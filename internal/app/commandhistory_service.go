package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// codeCommandHistoryStorage is translated under errors in
// locales/en/commandhistory.json.
const codeCommandHistoryStorage ErrorCode = "commandhistory.storage"

// usedCommands is commandhistory.Repository.
type usedCommands interface {
	List(ctx context.Context, id host.ID) ([]string, error)
	Remember(ctx context.Context, id host.ID, command string) (bool, error)
	Forget(ctx context.Context, id host.ID) error
}

// CommandHistoryService is the frontend's access to the commands that the user ran
// on each saved host. An agent has none: there is no MCP counterpart.
//
//	service := NewCommandHistoryService(commandhistory.NewRepository(database))
type CommandHistoryService struct{ history usedCommands }

// NewCommandHistoryService returns the service over history.
//
//	application.NewService(NewCommandHistoryService(deps.history))
func NewCommandHistoryService(history usedCommands) *CommandHistoryService {
	return &CommandHistoryService{history: history}
}

// UsedCommands returns the commands of the host, the latest first.
//
//	commands, err := service.UsedCommands(ctx, id)
func (c *CommandHistoryService) UsedCommands(ctx context.Context, id host.ID) ([]string, error) {
	commands, err := c.history.List(ctx, id)
	if err != nil {
		return nil, codeError(err, commandHistoryFailureCode)
	}
	return commands, nil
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

// ForgetCommands removes every command of the host.
//
//	err := service.ForgetCommands(ctx, id)
func (c *CommandHistoryService) ForgetCommands(ctx context.Context, id host.ID) error {
	if err := c.history.Forget(ctx, id); err != nil {
		return codeError(err, commandHistoryFailureCode)
	}
	return nil
}

// commandHistoryFailureCode covers what carries no code of its own: the database.
func commandHistoryFailureCode(error) ErrorCode { return codeCommandHistoryStorage }
