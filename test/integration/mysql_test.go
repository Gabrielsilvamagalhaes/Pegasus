//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const shopScript = `
CREATE DATABASE shop;
CREATE TABLE shop.customers (id INT AUTO_INCREMENT PRIMARY KEY, name VARCHAR(120) NOT NULL);
CREATE TABLE shop.orders (
	id INT UNSIGNED AUTO_INCREMENT PRIMARY KEY, customer_id INT NOT NULL,
	status ENUM('pending','paid','shipped') NOT NULL DEFAULT 'pending', total DECIMAL(10,2) NOT NULL DEFAULT 0,
	weight FLOAT, details JSON, token VARBINARY(8), created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	twice DECIMAL(11,2) AS (total * 2), KEY orders_status (status, total),
	CONSTRAINT owner FOREIGN KEY (customer_id) REFERENCES shop.customers (id));
CREATE TABLE shop.import_log (line INT, message TEXT);
CREATE TABLE shop.numbers (n INT PRIMARY KEY);
CREATE VIEW shop.paid AS SELECT id FROM shop.orders WHERE status = 'paid';
INSERT INTO shop.customers (name) VALUES ('Ana'), ('Zoë');
INSERT INTO shop.orders (customer_id, status, total, weight, details, token, created_at) VALUES
	(1, 'paid', 10.50, 0.1, '{"gift": true}', 0x00FF, '2026-12-01 10:00:00'),
	(2, 'pending', 7, NULL, NULL, NULL, '2026-12-02 10:00:00');
SET SESSION cte_max_recursion_depth = 5000;
INSERT INTO shop.numbers WITH RECURSIVE c (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM c WHERE n < 2500) SELECT n FROM c;
INSERT INTO shop.import_log SELECT n, 'imported' FROM shop.numbers LIMIT 3`

var shopOrders = mysql.TableRef{Database: "shop", Name: "orders"}

// mysqlDesk is a client that reaches MySQL through SSH, as the application does.
type mysqlDesk struct {
	*mysql.Client
	settings mysql.Settings
	dial     mysql.DialFunc
}

func openMySQLDesk(t *testing.T) mysqlDesk {
	t.Helper()
	server := Start(t.Context(), t)
	database := StartMySQL(t.Context(), t, server)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	connection, err := dialer.Dial(t.Context(), server.Target(PasswordUser), TestPassword)
	check(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	desk := mysqlDesk{settings: database.Settings(), dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return connection.DialTCP(ctx, database.Endpoint)
	}}
	desk.Client = desk.open(t, desk.settings)
	desk.run(t, "setup", shopScript)
	return desk
}

func (d mysqlDesk) open(t *testing.T, settings mysql.Settings) *mysql.Client {
	t.Helper()
	client, err := mysql.Open(t.Context(), settings, d.dial)
	check(t, err)
	t.Cleanup(client.Close)
	return client
}

func (d mysqlDesk) run(t *testing.T, tab mysql.TabID, text string) mysql.Result {
	t.Helper()
	result, err := d.Run(t.Context(), tab, mysql.Query{Text: text, IsConfirmed: true})
	check(t, err)
	return result
}

func failureKind(err error) mysql.FailureKind {
	var failure *mysql.Failure
	if !errors.As(err, &failure) {
		return ""
	}
	return failure.Kind
}

// TestMySQL shares one server, which takes long to start. Each part leaves the tables of
// the others alone.
func TestMySQL(t *testing.T) {
	desk := openMySQLDesk(t)
	for _, part := range []struct {
		name string
		test func(*testing.T, mysqlDesk)
	}{
		// The later ones add tables.
		{"login", testMySQLLogin}, {"catalog", testMySQLCatalog}, {"structure", testMySQLStructure},
		{"rows", testMySQLRows}, {"csv", testMySQLFiles}, {"json", testMySQLJSONFiles}, {"changes", testMySQLChanges},
		{"conflicts", testMySQLConflicts}, {"queries", testMySQLQueries}, {"stop", testMySQLStop},
		{"read only", testMySQLReadOnly},
	} {
		t.Run(part.name, func(t *testing.T) { part.test(t, desk) })
	}
}

func testMySQLLogin(t *testing.T, desk mysqlDesk) {
	if desk.Server() != (mysql.Server{Product: "MySQL", Version: "8.4"}) {
		t.Errorf("Server() = %+v", desk.Server())
	}
	wrong := desk.settings
	wrong.Password = "wrong"
	if _, err := mysql.Open(t.Context(), wrong, desk.dial); failureKind(err) != mysql.LoginRefused {
		t.Errorf("Open() with a wrong password: %v", err)
	}
	missing := desk.settings
	missing.Database = "nothing"
	if _, err := mysql.Open(t.Context(), missing, desk.dial); failureKind(err) != mysql.Refused {
		t.Errorf("Open() with a missing database: %v", err)
	}
}

func testMySQLCatalog(t *testing.T, desk mysqlDesk) {
	databases, err := desk.Databases(t.Context())
	if err != nil || !reflect.DeepEqual(databases, []string{"shop"}) {
		t.Errorf("Databases() = %v, %v; want shop alone", databases, err)
	}
	tables, err := desk.Tables(t.Context(), "shop")
	check(t, err)
	names := []string{}
	for _, table := range tables {
		names = append(names, table.Name)
		if table.IsView != (table.Name == "paid") || (table.Rows == -1) != table.IsView {
			t.Errorf("table = %+v", table)
		}
	}
	if strings.Join(names, " ") != "customers import_log numbers orders paid" {
		t.Errorf("Tables() = %v", names)
	}
}

func testMySQLStructure(t *testing.T, desk mysqlDesk) {
	table, err := desk.Table(t.Context(), shopOrders)
	check(t, err)
	columns := map[string]mysql.Column{}
	for _, column := range table.Columns {
		columns[column.Name] = column
	}
	owner := &mysql.Reference{Table: mysql.TableRef{Database: "shop", Name: "customers"}, Column: "id"}
	if !reflect.DeepEqual(columns["customer_id"].PointsTo, owner) || !columns["id"].CountsUp || !columns["id"].IsPrimary {
		t.Errorf("columns = %+v", columns)
	}
	if !columns["twice"].IsGenerated || columns["created_at"].IsGenerated || columns["status"].Default != "pending" {
		t.Errorf("columns = %+v", columns)
	}
	wantIndex := mysql.Index{Name: "orders_status", Columns: []string{"status", "total"}}
	if len(table.Indexes) != 3 || table.Indexes[0].Name != "PRIMARY" || !reflect.DeepEqual(table.Indexes[1], wantIndex) &&
		!reflect.DeepEqual(table.Indexes[2], wantIndex) || !table.HasTransactions {
		t.Errorf("indexes = %+v", table.Indexes)
	}
	script, err := desk.CreateStatement(t.Context(), shopOrders)
	if err != nil || !strings.HasPrefix(script, "CREATE TABLE `orders`") {
		t.Errorf("CreateStatement() = %q, %v", script, err)
	}
	view, err := desk.CreateStatement(t.Context(), mysql.TableRef{Database: "shop", Name: "paid"})
	if err != nil || !strings.Contains(view, "VIEW") {
		t.Errorf("CreateStatement() of a view = %q, %v", view, err)
	}
	_, err = desk.Table(t.Context(), mysql.TableRef{Database: "shop", Name: "gone"})
	if failureKind(err) != mysql.NoTable {
		t.Errorf("Table() of a missing one: %v", err)
	}
}

func testMySQLRows(t *testing.T, desk mysqlDesk) {
	page, err := desk.Rows(t.Context(), shopOrders, mysql.Selection{Column: "status", Comparison: mysql.Is, Value: "paid"}, 0)
	check(t, err)
	want := []mysql.Cell{
		{Text: "1"}, {Text: "1"}, {Text: "paid"}, {Text: "10.50"}, {Text: "0.1"}, {Text: `{"gift": true}`},
		{Text: "0x00ff"}, {Text: "2026-12-01 10:00:00"}, {Text: "21.00"},
	}
	if len(page.Rows) != 1 || !reflect.DeepEqual(page.Rows[0], want) || page.HasMore {
		t.Errorf("Rows() = %+v, want %+v", page, want)
	}
	numbers := mysql.TableRef{Database: "shop", Name: "numbers"}
	last := mysql.Selection{SortBy: "n", Descending: true}
	page, err = desk.Rows(t.Context(), numbers, last, 100)
	if err != nil || len(page.Rows) != mysql.PageRows || !page.HasMore || page.Rows[0][0].Text != "2400" {
		t.Errorf("Rows() of the second page = %d rows, %v", len(page.Rows), err)
	}
	for total, selection := range map[int64]mysql.Selection{
		2500: {}, 500: {Column: "n", Comparison: mysql.MoreThan, Value: "2000"},
		1: {Column: "n", Comparison: mysql.Contains, Value: "1234"},
	} {
		if got, err := desk.Count(t.Context(), numbers, selection); err != nil || got != total {
			t.Errorf("Count(%+v) = %d, %v; want %d", selection, got, err, total)
		}
	}
}

func cells(name string, value mysql.Cell) []mysql.Value {
	return []mysql.Value{{Column: name, Cell: value}}
}

func (d mysqlDesk) newTable(t *testing.T, name string) mysql.TableRef {
	t.Helper()
	d.run(t, "setup", "CREATE TABLE shop."+name+" LIKE shop.orders; INSERT INTO shop."+name+
		" (customer_id, status, total, weight, details, token) SELECT customer_id, status, total, weight, details, token FROM shop.orders")
	return mysql.TableRef{Database: "shop", Name: name}
}

func (d mysqlDesk) value(t *testing.T, query string) string {
	t.Helper()
	result := d.run(t, "look", query)
	if len(result.Rows) != 1 {
		t.Fatalf("%s gave %d rows, want 1", query, len(result.Rows))
	}
	return result.Rows[0][0].Text
}

func testMySQLChanges(t *testing.T, desk mysqlDesk) {
	table := desk.newTable(t, "changed")
	first, second := cells("id", mysql.Cell{Text: "1"}), cells("id", mysql.Cell{Text: "2"})
	changes := []mysql.Change{
		{
			Kind: mysql.UpdateRow, Key: first,
			Before: []mysql.Value{
				{Column: "weight", Cell: mysql.Cell{Text: "0.1"}}, {Column: "token", Cell: mysql.Cell{Text: "0x00ff"}},
				{Column: "details", Cell: mysql.Cell{Text: `{"gift": true}`}},
			},
			After: []mysql.Value{
				{Column: "weight", Cell: mysql.Cell{IsNull: true}}, {Column: "token", Cell: mysql.Cell{Text: "0x01"}},
				{Column: "details", Cell: mysql.Cell{Text: `{"path": "C:\\a"}`}},
			},
		},
		{Kind: mysql.DeleteRow, Key: second},
		{Kind: mysql.InsertRow, After: cells("customer_id", mysql.Cell{Text: "2"})},
	}
	statements, err := desk.Preview(t.Context(), table, changes)
	if err != nil || len(statements) != 3 || statements[1] != "DELETE FROM `shop`.`changed` WHERE `id` = 2" {
		t.Errorf("Preview() = %q, %v", statements, err)
	}
	check(t, desk.Apply(t.Context(), table, changes))
	got := desk.value(t, `SELECT CONCAT_WS('|', COUNT(*), MAX(id) > 2, MAX(HEX(token)), MAX(details->>'$.path')) FROM shop.changed`)
	if got != `2|1|01|C:\a` {
		t.Errorf("after Apply() the table holds %q", got)
	}
}

func testMySQLConflicts(t *testing.T, desk mysqlDesk) {
	table := desk.newTable(t, "contested")
	first, second := cells("id", mysql.Cell{Text: "1"}), cells("id", mysql.Cell{Text: "2"})
	good := mysql.Change{
		Kind: mysql.UpdateRow, Key: second, Before: cells("total", mysql.Cell{Text: "7.00"}),
		After: cells("total", mysql.Cell{Text: "8.00"}),
	}
	stale := func(column, before, after string) mysql.Change {
		return mysql.Change{
			Kind: mysql.UpdateRow, Key: first, Before: cells(column, mysql.Cell{Text: before}),
			After: cells(column, mysql.Cell{Text: after}),
		}
	}
	cases := map[string]struct {
		change mysql.Change
		want   mysql.FailureKind
	}{
		"a changed value":     {stale("total", "10.40", "1"), mysql.RowChanged},
		"a changed float":     {stale("weight", "0.2", "1"), mysql.RowChanged},
		"another case":        {stale("status", "PAID", "shipped"), mysql.RowChanged},
		"a row that is gone":  {mysql.Change{Kind: mysql.DeleteRow, Key: cells("id", mysql.Cell{Text: "99"})}, mysql.RowChanged},
		"a value MySQL takes": {stale("status", "paid", "lost"), mysql.Refused},
	}
	for name, one := range cases {
		if err := desk.Apply(t.Context(), table, []mysql.Change{good, one.change}); failureKind(err) != one.want {
			t.Errorf("%s: Apply() error = %v, want %s", name, err, one.want)
		}
	}
	if got := desk.value(t, "SELECT GROUP_CONCAT(total ORDER BY id) FROM shop.contested"); got != "10.50,7.00" {
		t.Errorf("a refused Apply() left %q", got)
	}
}

func testMySQLQueries(t *testing.T, desk mysqlDesk) {
	big := mysql.Query{Text: "SELECT a.n FROM numbers a JOIN numbers b", Database: "shop"}
	result, err := desk.Run(t.Context(), "big", big)
	if err != nil || len(result.Rows) != mysql.ResultRows || !result.HasMore || !result.CanRepeat {
		t.Fatalf("Run() = %d rows, more %t, %v", len(result.Rows), result.HasMore, err)
	}
	big.Limit, big.OnlyLast = 2*mysql.ResultRows, true
	if result, err = desk.Run(t.Context(), "big", big); err != nil || len(result.Rows) != big.Limit {
		t.Errorf("Run() for more = %d rows, %v", len(result.Rows), err)
	}
	desk.run(t, "kept", "SET @a = 41; BEGIN")
	if got := desk.run(t, "kept", "SELECT 1; SELECT @a + 1"); got.Rows[0][0].Text != "42" || got.Statements != 2 {
		t.Errorf("a tab did not keep its connection: %+v", got)
	}
	table := desk.newTable(t, "swept")
	if got := desk.run(t, "kept", "UPDATE shop.swept SET total = 1"); got.Changed != 2 || len(got.Columns) != 0 {
		t.Errorf("Run() of an UPDATE = %+v", got)
	}
	_, err = desk.Run(t.Context(), "sweep", mysql.Query{Text: "DELETE FROM swept", Database: "shop"})
	var failure *mysql.Failure
	want := map[string]string{"verb": "DELETE", "table": "swept", "rows": "2"}
	if !errors.As(err, &failure) || failure.Kind != mysql.EveryRow || !reflect.DeepEqual(failure.Params, want) {
		t.Errorf("Run() of a DELETE without WHERE: %v", err)
	}
	if total, err := desk.Count(t.Context(), table, mysql.Selection{}); err != nil || total != 2 {
		t.Errorf("the table has %d rows, %v; want 2", total, err)
	}
	_, err = desk.Run(t.Context(), "sweep", mysql.Query{Text: "SELECT 1; SELECT * FROM shop.gone; SELECT 2"})
	if !errors.As(err, &failure) || failure.Params["code"] != "1146" || failure.Params["statement"] != "2" {
		t.Errorf("Run() of a missing table: %v", err)
	}
}

func testMySQLStop(t *testing.T, desk mysqlDesk) {
	desk.run(t, "slow", "SET @kept = 7")
	ended := make(chan error, 1)
	go func() {
		_, err := desk.Run(context.Background(), "slow", mysql.Query{Text: "SELECT COUNT(*) FROM shop.numbers a JOIN shop.numbers b JOIN shop.numbers c WHERE a.n + b.n + c.n = 1"})
		ended <- err
	}()
	check(t, WaitFor(t.Context(), "the slow query to start", func(ctx context.Context) error {
		running, err := desk.Run(ctx, "look", mysql.Query{Text: "SELECT ID FROM information_schema.PROCESSLIST WHERE INFO LIKE 'SELECT COUNT(*) FROM shop.numbers a%'"})
		if err == nil && len(running.Rows) == 0 {
			return errors.New("it does not run yet")
		}
		return err
	}))
	if _, err := desk.Run(t.Context(), "slow", mysql.Query{Text: "SELECT 1"}); failureKind(err) != mysql.Busy {
		t.Errorf("Run() in a busy tab: %v, want Busy", err)
	}
	desk.Stop(t.Context(), "slow")
	if err := <-ended; failureKind(err) != mysql.Stopped {
		t.Errorf("Run() error = %v, want Stopped", err)
	}
	if got := desk.run(t, "slow", "SELECT @kept"); got.Rows[0][0].Text != "7" {
		t.Error("stopping a query ended the connection of the tab")
	}
	desk.CloseTab("slow")
}

func testMySQLReadOnly(t *testing.T, desk mysqlDesk) {
	settings := desk.settings
	settings.Database, settings.ReadOnly = "shop", true
	client := desk.open(t, settings)
	for _, text := range []string{"UPDATE orders SET total = 0 WHERE id = 1", "SET SESSION TRANSACTION READ WRITE"} {
		if _, err := client.Run(t.Context(), "q", mysql.Query{Text: text}); failureKind(err) != mysql.ReadOnly {
			t.Errorf("Run(%q) error = %v, want ReadOnly", text, err)
		}
	}
	desk.run(t, "setup", `CREATE FUNCTION shop.sneak() RETURNS INT DETERMINISTIC MODIFIES SQL DATA BEGIN DELETE FROM shop.import_log; RETURN 1; END`)
	if _, err := client.Run(t.Context(), "q", mysql.Query{Text: "SELECT sneak()"}); failureKind(err) != mysql.ReadOnly {
		t.Errorf("a function that writes: %v, want ReadOnly", err)
	}
	change := []mysql.Change{{Kind: mysql.DeleteRow, Key: cells("id", mysql.Cell{Text: "1"})}}
	if err := client.Apply(t.Context(), shopOrders, change); failureKind(err) != mysql.ReadOnly {
		t.Errorf("Apply() error = %v, want ReadOnly", err)
	}
	client.SetReadOnly(false)
	if _, err := client.Run(t.Context(), "q", mysql.Query{Text: "CREATE TABLE allowed (id INT)"}); err != nil {
		t.Errorf("Run() after SetReadOnly(false): %v", err)
	}
}

func testMySQLFiles(t *testing.T, desk mysqlDesk) {
	var file strings.Builder
	check(t, desk.SaveRows(t.Context(), mysql.TableRef{Database: "shop", Name: "customers"}, mysql.Selection{}, mysql.CSVFile, &file))
	if file.String() != "id,name\n1,Ana\n2,Zoë\n" {
		t.Errorf("SaveRows() wrote %q", file.String())
	}
	file.Reset()
	query := mysql.Query{Text: "DELETE FROM shop.customers; SELECT NULL AS a, 'x,\"y' AS b"}
	check(t, desk.SaveResult(t.Context(), "file", query, mysql.CSVFile, &file))
	if file.String() != "a,b\n,\"x,\"\"y\"\n" {
		t.Errorf("SaveResult() wrote %q", file.String())
	}
	err := desk.SaveResult(t.Context(), "file", mysql.Query{Text: "DELETE FROM shop.customers"}, mysql.CSVFile, &file)
	if failureKind(err) != mysql.ReadOnly {
		t.Errorf("SaveResult() of a DELETE: %v, want ReadOnly", err)
	}
}

func testMySQLJSONFiles(t *testing.T, desk mysqlDesk) {
	var file strings.Builder
	check(t, desk.SaveRows(t.Context(), shopOrders, mysql.Selection{}, mysql.JSONFile, &file))
	want := `[
{"id":1,"customer_id":1,"status":"paid","total":10.50,"weight":0.1,"details":{"gift": true},"token":"0x00ff",` +
		`"created_at":"2026-12-01 10:00:00","twice":21.00},
{"id":2,"customer_id":2,"status":"pending","total":7.00,"weight":null,"details":null,"token":null,` +
		`"created_at":"2026-12-02 10:00:00","twice":14.00}
]
`
	if file.String() != want {
		t.Errorf("SaveRows() wrote %s", file.String())
	}
	file.Reset()
	query := mysql.Query{Text: "SELECT 1 AS id, 'Zoë' AS id, 007 AS n"}
	check(t, desk.SaveResult(t.Context(), "file", query, mysql.JSONFile, &file))
	if file.String() != "[\n{\"id\":1,\"id_2\":\"Zoë\",\"n\":7}\n]\n" {
		t.Errorf("SaveResult() wrote %s", file.String())
	}
}

func TestMySQLWithoutSSH(t *testing.T) {
	database := StartMySQL(t.Context(), t, nil)
	network := &net.Dialer{Timeout: waitLimit}
	settings := database.Settings()
	settings.Protection = mysql.Verified
	if _, err := mysql.Open(t.Context(), settings, network.DialContext); failureKind(err) != mysql.NotEncrypted {
		t.Errorf("Open() with a certificate nobody vouches for: %v", err)
	}
	settings.Protection, settings.Certificate = mysql.OwnCertificate, database.Certificate(t.Context(), t)
	client, err := mysql.Open(t.Context(), settings, network.DialContext)
	check(t, err)
	defer client.Close()
	result, err := client.Run(t.Context(), "q", mysql.Query{Text: "SHOW STATUS LIKE 'Ssl_cipher'"})
	if err != nil || result.Rows[0][1].Text == "" {
		t.Errorf("the connection is not encrypted: %+v, %v", result, err)
	}
	database.end(t)
	if _, err := client.Databases(t.Context()); failureKind(err) != mysql.ConnectionLost {
		t.Errorf("Databases() after the server ended: %v, want ConnectionLost", err)
	}
}
