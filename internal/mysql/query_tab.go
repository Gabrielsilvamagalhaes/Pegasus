package mysql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

// errDiscarded makes database/sql close a connection for good.
var errDiscarded = driver.ErrBadConn

// stopLimit is how long the server gets to end a query before the connection is cut.
const stopLimit = 5 * time.Second

// TabID names a tab of the user that runs queries.
//
//	var tab mysql.TabID = "query-1"
type TabID string

// queryTab is the connection of one tab. It is opened by the first query, and again
// after it was lost.
type queryTab struct {
	pool *sql.DB
	// running is held while a query runs. It guards the fields up to mutex.
	running    sync.Mutex
	connection *sql.Conn
	// mode is what restrict set, and empty on a new connection.
	mode string

	mutex sync.Mutex
	// serverID names the connection to the server, and cancel cuts it. They are zero
	// while nothing runs.
	serverID  uint64
	cancel    context.CancelFunc
	isStopped atomic.Bool
	isDropped atomic.Bool
}

func (c *Client) tab(id TabID) *queryTab {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.tabs[id] == nil {
		c.tabs[id] = &queryTab{pool: c.pool}
	}
	return c.tabs[id]
}

func (t *queryTab) begin(ctx context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancel(ctx)
	t.mutex.Lock()
	defer t.mutex.Unlock()
	t.cancel = cancel
	t.isStopped.Store(false)
	return ctx, func() {
		cancel()
		t.mutex.Lock()
		t.cancel, t.serverID = nil, 0
		t.mutex.Unlock()
		if t.isDropped.Load() {
			t.disconnect()
		}
	}
}

// connect opens the connection if there is none.
func (t *queryTab) connect(ctx context.Context, database string) error {
	if t.connection != nil {
		return nil
	}
	connection, err := t.pool.Conn(ctx)
	if err != nil {
		return err
	}
	t.connection, t.mode = connection, ""
	if database == "" {
		return nil
	}
	if _, err := connection.ExecContext(ctx, "USE "+sqltext.QuoteName(database)); err != nil {
		t.disconnect()
		return err
	}
	return nil
}

// restrict makes the server itself refuse writes, or take them again.
func (t *queryTab) restrict(ctx context.Context, isReadOnly bool) error {
	mode := "READ WRITE"
	if isReadOnly {
		mode = "READ ONLY"
	}
	if t.mode == mode {
		return nil
	}
	_, err := t.connection.ExecContext(ctx, "SET SESSION TRANSACTION "+mode)
	if err == nil {
		t.mode = mode
	}
	return err
}

// read splits the query, by the rule about strings that its connection has now.
func (t *queryTab) read(ctx context.Context, query Query) ([]sqltext.Statement, error) {
	backslashes, err := backslashesOf(ctx, t.connection)
	if err != nil {
		return nil, err
	}
	var serverID uint64
	if err := t.connection.QueryRowContext(ctx, `SELECT CONNECTION_ID()`).Scan(&serverID); err != nil {
		return nil, err
	}
	t.mutex.Lock()
	t.serverID = serverID
	t.mutex.Unlock()
	statements := sqltext.Split(query.Text, backslashes)
	if len(statements) == 0 {
		return nil, &Failure{Kind: EmptyQuery}
	}
	if query.OnlyLast {
		statements = statements[len(statements)-1:]
	}
	return statements, nil
}

// stop asks the server to end the query. A connection that does not hear of it is cut.
func (t *queryTab) stop(ctx context.Context) {
	t.mutex.Lock()
	cancel := t.cancel
	t.mutex.Unlock()
	if cancel == nil {
		return
	}
	t.isStopped.Store(true)
	if !t.kill(ctx) {
		cancel()
	}
}

// kill ends what the server does for this tab, and leaves the connection open.
func (t *queryTab) kill(ctx context.Context) bool {
	t.mutex.Lock()
	defer t.mutex.Unlock()
	if t.serverID == 0 {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, stopLimit)
	defer cancel()
	_, err := t.pool.ExecContext(ctx, "KILL QUERY ?", t.serverID)
	if err != nil {
		slog.Warn("database_query_not_killed", "error", err.Error())
	}
	return err == nil
}

// explain turns err into a Failure, and forgets a connection that is gone.
func (t *queryTab) explain(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	// The end of ctx can be what went wrong.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopLimit)
	defer cancel()
	if t.connection != nil && t.connection.PingContext(ctx) != nil {
		t.disconnect()
	}
	if t.isStopped.Load() && !isKind(failureOf(err), Stopped) {
		return &Failure{Kind: Stopped, cause: err}
	}
	return failureOf(err)
}

func (t *queryTab) disconnect() {
	if t.connection == nil {
		return
	}
	// Given back to the pool, the connection would keep what the queries of this tab set.
	_ = t.connection.Raw(func(any) error { return errDiscarded })
	_ = t.connection.Close()
	t.connection = nil
}

// drop ends the connection for good, and does not wait for a query that runs.
func (t *queryTab) drop() {
	t.isDropped.Store(true)
	t.mutex.Lock()
	cancel := t.cancel
	t.mutex.Unlock()
	if cancel != nil {
		cancel()
	}
	if t.running.TryLock() {
		defer t.running.Unlock()
		t.disconnect()
	}
}
