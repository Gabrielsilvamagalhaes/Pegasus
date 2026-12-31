package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// AgentBatchOutcome is what became of the files of a folder that an agent copied.
//
//	if len(outcome.Changed) > 0 { tellThatTheyStay(outcome.Changed) }
type AgentBatchOutcome struct {
	// Turned counts the files that were undone, or redone.
	Turned int `json:"turned"`
	// Changed are the paths of those that somebody changed since. Nothing was done to them.
	Changed []string `json:"changed"`
	// Failed are the paths of those that could not be written.
	Failed []string `json:"failed"`
}

// UndoAgentBatch undoes every change of a folder that can be (issue #36).
//
//	outcome, err := service.UndoAgentBatch(ctx, change.Batch)
func (a *AgentChangesService) UndoAgentBatch(ctx context.Context, batch agentchange.BatchID) (AgentBatchOutcome, error) {
	return a.turnBatch(ctx, batch, "undo", a.history.UndoBatch)
}

// RedoAgentBatch makes the changes of a folder again that were undone.
//
//	outcome, err := service.RedoAgentBatch(ctx, change.Batch)
func (a *AgentChangesService) RedoAgentBatch(ctx context.Context, batch agentchange.BatchID) (AgentBatchOutcome, error) {
	return a.turnBatch(ctx, batch, "redo", a.history.RedoBatch)
}

func (a *AgentChangesService) turnBatch(
	ctx context.Context, batch agentchange.BatchID, direction string,
	run func(context.Context, agentchange.BatchID, session.ID) (agentchange.BatchOutcome, error),
) (AgentBatchOutcome, error) {
	login, err := a.history.BatchLogin(ctx, batch)
	if err != nil {
		return AgentBatchOutcome{}, codeError(err, agentChangeFailureCode)
	}
	through, isOpen := a.sessionOf(login)
	if !isOpen {
		return AgentBatchOutcome{}, noSessionOfLogin()
	}
	outcome, err := run(ctx, batch, through)
	slog.Info("agent_batch_turned", "direction", direction, "batch", batch, "session_id", through,
		"turned", outcome.Turned, "changed", len(outcome.Changed), "failed", len(outcome.Failed))
	if err != nil {
		return AgentBatchOutcome{}, codeError(err, agentChangeFailureCode)
	}
	return AgentBatchOutcome{
		Turned: outcome.Turned, Changed: append([]string{}, outcome.Changed...), Failed: append([]string{}, outcome.Failed...),
	}, nil
}

func noSessionOfLogin() error {
	return &CodedError{Code: codeAgentChangeNotConnected, Detail: "no session of this login is open"}
}
