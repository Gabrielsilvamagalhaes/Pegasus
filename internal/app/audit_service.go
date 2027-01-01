package app

import (
	"context"
	"log/slog"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// codeAuditStorage is translated under errors in locales/en/audit.json.
const codeAuditStorage ErrorCode = "audit.storage"

// AuditEntry is one command of an agent as the frontend shows it. Parts is the
// command with everything that would hide in it escaped.
//
//	entry := AuditEntry{ID: 7, Outcome: audit.OutcomeCompleted, ExitCode: &code}
type AuditEntry struct {
	ID audit.EntryID `json:"id"`
	// At is in milliseconds since 1970.
	At       int64          `json:"at"`
	ClientID audit.ClientID `json:"clientId"`
	// Session is the session ID, escaped as Parts are: older entries hold the
	// bytes the agent sent (issue #24).
	Session      []session.CommandPart `json:"session"`
	HostID       host.ID               `json:"hostId"`
	HostName     string                `json:"hostName"`
	Parts        []session.CommandPart `json:"parts"`
	Cut          bool                  `json:"cut"`
	InvalidInput bool                  `json:"invalidInput"`
	Shared       bool                  `json:"shared"`
	// IsInput means that Parts were typed into a command that ran, and are none.
	IsInput bool `json:"isInput"`
	// IsQuery means that Parts are a query of the database DatabaseName.
	IsQuery      bool           `json:"isQuery"`
	DatabaseName string         `json:"databaseName"`
	Decision     audit.Decision `json:"decision"`
	Outcome      audit.Outcome  `json:"outcome"`
	ExitCode     *int           `json:"exitCode"`
}

// AuditPage is a stretch of the audit log, newest first.
//
//	if page.More { offerOlderEntries() }
type AuditPage struct {
	Entries []AuditEntry `json:"entries"`
	More    bool         `json:"more"`
}

// auditLog is the part of audit.Repository this service reads.
type auditLog interface {
	List(ctx context.Context, query audit.Query) (audit.Page, error)
	Hosts(ctx context.Context) ([]audit.RecordedHost, error)
}

// interruptedLog is the part of audit.Repository that startup uses.
type interruptedLog interface {
	CloseInterrupted(ctx context.Context) (int64, error)
}

// journaledServer closes the entries of an earlier run before an agent can
// connect. Only the application that owns the agent socket gets to serve, so a
// second one leaves the commands that run in the first alone (issue #22, f87).
type journaledServer struct {
	agentServer
	log interruptedLog
}

// Serve implements agentServer.
func (j journaledServer) Serve(ctx context.Context, listener net.Listener) error {
	closeInterruptedEntries(ctx, j.log)
	return j.agentServer.Serve(ctx, listener)
}

// closeInterruptedEntries fails silently: a log that cannot be written is no
// reason not to serve, since no command runs without it.
func closeInterruptedEntries(ctx context.Context, log interruptedLog) {
	closed, err := log.CloseInterrupted(ctx)
	if err != nil {
		slog.Error("audit_write_failed", "stage", "startup", "error", err.Error())
		return
	}
	slog.Info("audit_entries_interrupted", "count", closed)
}

// AuditService is the frontend's read access to what agents did. It changes
// nothing, and it has no MCP counterpart.
//
//	service := NewAuditService(deps.journal)
type AuditService struct {
	log auditLog
}

// NewAuditService returns the service over log.
//
//	application.NewService(NewAuditService(deps.journal))
func NewAuditService(log auditLog) *AuditService {
	return &AuditService{log: log}
}

// ListAuditEntries returns a page of the entries of hostID, or of every host
// when it is empty, older than before, or the newest ones when it is 0.
//
//	page, err := service.ListAuditEntries(ctx, "", 0)
func (a *AuditService) ListAuditEntries(ctx context.Context, hostID host.ID, before audit.EntryID) (AuditPage, error) {
	page, err := a.log.List(ctx, audit.Query{HostID: hostID, Before: before})
	if err != nil {
		slog.Error("audit_read_failed", "host_id", hostID, "error", err.Error())
		return AuditPage{}, codeError(err, auditFailureCode)
	}
	shown := AuditPage{Entries: make([]AuditEntry, 0, len(page.Entries)), More: page.More}
	for _, entry := range page.Entries {
		shown.Entries = append(shown.Entries, shownEntry(entry))
	}
	return shown, nil
}

func shownEntry(entry audit.Entry) AuditEntry {
	visible := session.VisibleCommand
	if entry.IsQuery {
		visible = session.VisibleQuery
	}
	return AuditEntry{
		ID: entry.ID, At: entry.At.UnixMilli(), ClientID: entry.ClientID, Session: session.VisibleCommand(string(entry.SessionID)),
		HostID: entry.HostID, HostName: entry.HostName, Parts: visible(entry.Command),
		Cut: entry.Cut, InvalidInput: entry.InvalidInput, Shared: entry.Shared, IsInput: entry.IsInput,
		IsQuery: entry.IsQuery, DatabaseName: entry.DatabaseName,
		Decision: entry.Decision, Outcome: entry.Outcome, ExitCode: entry.ExitCode,
	}
}

// ListAuditHosts returns the hosts that have entries, deleted ones too.
//
//	recorded, err := service.ListAuditHosts(ctx)
func (a *AuditService) ListAuditHosts(ctx context.Context) ([]audit.RecordedHost, error) {
	recorded, err := a.log.Hosts(ctx)
	if err != nil {
		slog.Error("audit_read_failed", "error", err.Error())
		return nil, codeError(err, auditFailureCode)
	}
	return recorded, nil
}

// auditFailureCode covers what carries no code of its own: the database.
func auditFailureCode(error) ErrorCode { return codeAuditStorage }
