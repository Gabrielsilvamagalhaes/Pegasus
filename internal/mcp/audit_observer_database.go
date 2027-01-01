package mcp

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// RecordedDatabase is a connection as the audit names it. The host is empty for a direct
// one.
//
//	mcp.RecordedDatabase{Name: "storefront", HostID: saved.HostID, HostName: "db-primary"}
type RecordedDatabase struct {
	Name     string
	HostID   host.ID
	HostName string
}

// DatabaseNames names a connection, also one that agents may not use. It is empty for an ID
// that is none: the agent chooses it.
//
//	var names mcp.DatabaseNames = agentDatabases
type DatabaseNames interface {
	NameDatabase(ctx context.Context, id database.ID) RecordedDatabase
}

type databaseAuditGate struct {
	journal AuditJournal
	names   DatabaseNames
}

// NewDatabaseAuditGate returns the gate that records every query of an agent, also one that
// is denied or refused: when, on which connection, who let it through and how it ended. The
// rows are never recorded. A query that cannot be recorded does not run. It belongs outside
// the gates that decide, as NewAuditGate.
//
//	gates := []mcp.Gate{mcp.NewDatabaseAuditGate(journal, databases), mcp.NewDatabaseGate(databases, approvals, tabs)}
func NewDatabaseAuditGate(journal AuditJournal, names DatabaseNames) Gate {
	return databaseAuditGate{journal: journal, names: names}
}

// Pass implements Gate.
func (g databaseAuditGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	if call.Tool != QueryDatabaseName {
		return next(ctx, call)
	}
	// The agent may cancel or leave at any time, which must not cost the entry.
	writing, stop := context.WithTimeout(context.WithoutCancel(ctx), auditWriteLimit)
	id, err := g.journal.Begin(writing, g.attemptOf(writing, call))
	stop()
	if err != nil {
		slog.Error("audit_write_failed", "client_id", call.Client, "stage", "before_query", "error", err.Error())
		return nil, &AgentError{Message: databaseUnrecordedText}
	}
	output, err := next(ctx, call)
	g.finish(call, id, queryResult(call, output, err))
	return output, err
}

func (g databaseAuditGate) attemptOf(ctx context.Context, call ToolCall) audit.Attempt {
	attempt := audit.Attempt{ClientID: audit.ClientID(call.Client), IsQuery: true}
	switch input := call.Input.(type) {
	case QueryDatabaseInput:
		named := g.names.NameDatabase(ctx, input.ConnectionID)
		attempt.Command, attempt.DatabaseName = input.Query, named.Name
		attempt.HostID, attempt.HostName = named.HostID, named.HostName
	case RefusedInput:
		attempt.Command, attempt.InvalidInput = refusedArguments(call.Tool, input), true
	}
	return attempt
}

func (g databaseAuditGate) finish(call ToolCall, id audit.EntryID, result audit.Result) {
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	if err := g.journal.Finish(writing, id, result); err != nil {
		slog.Error("audit_write_failed", "client_id", call.Client, "stage", "after_query", "entry_id", id, "error", err.Error())
	}
}

func queryResult(call ToolCall, output ToolOutput, err error) audit.Result {
	decision := call.Decision()
	result := audit.Result{Decision: audit.Decision(decision), Outcome: audit.OutcomeNotRun}
	isAllowed := decision == AllowedByPolicy || decision == ApprovedByUser
	switch answer, isQuery := output.(QueryDatabaseOutput); {
	case err == nil && isQuery && answer.Status == StatusCompleted:
		result.Outcome = audit.OutcomeCompleted
	case err != nil && isAllowed && !saysNotRead(err):
		result.Outcome = audit.OutcomeUnknown
	}
	return result
}
