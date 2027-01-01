package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/querybook"
)

// codeQueryBookStorage is translated under errors in locales/en/querybook.json, with the
// codes of package querybook.
const codeQueryBookStorage ErrorCode = "querybook.storage"

// queryHistory takes what ran. *querybook.History implements it.
type queryHistory interface {
	Remember(ctx context.Context, connection database.ID, run querybook.Run) error
}

// QueryBookService is the user's access to the queries they saved and to those that ran.
// An agent has none: there is no MCP counterpart.
//
//	service := NewQueryBookService(querybook.NewSaved(storage), querybook.NewHistory(storage, time.Now))
type QueryBookService struct {
	saved   *querybook.Saved
	history *querybook.History
}

// NewQueryBookService returns the service over the saved queries and the history.
//
//	application.NewService(deps.queryBook)
func NewQueryBookService(saved *querybook.Saved, history *querybook.History) *QueryBookService {
	return &QueryBookService{saved: saved, history: history}
}

// SavedQueries returns the queries of a connection and those of all connections, by name.
//
//	queries, err := service.SavedQueries(ctx, connection.ID)
func (q *QueryBookService) SavedQueries(ctx context.Context, connection database.ID) ([]querybook.SavedQuery, error) {
	return queryBookCoded(q.saved.List(ctx, connection))
}

// SaveQuery saves a new query when id is empty, or changes the one with that ID.
//
//	query, err := service.SaveQuery(ctx, connection.ID, "", details)
func (q *QueryBookService) SaveQuery(
	ctx context.Context, connection database.ID, id querybook.SavedID, details querybook.Details,
) (querybook.SavedQuery, error) {
	return queryBookCoded(q.saved.Save(ctx, connection, id, details))
}

// DeleteSavedQuery removes a saved query.
//
//	err := service.DeleteSavedQuery(ctx, query.ID)
func (q *QueryBookService) DeleteSavedQuery(ctx context.Context, id querybook.SavedID) error {
	return queryBookFailure(q.saved.Delete(ctx, id))
}

// QueryHistory returns what ran in a connection, the latest first.
//
//	runs, err := service.QueryHistory(ctx, connection.ID)
func (q *QueryBookService) QueryHistory(ctx context.Context, connection database.ID) ([]querybook.RememberedRun, error) {
	return queryBookCoded(q.history.List(ctx, connection))
}

// RemoveQueryRun takes one query out of the history.
//
//	err := service.RemoveQueryRun(ctx, connection.ID, run.ID)
func (q *QueryBookService) RemoveQueryRun(ctx context.Context, connection database.ID, id querybook.RunID) error {
	return queryBookFailure(q.history.Remove(ctx, connection, id))
}

// ForgetQueryHistory empties the history of a connection.
//
//	err := service.ForgetQueryHistory(ctx, connection.ID)
func (q *QueryBookService) ForgetQueryHistory(ctx context.Context, connection database.ID) error {
	return queryBookFailure(q.history.Forget(ctx, connection))
}

func queryBookCoded[T any](result T, err error) (T, error) { return result, queryBookFailure(err) }

// queryBookFailure keeps nil a nil error: codeError returns a pointer.
func queryBookFailure(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, func(error) ErrorCode { return codeQueryBookStorage })
}

// withHistory keeps what runs from now on.
func (d *DatabaseService) withHistory(history queryHistory) *DatabaseService {
	d.history = history
	return d
}

// rememberQuery keeps what was sent to the server, and not the next rows of a result. That
// it cannot is no reason to hide the result, so it only says so in the log.
func (d *DatabaseService) rememberQuery(
	ctx context.Context, id database.ID, query mysql.Query, result mysql.Result, failure error,
) {
	if d.history == nil || query.OnlyLast {
		return
	}
	run, wasSent := runOf(result, failure)
	if !wasSent {
		return
	}
	run.Database, run.Text = query.Database, query.Text
	// What ran did, even if the window that asked for it is gone.
	if err := d.history.Remember(context.WithoutCancel(ctx), id, run); err != nil {
		slog.Warn("database_query_not_remembered", "connection_id", id, "error", err.Error())
	}
}

// runOf says how a query ended, and whether it reached the server at all.
func runOf(result mysql.Result, failure error) (querybook.Run, bool) {
	if failure != nil {
		return failedRun(failure)
	}
	run := querybook.Run{Outcome: querybook.Changed, Amount: result.Changed, Milliseconds: result.Milliseconds}
	if len(result.Columns) > 0 {
		run.Outcome, run.Amount, run.HasMore = querybook.Read, int64(len(result.Rows)), result.HasMore
	}
	return run, true
}

func failedRun(err error) (querybook.Run, bool) {
	var failure *CodedError
	if !errors.As(err, &failure) {
		return querybook.Run{}, false
	}
	switch failure.Code {
	case "database." + ErrorCode(mysql.Stopped):
		return querybook.Run{Outcome: querybook.Stopped}, true
	case "database." + ErrorCode(mysql.Refused), "database." + ErrorCode(mysql.ConnectionLost):
		return querybook.Run{Outcome: querybook.Failed, Message: failure.Params["message"]}, true
	}
	return querybook.Run{}, false
}
