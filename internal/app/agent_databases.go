package app

import (
	"cmp"
	"context"
	"crypto/rand"
	"errors"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// databaseServers is the part of host.Repository that tells of the servers connections go
// through.
type databaseServers interface {
	List(ctx context.Context) ([]host.Host, error)
	AgentPolicy(ctx context.Context, id host.ID) (policy.Policy, error)
}

// agentDatabases is what agents get of the connections of the user: those with "allow
// agent" alone, and only to read. It implements the interfaces of the database tools and
// gates in package mcp.
type agentDatabases struct {
	service *DatabaseService
	servers databaseServers
	links   *agentLinks

	mutex sync.Mutex
	// followed cancels the calls that a change of the connection ends.
	followed map[database.ID][]*followedCall
}

type followedCall struct{ end context.CancelCauseFunc }

func newAgentDatabases(service *DatabaseService, servers databaseServers) *agentDatabases {
	agents := &agentDatabases{
		service: service, servers: servers, links: newAgentLinks(service.open, agentLinkIdle),
		followed: map[database.ID][]*followedCall{},
	}
	service.agents = agents
	return agents
}

// AllowedConnections implements mcp.DatabaseLister.
func (a *agentDatabases) AllowedConnections(ctx context.Context) ([]database.Connection, error) {
	saved, err := a.service.connections.List(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(saved, func(one database.Connection) bool { return !one.AgentAllowed }), nil
}

// allowed hides a connection without access as if there were none.
func (a *agentDatabases) allowed(ctx context.Context, id database.ID) (database.Connection, error) {
	saved, err := a.service.connections.Get(ctx, id)
	if err == nil && !saved.AgentAllowed {
		return database.Connection{}, database.ErrNotFound
	}
	return saved, err
}

// Follow implements mcp.GuardedDatabases.
func (a *agentDatabases) Follow(ctx context.Context, id database.ID) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	call := &followedCall{end: cancel}
	a.mutex.Lock()
	a.followed[id] = append(a.followed[id], call)
	a.mutex.Unlock()
	return ctx, func() {
		cancel(nil)
		a.mutex.Lock()
		defer a.mutex.Unlock()
		a.followed[id] = slices.DeleteFunc(a.followed[id], func(other *followedCall) bool { return other == call })
		if len(a.followed[id]) == 0 {
			delete(a.followed, id)
		}
	}
}

// connectionChanged ends what agents do with a connection, and what they wait for. It comes
// after the change was saved, so that a later call finds the connection as it is now.
func (a *agentDatabases) connectionChanged(id database.ID) {
	a.mutex.Lock()
	calls := slices.Clone(a.followed[id])
	a.mutex.Unlock()
	for _, call := range calls {
		call.end(mcp.ErrDatabaseAccessChanged)
	}
	a.links.own.end(id)
}

// Access implements mcp.GuardedDatabases.
func (a *agentDatabases) Access(ctx context.Context, id database.ID, name string) (mcp.DatabaseAccess, error) {
	saved, err := a.allowed(ctx, id)
	if err != nil {
		return mcp.DatabaseAccess{}, err
	}
	_, release, err := a.client(ctx, saved)
	if err != nil {
		return mcp.DatabaseAccess{}, err
	}
	release()
	target := approval.DatabaseTarget{
		ID: id, Name: saved.Name, Place: saved.Address, Database: cmp.Or(name, saved.Database), User: saved.User,
	}
	if named := a.NameDatabase(ctx, id); named.HostName != "" {
		target.Place = named.HostName
	}
	return mcp.DatabaseAccess{Target: target, HostID: saved.HostID, IsAutomatic: a.isAutomatic(ctx, saved)}, nil
}

// isAutomatic is false when the policy of the server cannot be read: the user is asked.
func (a *agentDatabases) isAutomatic(ctx context.Context, saved database.Connection) bool {
	if saved.Reach == database.Directly {
		return saved.AgentReadsFreely
	}
	chosen, err := a.servers.AgentPolicy(ctx, saved.HostID)
	return err == nil && chosen.IsAutomatic()
}

// NameDatabase implements mcp.DatabaseNames.
func (a *agentDatabases) NameDatabase(ctx context.Context, id database.ID) mcp.RecordedDatabase {
	saved, err := a.service.connections.Get(ctx, id)
	if err != nil {
		return mcp.RecordedDatabase{}
	}
	named := mcp.RecordedDatabase{Name: saved.Name}
	servers, err := a.servers.List(ctx)
	index := slices.IndexFunc(servers, func(server host.Host) bool { return server.ID == saved.HostID })
	if err == nil && index >= 0 {
		named.HostID, named.HostName = saved.HostID, servers[index].Name
	}
	return named
}

// client opens the connection with the saved password where the user has it not open.
func (a *agentDatabases) client(ctx context.Context, saved database.Connection) (databaseClient, func(), error) {
	client, release, err := a.links.client(ctx, saved.ID, func(ctx context.Context) (databaseLink, error) {
		return a.service.openLink(ctx, saved, nil)
	})
	if cause := context.Cause(ctx); err != nil && errors.Is(cause, mcp.ErrDatabaseAccessChanged) {
		return nil, nil, cause
	}
	var coded *CodedError
	if errors.As(err, &coded) && coded.Code == codeDatabasePasswordNeeded {
		return nil, nil, mcp.ErrDatabasePasswordNeeded
	}
	return client, release, err
}

// ListTables implements mcp.DatabaseCatalog.
func (a *agentDatabases) ListTables(ctx context.Context, id database.ID, name string) (mcp.DatabaseTables, error) {
	return withAgentDatabase(ctx, a, id, func(
		ctx context.Context, client databaseClient, saved database.Connection,
	) (mcp.DatabaseTables, error) {
		name = cmp.Or(name, saved.Database)
		if name == "" {
			names, err := client.Databases(ctx)
			return mcp.DatabaseTables{Databases: names}, err
		}
		tables, err := client.Tables(ctx, name)
		return mcp.DatabaseTables{Database: name, Tables: tables}, err
	})
}

// DescribeTable implements mcp.DatabaseCatalog.
func (a *agentDatabases) DescribeTable(ctx context.Context, id database.ID, ref mysql.TableRef) (mysql.Table, error) {
	return withAgentDatabase(ctx, a, id, func(
		ctx context.Context, client databaseClient, saved database.Connection,
	) (mysql.Table, error) {
		ref.Database = cmp.Or(ref.Database, saved.Database)
		if ref.Database == "" {
			return mysql.Table{}, mcp.ErrDatabaseUnnamed
		}
		return client.Table(ctx, ref)
	})
}

// withAgentDatabase calls work, which reads names alone, for at most databaseReadLimit.
func withAgentDatabase[T any](
	ctx context.Context, agents *agentDatabases, id database.ID,
	work func(ctx context.Context, client databaseClient, saved database.Connection) (T, error),
) (T, error) {
	var none T
	saved, err := agents.allowed(ctx, id)
	if err != nil {
		return none, err
	}
	client, release, err := agents.client(ctx, saved)
	if err != nil {
		return none, err
	}
	defer release()
	ctx, cancel := context.WithTimeout(ctx, databaseReadLimit)
	defer cancel()
	return work(ctx, client, saved)
}

// ReadRows implements mcp.DatabaseReader. Each query has a connection to MySQL of its own,
// so that it leaves nothing behind, neither for the user nor for another agent.
func (a *agentDatabases) ReadRows(ctx context.Context, id database.ID, query mysql.Query) (mysql.Result, error) {
	saved, err := a.allowed(ctx, id)
	if err != nil {
		return mysql.Result{}, err
	}
	client, release, err := a.client(ctx, saved)
	if err != nil {
		return mysql.Result{}, err
	}
	defer release()
	query.Database = cmp.Or(query.Database, saved.Database)
	result, err := readStoppably(ctx, client, query)
	if cause := context.Cause(ctx); errors.Is(cause, mcp.ErrDatabaseAccessChanged) {
		return mysql.Result{}, cause
	}
	return result, err
}

// readStoppably has MySQL end the query when ctx ends. Without that only the connection
// would be cut, and the server would go on working for nobody.
func readStoppably(ctx context.Context, client databaseClient, query mysql.Query) (mysql.Result, error) {
	tab := mysql.TabID("agent-" + rand.Text())
	defer client.CloseTab(tab)
	lasting := context.WithoutCancel(ctx)
	running, cut := context.WithCancel(lasting)
	defer cut()
	stopped := make(chan struct{})
	unwatch := context.AfterFunc(ctx, func() {
		defer close(stopped)
		client.Stop(lasting, tab)
		cut()
	})
	result, err := client.ReadAll(running, tab, query)
	if !unwatch() {
		<-stopped
		// SLEEP and the like end well when they are stopped.
		return mysql.Result{}, cmp.Or(err, ctx.Err())
	}
	return result, err
}
