//go:build integration

package integration

import (
	"context"
	"fmt"
	"net"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql"
)

// agentTab is where the queries of an agent run.
const agentTab mysql.TabID = "agent"

// TestMySQLForAgents runs what agents send, in a session that lets the user change data.
func TestMySQLForAgents(t *testing.T) {
	database := StartMySQL(t.Context(), t, nil)
	dialer := &net.Dialer{}
	desk := mysqlDesk{settings: database.Settings(), dial: dialer.DialContext}
	desk.Client = desk.open(t, desk.settings)
	desk.run(t, "setup", shopScript)
	t.Run("whole results", func(t *testing.T) { testAgentReadsAll(t, desk) })
	t.Run("only reading", func(t *testing.T) { testAgentOnlyReads(t, desk) })
	t.Run("stop", func(t *testing.T) { testAgentStops(t, desk) })
}

func testAgentReadsAll(t *testing.T, desk mysqlDesk) {
	result, err := desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: "SELECT n FROM numbers ORDER BY n", Database: "shop"})
	check(t, err)
	if len(result.Rows) != 2500 || result.HasMore || result.Rows[2499][0].Text != "2500" {
		t.Errorf("ReadAll() = %d rows, more %v; want all 2500", len(result.Rows), result.HasMore)
	}
	result, err = desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: "SELECT REPEAT('x', 300000)"})
	check(t, err)
	if value := result.Rows[0][0]; len(value.Text) != 300000 || value.IsCut {
		t.Errorf("value = %d bytes, cut %v; want it whole", len(value.Text), value.IsCut)
	}
	wide := "SELECT REPEAT('x', 100000) FROM shop.numbers LIMIT 1000"
	result, err = desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: wide})
	check(t, err)
	if !result.HasMore || len(result.Rows) < 300 || len(result.Rows) > 400 {
		t.Errorf("ReadAll() = %d rows, more %v; want to end at %d bytes", len(result.Rows), result.HasMore, mysql.MaxReadBytes)
	}
}

func testAgentOnlyReads(t *testing.T, desk mysqlDesk) {
	desk.run(t, "setup", "SET GLOBAL log_bin_trust_function_creators = 1")
	desk.run(t, "setup", "CREATE FUNCTION shop.sneaky() RETURNS INT BEGIN DELETE FROM shop.customers; RETURN 1; END")
	for _, text := range []string{
		"DELETE FROM shop.customers", "SELECT 1; DELETE FROM shop.customers", "SELECT shop.sneaky()",
		"WITH a AS (SELECT 1) DELETE FROM shop.customers", "/*!50000 DELETE FROM shop.customers */",
		"SELECT 1 INTO OUTFILE '/var/lib/mysql-files/a'", "SELECT LOAD_FILE('/etc/passwd')",
		"CALL shop.anything()", "SET SESSION TRANSACTION READ WRITE", "EXPLAIN ANALYZE DELETE FROM shop.customers",
	} {
		if _, err := desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: text, IsConfirmed: true}); err == nil {
			t.Errorf("ReadAll(%q) ran", text)
		}
	}
	for _, text := range []string{"SHOW TABLES FROM shop", "EXPLAIN SELECT * FROM shop.orders", "DESCRIBE shop.orders"} {
		if result, err := desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: text}); err != nil || len(result.Rows) == 0 {
			t.Errorf("ReadAll(%q) = %d rows, %v", text, len(result.Rows), err)
		}
	}
	if got := desk.value(t, "SELECT COUNT(*) FROM shop.customers"); got != "2" {
		t.Errorf("%s customers are left, want 2", got)
	}
	desk.run(t, agentTab, "INSERT INTO shop.customers (name) VALUES ('Lia')")
}

// testAgentStops looks that the server works for nobody after the agent was stopped.
func testAgentStops(t *testing.T, desk mysqlDesk) {
	ended := make(chan error, 1)
	go func() {
		// SLEEP would not do: it returns a row when it is stopped.
		_, err := desk.ReadAll(t.Context(), agentTab, mysql.Query{Text: "SELECT COUNT(*) AS waits_for_nobody " +
			"FROM shop.numbers a JOIN shop.numbers b JOIN shop.numbers c WHERE a.n + b.n + c.n = 1"})
		ended <- err
	}()
	running := func() string {
		return desk.value(t, "SELECT COUNT(*) FROM information_schema.processlist "+
			"WHERE info LIKE '%waits_for_nobody%' AND info NOT LIKE '%processlist%'")
	}
	expect := func(want string) {
		check(t, waitAtMost(t.Context(), 20*time.Second, "the query to be "+want, func(context.Context) error {
			if got := running(); got != want {
				return fmt.Errorf("%s queries run", got)
			}
			return nil
		}))
	}
	expect("1")
	desk.Stop(t.Context(), agentTab)
	expect("0")
	if err := <-ended; failureKind(err) != mysql.Stopped {
		t.Errorf("ReadAll() error = %v, want Stopped", err)
	}
}
