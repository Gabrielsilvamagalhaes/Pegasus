package mcp

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// DatabaseAccess is what an agent may do with a connection now.
//
//	if access.IsAutomatic { call.Decide(mcp.AllowedByPolicy) }
type DatabaseAccess struct {
	Target approval.DatabaseTarget
	// HostID is the server it goes through, and empty for a direct connection.
	HostID host.ID
	// IsAutomatic means that the user wants no questions about it.
	IsAutomatic bool
}

// GuardedDatabases is what the database gate knows of the connections.
//
//	var databases mcp.GuardedDatabases = agentDatabases
type GuardedDatabases interface {
	// Follow returns a context that ends with ErrDatabaseAccessChanged once the user
	// changes the connection. The caller calls stop.
	Follow(ctx context.Context, id database.ID) (followed context.Context, stop func())
	// Access opens the connection if need be, so that nobody approves a query that cannot
	// run. name is the database the agent named, or empty. It fails with
	// database.ErrNotFound for a connection without access too.
	Access(ctx context.Context, id database.ID, name string) (DatabaseAccess, error)
}

// ChatTabs tells in which terminal the user talks to an agent. *session.AgentSessions
// implements it.
//
//	var tabs mcp.ChatTabs = session.NewAgentSessions(hosts, hostSessions, registry)
type ChatTabs interface {
	// ChatTab is empty when there is none.
	ChatTab(owner session.OwnerID) session.ID
}

type databaseGate struct {
	databases GuardedDatabases
	approver  Approver
	tabs      ChatTabs
}

// NewDatabaseGate returns the gate that asks the user about every query of an agent, unless
// the user chose auto mode for the server of the connection, or let agents read from a
// direct one. What does more than read is refused before that, in auto mode too. The
// request shows below the terminal of the chat, as it has none of its own.
//
//	gates := []mcp.Gate{mcp.NewDatabaseGate(databases, approvals, agentSessions)}
func NewDatabaseGate(databases GuardedDatabases, approver Approver, tabs ChatTabs) Gate {
	return databaseGate{databases: databases, approver: approver, tabs: tabs}
}

// Pass implements Gate.
func (g databaseGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isQuery := call.Input.(QueryDatabaseInput)
	if !isQuery {
		return next(ctx, call)
	}
	if err := checkQuery(call.Client, input.Query); err != nil {
		return nil, err
	}
	ctx, stop := g.databases.Follow(ctx, input.ConnectionID)
	defer stop()
	access, err := g.databases.Access(ctx, input.ConnectionID, input.Database)
	if err != nil {
		return nil, databaseFailure(call.Client, err)
	}
	if access.IsAutomatic {
		call.Decide(AllowedByPolicy)
		return next(ctx, call)
	}
	return g.ask(ctx, call, input, access, next)
}

func checkQuery(client ClientID, query string) error {
	if len(query) > MaxQueryBytes {
		return &AgentError{Message: fmt.Sprintf(databaseTooLongFormat, len(query), MaxQueryBytes)}
	}
	if err := mysql.CheckReading(query); err != nil {
		return databaseFailure(client, err)
	}
	return nil
}

func (g databaseGate) ask(
	ctx context.Context, call ToolCall, input QueryDatabaseInput, access DatabaseAccess, next ToolHandler,
) (ToolOutput, error) {
	owner := session.OwnerID(call.Client)
	decision, err := g.approver.Ask(ctx, approval.Request{
		Kind: approval.DatabaseKind, HostID: access.HostID, Text: input.Query,
		Client: owner, Database: access.Target, ShownIn: g.tabs.ChatTab(owner),
	})
	if err != nil {
		if cause := context.Cause(ctx); cause != nil {
			err = cause
		}
		return nil, databaseApprovalFailure(err)
	}
	if decision.Verdict == approval.Approved {
		call.Decide(ApprovedByUser)
		return next(ctx, call)
	}
	return refusedQuery(call, decision), nil
}

func refusedQuery(call ToolCall, decision approval.Decision) ToolOutput {
	if decision.Verdict == approval.Expired {
		call.Decide(ApprovalExpired)
		return QueryDatabaseOutput{Status: StatusApprovalTimedOut, Notice: queryExpiredNotice}
	}
	call.Decide(DeniedByUser)
	denied := QueryDatabaseOutput{Status: StatusDenied, Notice: queryDeniedNotice}
	return withUserMessage(denied, decision.Message)
}
