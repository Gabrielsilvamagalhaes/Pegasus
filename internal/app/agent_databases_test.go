package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// ReadAll answers with one row, or hangs until Stop when Reading is set.
func (f *FakeDatabaseClient) ReadAll(ctx context.Context, tab mysql.TabID, query mysql.Query) (mysql.Result, error) {
	f.Read = append(f.Read, query)
	if f.Reading != nil {
		close(f.Reading)
		<-ctx.Done()
		return mysql.Result{}, &mysql.Failure{Kind: mysql.Stopped}
	}
	return mysql.Result{Rows: [][]mysql.Cell{{{Text: string(tab)}}}}, f.Err
}

// FakeDatabaseServers has one server, db-primary, at Level.
type FakeDatabaseServers struct{ Level policy.Level }

func (f *FakeDatabaseServers) List(context.Context) ([]host.Host, error) {
	return []host.Host{{ID: "h", Details: host.Details{Name: "db-primary"}}}, nil
}

func (f *FakeDatabaseServers) AgentPolicy(context.Context, host.ID) (policy.Policy, error) {
	if f.Level == "" {
		return policy.Policy{}, host.ErrNotFound
	}
	return policy.Policy{Level: f.Level}, nil
}

type agentDatabaseDesk struct {
	*databaseDesk
	agents  *agentDatabases
	servers *FakeDatabaseServers
}

// newAgentDatabaseDesk has the connection of a databaseDesk, with its password saved.
func newAgentDatabaseDesk(t *testing.T) *agentDatabaseDesk {
	t.Helper()
	desk := &agentDatabaseDesk{databaseDesk: newDatabaseDesk(t), servers: &FakeDatabaseServers{}}
	desk.agents = newAgentDatabases(desk.DatabaseService, desk.servers)
	if err := desk.passwords.Save(t.Context(), desk.saved.ID, vault.Secret("s3cret")); err != nil {
		t.Fatal(err)
	}
	return desk
}

func (d *agentDatabaseDesk) change(t *testing.T, edit func(*database.Details)) {
	t.Helper()
	details := reportsDatabase()
	edit(&details)
	if _, err := d.SaveDatabaseConnection(t.Context(), d.saved.ID, details, true); err != nil {
		t.Fatal(err)
	}
}

func (d *agentDatabaseDesk) letAgentsIn(t *testing.T) {
	t.Helper()
	d.change(t, func(details *database.Details) { details.AgentAllowed = true })
}

func TestAgentsGetOnlyTheConnectionsTheyMayUse(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	listed, err := desk.agents.AllowedConnections(t.Context())
	if err != nil || len(listed) != 0 {
		t.Errorf("AllowedConnections() = %+v, %v; want none", listed, err)
	}
	if _, err := desk.agents.ListTables(t.Context(), desk.saved.ID, "shop"); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("ListTables() error = %v, want ErrNotFound", err)
	}
	if _, err := desk.agents.ReadRows(t.Context(), desk.saved.ID, mysql.Query{}); !errors.Is(err, database.ErrNotFound) {
		t.Errorf("ReadRows() error = %v, want ErrNotFound", err)
	}
	desk.letAgentsIn(t)
	if listed, err := desk.agents.AllowedConnections(t.Context()); err != nil || len(listed) != 1 {
		t.Errorf("AllowedConnections() = %+v, %v; want the connection", listed, err)
	}
	if found, err := desk.agents.ListTables(t.Context(), desk.saved.ID, "shop"); err != nil || len(found.Tables) != 1 {
		t.Errorf("ListTables() = %+v, %v", found, err)
	}
	if found, err := desk.agents.ListTables(t.Context(), desk.saved.ID, ""); err != nil || len(found.Databases) != 1 {
		t.Errorf("ListTables() = %+v, %v; want the databases", found, err)
	}
	if _, err := desk.agents.DescribeTable(t.Context(), desk.saved.ID, mysql.TableRef{Name: "a"}); !errors.Is(err, mcp.ErrDatabaseUnnamed) {
		t.Errorf("DescribeTable() error = %v, want ErrDatabaseUnnamed", err)
	}
}

func TestWhoIsAskedDependsOnTheConnection(t *testing.T) {
	throughServer := func(details *database.Details) { details.Reach, details.HostID = database.ThroughServer, "h" }
	cases := map[string]struct {
		edit  func(*database.Details)
		level policy.Level
		want  bool
	}{
		"a direct one asks":                    {func(*database.Details) {}, policy.Automatic, false},
		"a direct one the user opened up":      {func(d *database.Details) { d.AgentReadsFreely = true }, "", true},
		"a server that asks":                   {throughServer, policy.Allowlist, false},
		"a server in auto mode":                {throughServer, policy.Automatic, true},
		"a server whose policy cannot be read": {throughServer, "", false},
	}
	for name, test := range cases {
		desk := newAgentDatabaseDesk(t)
		desk.servers.Level = test.level
		saved := desk.saved
		test.edit(&saved.Details)
		if got := desk.agents.isAutomatic(t.Context(), saved); got != test.want {
			t.Errorf("%s: isAutomatic() = %t, want %t", name, got, test.want)
		}
	}
}

func TestTheUserIsToldWhereAQueryRuns(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	desk.letAgentsIn(t)
	access, err := desk.agents.Access(t.Context(), desk.saved.ID, "shop")
	target := access.Target
	if err != nil || target.Name != "reports" || target.Place != "mysql.example.com" || target.Database != "shop" || target.User != "app" {
		t.Errorf("Access() = %+v, %v", access, err)
	}
}

func TestAQueryOfAnAgentLeavesNothingBehind(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	desk.letAgentsIn(t)
	desk.connect(t)
	for range 2 {
		if _, err := desk.agents.ReadRows(t.Context(), desk.saved.ID, mysql.Query{Text: "SELECT 1"}); err != nil {
			t.Fatal(err)
		}
	}
	closed := desk.opener.Client.ClosedTabs
	if len(closed) != 2 || closed[0] == closed[1] {
		t.Errorf("closed tabs = %q, want one for each query", closed)
	}
	if _, err := desk.agents.links.own.client(desk.saved.ID); err == nil {
		t.Error("the agent opened a connection beside that of the user")
	}
}

func TestAnAgentConnectsWithTheSavedPasswordAlone(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	desk.letAgentsIn(t)
	desk.agents.links.idle = 20 * time.Millisecond
	if _, err := desk.agents.Access(t.Context(), desk.saved.ID, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := desk.open.client(desk.saved.ID); err == nil {
		t.Error("the connection shows as one of the user")
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		if _, err := desk.agents.links.own.client(desk.saved.ID); err != nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the connection nobody uses is still open")
		}
	}
	if err := desk.passwords.Forget(t.Context(), desk.saved.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := desk.agents.Access(t.Context(), desk.saved.ID, ""); !errors.Is(err, mcp.ErrDatabasePasswordNeeded) {
		t.Errorf("Access() error = %v, want ErrDatabasePasswordNeeded", err)
	}
}

func TestAQueryEndsInMySQLWithItsCall(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	desk.letAgentsIn(t)
	desk.opener.Client.Reading = make(chan struct{})
	ctx, leave := context.WithCancel(t.Context())
	go func() {
		<-desk.opener.Client.Reading
		leave()
	}()
	_, err := desk.agents.ReadRows(ctx, desk.saved.ID, mysql.Query{Text: "SELECT SLEEP(100)"})
	if err == nil || len(desk.opener.Client.Stopped) != 1 {
		t.Errorf("ReadRows() error = %v after %d stops, want the query to end", err, len(desk.opener.Client.Stopped))
	}
}

func TestAChangeOfTheConnectionEndsTheCallsOfAgents(t *testing.T) {
	desk := newAgentDatabaseDesk(t)
	desk.letAgentsIn(t)
	ctx, stop := desk.agents.Follow(t.Context(), desk.saved.ID)
	defer stop()
	other, stopOther := desk.agents.Follow(t.Context(), "other")
	defer stopOther()
	desk.change(t, func(*database.Details) {})
	if cause := context.Cause(ctx); !errors.Is(cause, mcp.ErrDatabaseAccessChanged) {
		t.Errorf("cause = %v, want ErrDatabaseAccessChanged", cause)
	}
	if other.Err() != nil {
		t.Error("the call on another connection ended too")
	}
	if _, err := desk.agents.Access(ctx, desk.saved.ID, ""); err == nil {
		t.Error("Access() works after the user turned it off")
	}
}
