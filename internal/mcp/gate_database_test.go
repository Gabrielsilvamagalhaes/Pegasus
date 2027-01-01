package mcp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const storefrontID database.ID = "storefront-id"

const countOrders = "SELECT COUNT(*) FROM orders"

// FakeDatabases has one connection, storefront. Change ends the calls that follow it.
type FakeDatabases struct {
	IsAutomatic bool
	AccessErr   error
	ReadErr     error
	Result      mysql.Result
	Hang        bool
	Ran         []mysql.Query
	change      context.CancelCauseFunc
}

func (f *FakeDatabases) AllowedConnections(context.Context) ([]database.Connection, error) {
	return []database.Connection{{ID: storefrontID, Details: database.Details{
		Name: "storefront", Engine: database.MySQL, Address: "10.0.0.5", User: "app", Database: "shop",
	}}}, nil
}

func (f *FakeDatabases) ListTables(_ context.Context, id database.ID, name string) (DatabaseTables, error) {
	if id != storefrontID {
		return DatabaseTables{}, database.ErrNotFound
	}
	if name == "" {
		return DatabaseTables{Databases: []string{"shop"}}, nil
	}
	return DatabaseTables{Database: name, Tables: []mysql.TableSummary{{Name: "orders", Rows: 7}, {Name: "paid", IsView: true, Rows: -1}}}, nil
}

func (f *FakeDatabases) DescribeTable(context.Context, database.ID, mysql.TableRef) (mysql.Table, error) {
	target := mysql.Reference{Table: mysql.TableRef{Database: "shop", Name: "customers"}, Column: "id"}
	return mysql.Table{
		Columns: []mysql.Column{{Name: "customer_id", Type: "int", PointsTo: &target, Default: "hidden"}},
		Indexes: []mysql.Index{{Name: "PRIMARY", Columns: []string{"id"}, IsUnique: true}},
	}, nil
}

func (f *FakeDatabases) Follow(ctx context.Context, _ database.ID) (context.Context, func()) {
	ctx, f.change = context.WithCancelCause(ctx)
	return ctx, func() { f.change(nil) }
}

func (f *FakeDatabases) Access(_ context.Context, id database.ID, name string) (DatabaseAccess, error) {
	if id != storefrontID {
		return DatabaseAccess{}, database.ErrNotFound
	}
	target := approval.DatabaseTarget{ID: id, Name: "storefront", Place: "db-primary", Database: name, User: "app"}
	return DatabaseAccess{Target: target, HostID: "db-primary-id", IsAutomatic: f.IsAutomatic}, f.AccessErr
}

func (f *FakeDatabases) ReadRows(ctx context.Context, _ database.ID, query mysql.Query) (mysql.Result, error) {
	f.Ran = append(f.Ran, query)
	if f.Hang {
		<-ctx.Done()
		return mysql.Result{}, &mysql.Failure{Kind: mysql.Stopped}
	}
	return f.Result, f.ReadErr
}

func (f *FakeDatabases) NameDatabase(_ context.Context, id database.ID) RecordedDatabase {
	if id != storefrontID {
		return RecordedDatabase{}
	}
	return RecordedDatabase{Name: "storefront", HostID: "db-primary-id", HostName: "db-primary"}
}

// FakeChatTabs has the user talk to every agent in Tab.
type FakeChatTabs struct{ Tab session.ID }

func (f FakeChatTabs) ChatTab(session.OwnerID) session.ID { return f.Tab }

type queryDesk struct {
	*FakeDatabases
	queue   *approval.Queue
	journal *audit.Repository
	panic   *PanicGate
	agent   *mcpsdk.ClientSession
}

func newQueryDesk(t *testing.T) *queryDesk {
	t.Helper()
	desk := &queryDesk{queue: approval.NewQueue(), journal: openAuditJournal(t), FakeDatabases: &FakeDatabases{
		Result: mysql.Result{Columns: []mysql.ResultColumn{{Name: "id"}, {Name: "name"}}, Rows: [][]mysql.Cell{
			{{Text: "1"}, {Text: "Ana"}}, {{Text: "2"}, {IsNull: true}},
		}},
	}}
	t.Cleanup(desk.queue.Close)
	desk.panic = NewPanicGate(t.Context(), &FakeBlockStore{}, desk.queue)
	t.Cleanup(desk.panic.Close)
	desk.agent = serve(t, Setup{
		Tools: []Tool{
			NewListDatabasesTool(desk), NewListTablesTool(desk), NewDescribeTableTool(desk), NewQueryDatabaseTool(desk),
		},
		Gates: []Gate{
			NewDatabaseAuditGate(desk.journal, desk), desk.panic, NewDatabaseGate(desk, desk.queue, FakeChatTabs{Tab: "chat-tab"}),
		},
	}).connect(t)
	return desk
}

// query calls the tool, and hands every request to answer, which may be nil.
func (d *queryDesk) query(t *testing.T, text string, answer func(approval.Pending)) *mcpsdk.CallToolResult {
	t.Helper()
	if answer != nil {
		d.queue.OnAsked(func(pending approval.Pending) { go answer(pending) })
	}
	return d.call(t, QueryDatabaseName, QueryDatabaseInput{ConnectionID: storefrontID, Database: "shop", Query: text})
}

func (d *queryDesk) call(t *testing.T, tool ToolName, input ToolInput) *mcpsdk.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	result, err := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
	if err != nil {
		t.Fatalf("CallTool(%s) error = %v", tool, err)
	}
	return result
}

func (d *queryDesk) recorded(t *testing.T) audit.Entry {
	t.Helper()
	page, err := d.journal.List(t.Context(), audit.Query{})
	if err != nil || len(page.Entries) != 1 {
		t.Fatalf("List() = %+v, %v; want one entry", page, err)
	}
	return page.Entries[0]
}

func TestAQueryRunsOnceTheUserApprovedIt(t *testing.T) {
	desk := newQueryDesk(t)
	asked := make(chan approval.Pending, 1)
	result := desk.query(t, countOrders, func(pending approval.Pending) {
		asked <- pending
		_ = desk.queue.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	})
	pending := receive(t, asked)
	want := approval.DatabaseTarget{ID: storefrontID, Name: "storefront", Place: "db-primary", Database: "shop", User: "app"}
	if pending.Kind != approval.DatabaseKind || pending.Text != countOrders || pending.Database != want ||
		pending.SessionID != "" || pending.ShownIn != "chat-tab" || pending.NoAlways == nil {
		t.Errorf("the user was asked %+v", pending)
	}
	if got := received(t, result); result.IsError || !strings.Contains(got, `"rows":[["1","Ana"],["2",null]]`) || !strings.Contains(got, `"row_count":2`) {
		t.Errorf("the agent reads %s", got)
	}
	entry := desk.recorded(t)
	if entry.Command != countOrders || !entry.IsQuery || entry.DatabaseName != "storefront" || entry.HostName != "db-primary" ||
		entry.Decision != audit.Decision(ApprovedByUser) || entry.Outcome != audit.OutcomeCompleted {
		t.Errorf("the audit has %+v", entry)
	}
}

func TestAQueryInAutoModeAsksNobody(t *testing.T) {
	desk := newQueryDesk(t)
	desk.IsAutomatic = true
	result := desk.query(t, countOrders, func(pending approval.Pending) { t.Errorf("the user was asked %+v", pending) })
	if result.IsError || len(desk.Ran) != 1 || desk.recorded(t).Decision != audit.Decision(AllowedByPolicy) {
		t.Errorf("the agent reads %s", received(t, result))
	}
}

func TestADeniedQueryDoesNotRun(t *testing.T) {
	desk := newQueryDesk(t)
	result := desk.query(t, countOrders, func(pending approval.Pending) {
		_ = desk.queue.Answer(pending.ID, approval.Decision{Verdict: approval.Denied, Message: "ask the replica"})
	})
	got, entry := received(t, result), desk.recorded(t)
	if len(desk.Ran) != 0 || !strings.Contains(got, `"status":"denied"`) || !strings.Contains(got, "ask the replica") {
		t.Errorf("%d queries ran and the agent reads %s", len(desk.Ran), got)
	}
	if entry.Decision != audit.Decision(DeniedByUser) || entry.Outcome != audit.OutcomeNotRun {
		t.Errorf("the audit has %+v", entry)
	}
}

func TestOnlyReadingIsAskedAbout(t *testing.T) {
	cases := map[string]string{
		"DELETE FROM orders":              databaseReadOnlyText,
		"SELECT 1; DROP TABLE orders":     databaseSeveralText,
		"SELECT LOAD_FILE('/etc/passwd')": databaseServerFileText,
		"  ":                              databaseEmptyText,
		"SELECT '" + strings.Repeat("a", MaxQueryBytes) + "'": "Nothing was read: the query has 8201 bytes, expected at most 8192.",
	}
	for text, want := range cases {
		desk := newQueryDesk(t)
		desk.IsAutomatic = true
		result := desk.query(t, text, func(pending approval.Pending) { t.Errorf("the user was asked %q", pending.Text) })
		if got := failureText(t, result); got != want || len(desk.Ran) != 0 {
			t.Errorf("%.40q: %d queries ran and the agent reads %q, want %q", text, len(desk.Ran), got, want)
		}
		if outcome := desk.recorded(t).Outcome; outcome != audit.OutcomeNotRun {
			t.Errorf("%.40q: outcome = %q", text, outcome)
		}
	}
}

func TestAChangedConnectionEndsItsRequest(t *testing.T) {
	desk := newQueryDesk(t)
	result := desk.query(t, countOrders, func(approval.Pending) { desk.change(ErrDatabaseAccessChanged) })
	if got := failureText(t, result); got != databaseChangedText || len(desk.Ran) != 0 || len(desk.queue.Pending()) != 0 {
		t.Errorf("the agent reads %q", got)
	}
}

func TestTheBlockStopsAQueryThatRuns(t *testing.T) {
	desk := newQueryDesk(t)
	desk.IsAutomatic, desk.Hang = true, true
	time.AfterFunc(50*time.Millisecond, func() { _ = desk.panic.Block(context.Background()) })
	if got := failureText(t, desk.query(t, countOrders, nil)); got != AgentBlockedText {
		t.Errorf("the agent reads %q", got)
	}
	if outcome := desk.recorded(t).Outcome; outcome != audit.OutcomeUnknown {
		t.Errorf("outcome = %q, want unknown", outcome)
	}
}

func TestTheAgentReadsWhyNothingCameBack(t *testing.T) {
	cases := map[string]struct {
		err  error
		want string
	}{
		"no password":   {ErrDatabasePasswordNeeded, databasePasswordText},
		"no access":     {database.ErrNotFound, databaseUnknownText},
		"login":         {&mysql.Failure{Kind: mysql.LoginRefused, Params: map[string]string{"message": "user app@10.0.0.5"}}, databaseLoginText},
		"another error": {errors.New("dial 10.0.0.5"), databaseUnreachable},
		"what MySQL says": {
			&mysql.Failure{Kind: mysql.Refused, Params: map[string]string{"message": "Unknown column 'x'"}},
			"Nothing was read. MySQL says: Unknown column 'x'",
		},
	}
	for name, test := range cases {
		desk := newQueryDesk(t)
		desk.IsAutomatic, desk.ReadErr = true, test.err
		if got := failureText(t, desk.query(t, countOrders, nil)); got != test.want {
			t.Errorf("%s: the agent reads %q, want %q", name, got, test.want)
		}
	}
}

func TestTheAgentLearnsWhatADatabaseIsMadeOf(t *testing.T) {
	desk := newQueryDesk(t)
	listed := received(t, desk.call(t, ListDatabasesName, ListDatabasesInput{}))
	if !strings.Contains(listed, "storefront") || strings.Contains(listed, "10.0.0.5") || strings.Contains(listed, "app") {
		t.Errorf("list_databases = %s, want the name without the login", listed)
	}
	tables := received(t, desk.call(t, ListTablesName, ListTablesInput{ConnectionID: storefrontID, Database: "shop"}))
	if !strings.Contains(tables, `{"estimated_rows":7,"is_view":false,"name":"orders"},{"is_view":true,"name":"paid"}`) {
		t.Errorf("list_tables = %s", tables)
	}
	if choose := received(t, desk.call(t, ListTablesName, ListTablesInput{ConnectionID: storefrontID})); !strings.Contains(choose, chooseDatabaseNotice) {
		t.Errorf("list_tables = %s, want the databases", choose)
	}
	table := received(t, desk.call(t, DescribeTableName, DescribeTableInput{ConnectionID: storefrontID, Table: "orders"}))
	if !strings.Contains(table, `"points_to":"shop.customers.id"`) || strings.Contains(table, "hidden") {
		t.Errorf("describe_table = %s", table)
	}
	if got := failureText(t, desk.call(t, ListTablesName, ListTablesInput{ConnectionID: "other"})); got != databaseUnknownText {
		t.Errorf("list_tables of another connection = %q", got)
	}
}
