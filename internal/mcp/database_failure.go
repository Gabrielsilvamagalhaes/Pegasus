package mcp

import (
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
)

// Conditions of a DatabaseReader and a DatabaseCatalog beside those of the packages
// database and mysql, which are checked with errors.Is.
var (
	// ErrDatabasePasswordNeeded means that no password is saved for the connection.
	ErrDatabasePasswordNeeded = errors.New("no password is saved for the database connection")
	// ErrDatabaseAccessChanged means that the user changed the connection, or what agents
	// may do with it, while a call was on its way.
	ErrDatabaseAccessChanged = errors.New("the user changed the database connection")
	// ErrDatabaseUnnamed means that the connection is for no single database and the call
	// names none.
	ErrDatabaseUnnamed = errors.New("no database is named")
)

// databaseNotRead starts every text about a call that read nothing.
const databaseNotRead = "Nothing was read"

// What the agent reads instead of a result. None says where the database is or who logs in.
const (
	databaseUnknownText = databaseNotRead + ": there is no such connection, or the user does not allow the agent to use it. " +
		"Look at list_databases, or ask the user to turn on \"Allow agent\" for it in Databases."
	databasePasswordText = databaseNotRead + ": Pegasus has no saved password for this connection. " +
		"Ask the user to connect to it in Databases."
	databaseChangedText = databaseNotRead + ": the user changed this connection, or what the agent may do with it, meanwhile. " +
		"Look at list_databases again."
	databaseUnnamedText    = databaseNotRead + ": this connection is for no single database. Name one: list_tables lists them."
	databaseLoginText      = databaseNotRead + ": MySQL refused the login of this connection. Ask the user to look at it in Databases."
	databaseUnreachable    = databaseNotRead + ": Pegasus could not reach this database. Ask the user to connect to it in Databases."
	databaseEmptyText      = databaseNotRead + ": expected one SQL statement."
	databaseSeveralText    = databaseNotRead + ": expected one SQL statement alone. Send each in a call of its own."
	databaseReadOnlyText   = databaseNotRead + ": the agent can only read, with SELECT, SHOW, DESCRIBE, EXPLAIN, TABLE or VALUES. Do not work around it: give the user the statement instead."
	databaseServerFileText = databaseNotRead + ": the agent can read tables and no files of the server."
	databaseNoTableText    = databaseNotRead + ": there is no such table. Look at list_tables."
	databaseRefusedFormat  = databaseNotRead + ". MySQL says: %s"
	databaseTooLongFormat  = databaseNotRead + ": the query has %d bytes, expected at most %d."
	databaseStoppedText    = "The query was stopped, or its connection ended, before all rows were read. " +
		"Ask the user before you run it again."
	databaseUnrecordedText = databaseNotRead + ": Pegasus cannot write its audit log. Ask the user to check Pegasus."
	databaseQuittingText   = databaseNotRead + ": Pegasus is closing."
	databasePendingText    = databaseNotRead + " and the user was not asked: another request is waiting for the user. " +
		"Wait for that call to return."
	databaseAskedAgain = databaseNotRead + " and the user was not asked: a request was denied, left unanswered or cancelled " +
		"a moment ago. Wait up to %.0f seconds, and ask the user how to go on."
	databaseCancelledText = databaseNotRead + ": the call was cancelled."

	queryDeniedNotice = "The user denied this query and it did not run. Do not try it again or work around it. " +
		"Ask the user how to go on."
	queryExpiredNotice = "The user did not answer in time and the query did not run. Ask the user before trying again."
)

// databaseTexts are the failures of MySQL whose message is not for the agent, or says less.
var databaseTexts = map[mysql.FailureKind]string{
	mysql.LoginRefused: databaseLoginText, mysql.Unreachable: databaseUnreachable,
	mysql.NotEncrypted: databaseUnreachable, mysql.EmptyQuery: databaseEmptyText,
	mysql.SeveralStatements: databaseSeveralText, mysql.ReadOnly: databaseReadOnlyText,
	mysql.ServerFile: databaseServerFileText, mysql.NoTable: databaseNoTableText,
	mysql.Stopped: databaseStoppedText, mysql.ConnectionLost: databaseStoppedText, mysql.TooSlow: databaseStoppedText,
}

// databaseFailure says what went wrong. Only the kind is logged: the message of MySQL can
// quote the query.
func databaseFailure(client ClientID, err error) error {
	var failure *mysql.Failure
	switch {
	case readableError(err) != nil:
		return err
	case errors.Is(err, database.ErrNotFound):
		return &AgentError{Message: databaseUnknownText}
	case errors.Is(err, ErrDatabasePasswordNeeded):
		return &AgentError{Message: databasePasswordText}
	case errors.Is(err, ErrDatabaseAccessChanged):
		return &AgentError{Message: databaseChangedText}
	case errors.Is(err, ErrDatabaseUnnamed):
		return &AgentError{Message: databaseUnnamedText}
	case errors.As(err, &failure):
		slog.Info("agent_query_failed", "client_id", client, "kind", failure.Kind)
		return &AgentError{Message: mysqlFailureText(failure)}
	}
	slog.Warn("agent_database_unreachable", "client_id", client, "error", err.Error())
	return &AgentError{Message: databaseUnreachable}
}

func mysqlFailureText(failure *mysql.Failure) string {
	if text, isKnown := databaseTexts[failure.Kind]; isKnown {
		return text
	}
	return fmt.Sprintf(databaseRefusedFormat, failure.Params["message"])
}

func databaseApprovalFailure(err error) error {
	switch {
	case errors.Is(err, approval.ErrTooManyPending):
		return &AgentError{Message: databasePendingText}
	case errors.Is(err, approval.ErrAskedAgain):
		return &AgentError{Message: fmt.Sprintf(databaseAskedAgain, approval.RepeatCooldown.Seconds())}
	case errors.Is(err, approval.ErrClosed):
		return &AgentError{Message: databaseQuittingText}
	case errors.Is(err, ErrDatabaseAccessChanged):
		return &AgentError{Message: databaseChangedText}
	default:
		return &AgentError{Message: databaseCancelledText}
	}
}

func saysNotRead(err error) bool {
	visible := readableError(err)
	return visible != nil && strings.HasPrefix(visible.Message, databaseNotRead)
}
