// Package audit keeps the record of what the agent did on the servers of the
// user: which command, where, who let it through and how it ended. The output
// of a command is never part of it.
package audit

import (
	"embed"
	"io/fs"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Migrations returns the schema of the tables this package owns, for
// sqlitedb.New.
//
//	database := sqlitedb.New(path, audit.Migrations())
func Migrations() fs.FS { return migrationFiles }

// The agent chooses these bytes, also in calls that are refused, so an entry
// keeps no more of them.
const (
	// MaxCommandBytes is as long as a command that can run.
	MaxCommandBytes = session.MaxCommandBytes
	maxSessionBytes = 128
)

// PageSize is how many entries List returns at most.
const PageSize = 50

// EntryID identifies an entry. A later entry has a higher one.
//
//	err := journal.Finish(ctx, id, result)
type EntryID int64

// ClientID names the agent connection that made a call. Package mcp, which
// this one cannot import, converts its ClientID.
//
//	audit.Attempt{ClientID: audit.ClientID(call.Client)}
type ClientID string

// Decision is who let a command through or stopped it, with the values of
// mcp.CallDecision. It is empty when nobody decided.
//
//	audit.Result{Decision: audit.Decision(call.Decision())}
type Decision string

// DecisionBlockedByUser is the decision about a call that the panic button of
// the user refused or interrupted before anything allowed it.
const DecisionBlockedByUser Decision = "blocked_by_user"

// Outcome is what became of a command.
//
//	if entry.Outcome == audit.OutcomeCompleted { use(*entry.ExitCode) }
type Outcome string

// The outcomes of a command.
const (
	// OutcomePending is an entry without a result: the call is still in
	// progress, or its result could not be written. The next run of the
	// application makes it OutcomeUnknown, or OutcomeNotRun for a file transfer
	// that did not start.
	OutcomePending Outcome = "pending"
	// OutcomeRunning means that the command outlasted its call, and that its
	// end was not seen since.
	OutcomeRunning   Outcome = "running"
	OutcomeCompleted Outcome = "completed"
	OutcomeNotRun    Outcome = "not_run"
	// OutcomeUnknown means that the command may have taken effect.
	OutcomeUnknown Outcome = "unknown"
	// OutcomeFirstKeyTyped is for an input that ended after its first key, which the
	// program may have acted on (issue #21).
	OutcomeFirstKeyTyped Outcome = "first_key_typed"
)

// Attempt is a command an agent asked for, as known before anything happens.
//
//	id, err := journal.Begin(ctx, audit.Attempt{ClientID: client, HostID: saved.ID, Command: "uptime"})
type Attempt struct {
	ClientID  ClientID
	SessionID session.ID
	// HostID and HostName are empty when the session names no saved host.
	HostID   host.ID
	HostName string
	Command  string
	// Cut is set by Begin when Command was too long to keep whole.
	Cut bool
	// InvalidInput means that Command holds the arguments of a call that did
	// not fit the tool, not a command.
	InvalidInput bool
	// IsTransfer means that Command describes a file transfer. Its entry is
	// OutcomePending until the copy starts, and OutcomeRunning from then on.
	IsTransfer bool
	// Shared means that the user opened the session and shared it with the agent.
	Shared bool
	// IsInput means that Command describes what was to be typed into a command that
	// ran. Then OutcomeCompleted means that it was typed (issue #21).
	IsInput bool
	// IsQuery means that Command is a query of a database, and DatabaseName the name of its
	// connection. HostID and HostName are then the server it goes through, if any.
	IsQuery      bool
	DatabaseName string
}

// Result is how an attempt ended.
//
//	audit.Result{Decision: "approved", Outcome: audit.OutcomeCompleted, ExitCode: &code}
type Result struct {
	Decision Decision
	Outcome  Outcome
	// ExitCode is nil unless the end of the command was seen.
	ExitCode *int
}

// Entry is one command in the record.
//
//	for _, entry := range page.Entries { show(entry.HostName, entry.Command) }
type Entry struct {
	ID EntryID
	At time.Time
	Attempt
	Result
}

// Query says which entries to list.
//
//	older := audit.Query{HostID: saved.ID, Before: page.Entries[len(page.Entries)-1].ID}
type Query struct {
	// HostID is empty for the entries of every host.
	HostID host.ID
	// Before is 0 for the newest entries.
	Before EntryID
}

// Page is a stretch of the record, newest first.
//
//	if page.More { offerOlderEntries() }
type Page struct {
	Entries []Entry
	More    bool
}

// RecordedHost is a host that has entries, by its latest recorded name.
//
//	for _, recorded := range hosts { offerFilter(recorded.ID, recorded.Name) }
type RecordedHost struct {
	ID   host.ID `json:"id"`
	Name string  `json:"name"`
}

// InvalidSessionID is recorded in place of a session ID that names no live
// session of the client that sent it: the agent chooses those bytes.
const InvalidSessionID = "invalid"
