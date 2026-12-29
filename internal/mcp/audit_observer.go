package mcp

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// What the agent reads when its command cannot be recorded.
const unrecordedText = "The command did not run: Pegasus cannot write its audit log. Ask the user to check Pegasus."

// auditWriteLimit is how long one write of the record may take.
const auditWriteLimit = 10 * time.Second

// AuditJournal keeps the record of the commands. *audit.Repository implements
// it.
//
//	var journal mcp.AuditJournal = audit.NewRepository(database)
type AuditJournal interface {
	Begin(ctx context.Context, attempt audit.Attempt) (audit.EntryID, error)
	Finish(ctx context.Context, id audit.EntryID, result audit.Result) error
	Describe(ctx context.Context, id audit.EntryID, text string) error
}

// SessionDirectory tells which sessions are live. *session.Registry implements
// it.
//
//	var directory mcp.SessionDirectory = session.NewRegistry(dialer, observer)
type SessionDirectory interface {
	List() []session.Entry
}

type auditGate struct {
	journal   AuditJournal
	directory SessionDirectory
	shared    SharedTabs

	mutex sync.Mutex
	// opened is what tells the sessions of a client, see knownSession.
	opened []openedSession
}

// NewAuditGate returns the gate that records every command of an agent, also
// the ones that do not run. It belongs outside the gates that decide or refuse,
// so it sees how they answered. A command that cannot be recorded does not run.
// How a command ends comes from its session and not from the agent, which may
// cancel the call, never ask again or leave, see commandEntry.
//
//	gates := []mcp.Gate{mcp.NewAuditGate(journal, registry, agentSessions), mcp.NewApprovalGate(agentSessions, approvals)}
func NewAuditGate(journal AuditJournal, directory SessionDirectory, shared SharedTabs) Gate {
	return &auditGate{journal: journal, directory: directory, shared: shared}
}

// Pass implements Gate.
func (g *auditGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	switch call.Tool {
	case RunCommandName:
		return g.record(ctx, call, next)
	case UploadFileName, DownloadFileName, EditFileName:
		return g.recordTransfer(ctx, call, next)
	case SendInputName:
		return g.recordInput(ctx, call, next)
	case OpenSessionName:
		return g.noteOpened(ctx, call, next)
	default:
		return next(ctx, call)
	}
}

// record writes the entry before anything happens, so that nothing runs without
// one, and its result afterwards. A result that cannot be written is only
// logged: the agent must still learn what its command did.
func (g *auditGate) record(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	attempt := g.attemptOf(call)
	// The agent may cancel or leave at any time, which must not cost the entry.
	writing, stop := context.WithTimeout(context.WithoutCancel(ctx), auditWriteLimit)
	id, err := g.journal.Begin(writing, attempt)
	stop()
	if err != nil {
		slog.Error("audit_write_failed", "client_id", call.Client, "stage", "before_command", "error", err.Error())
		return nil, &AgentError{Message: unrecordedText}
	}
	entry := &commandEntry{gate: g, id: id, client: call.Client}
	output, err := next(session.WithCommandObserver(ctx, entry), call)
	entry.callReturned(auditResult(call, output, err))
	return output, err
}

// finish has a context of its own: the call may be long over.
func (g *auditGate) finish(client ClientID, id audit.EntryID, result audit.Result) {
	writing, stop := context.WithTimeout(context.Background(), auditWriteLimit)
	defer stop()
	if err := g.journal.Finish(writing, id, result); err != nil {
		slog.Error("audit_write_failed", "client_id", client, "stage", "after_command",
			"entry_id", id, "error", err.Error())
	}
}

func (g *auditGate) attemptOf(call ToolCall) audit.Attempt {
	attempt := audit.Attempt{ClientID: audit.ClientID(call.Client)}
	switch input := call.Input.(type) {
	case RunCommandInput:
		attempt.SessionID, attempt.Command = g.knownSession(call.Client, input.SessionID), input.Command
		g.nameHost(&attempt)
	case UploadFileInput, DownloadFileInput, EditFileInput:
		asked, _ := transferCallOf(input)
		attempt.SessionID = g.knownSession(call.Client, asked.sessionID)
		attempt.Command, attempt.IsTransfer = askedTransfer(call.Tool, asked.request), true
		g.nameHost(&attempt)
	case SendInputInput:
		attempt.SessionID, attempt.Command = g.knownSession(call.Client, input.SessionID), inputText(input, false)
		attempt.IsInput = true
		g.nameHost(&attempt)
	case RefusedInput:
		attempt.Command, attempt.InvalidInput = refusedArguments(call.Tool, input), true
	}
	return attempt
}

// nameHost reads the registry, which also knows the session of a host the agent
// may not use anymore. Only a saved host is named: the label of any other
// session can hold an address and a login user.
func (g *auditGate) nameHost(attempt *audit.Attempt) {
	for _, live := range g.directory.List() {
		if live.SessionID == attempt.SessionID && live.HostID != "" {
			attempt.HostID, attempt.HostName, attempt.Shared = live.HostID, live.Label, live.Shared
			return
		}
	}
}
