package sqltext_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

func TestSplitFindsTheStatements(t *testing.T) {
	cases := map[string]struct {
		script string
		want   []string
	}{
		"one without an end":         {"SELECT 1", []string{"SELECT 1"}},
		"empty ones are left out":    {" ;; SELECT 1 ; \n", []string{"SELECT 1"}},
		"only a comment":             {"-- nothing; here\n", nil},
		"ends in strings":            {`SELECT ';', "a;b", ` + "`c;d`; SELECT 2", []string{`SELECT ';', "a;b", ` + "`c;d`", "SELECT 2"}},
		"doubled quotes":             {`SELECT 'it''s;'; SELECT 2`, []string{`SELECT 'it''s;'`, "SELECT 2"}},
		"a backslash hides a quote":  {`SELECT 'a\';'; SELECT 2`, []string{`SELECT 'a\';'`, "SELECT 2"}},
		"ends in comments":           {"SELECT 1 -- a;b\n, 2 /* c;d */ # e;f\n; SELECT 2", []string{"SELECT 1 -- a;b\n, 2 /* c;d */ # e;f", "SELECT 2"}},
		"two dashes are arithmetic":  {"SELECT 5--1; SELECT 2", []string{"SELECT 5--1", "SELECT 2"}},
		"a string that never ends":   {"SELECT 'a; SELECT 2", []string{"SELECT 'a; SELECT 2"}},
		"the body of a procedure":    {"CREATE DEFINER=`a`@`b` PROCEDURE p() BEGIN SELECT 1; SELECT 2; END", []string{"CREATE DEFINER=`a`@`b` PROCEDURE p() BEGIN SELECT 1; SELECT 2; END"}},
		"a table named like a event": {"CREATE TABLE event (id INT); SELECT 2", []string{"CREATE TABLE event (id INT)", "SELECT 2"}},
	}
	for name, one := range cases {
		var got []string
		for _, statement := range sqltext.Split(one.script, sqltext.BackslashEscapes) {
			got = append(got, statement.Text)
		}
		if !reflect.DeepEqual(got, one.want) {
			t.Errorf("%s: Split() = %q, want %q", name, got, one.want)
		}
	}
}

func TestSplitFollowsTheBackslashRuleOfTheServer(t *testing.T) {
	script := `SELECT 'a\'; DELETE FROM t`
	if got := len(sqltext.Split(script, sqltext.PlainBackslashes)); got != 2 {
		t.Errorf("Split() with plain backslashes found %d statements, want 2", got)
	}
	if got := len(sqltext.Split(script, sqltext.BackslashEscapes)); got != 1 {
		t.Errorf("Split() with escapes found %d statements, want 1", got)
	}
}

func TestReadsTellsWhatCannotChangeData(t *testing.T) {
	cases := map[string]bool{
		"SELECT 1":                             true,
		"(SELECT 1) UNION (SELECT 2)":          true,
		"/* a */ select * from t":              true,
		"SHOW TABLES":                          true,
		"DESC t":                               true,
		"EXPLAIN DELETE FROM t":                true,
		"EXPLAIN ANALYZE SELECT 1":             true,
		"USE shop":                             true,
		"ROLLBACK":                             true,
		"WITH a AS (SELECT 1) SELECT * FROM a": true,
		"WITH a AS (SELECT 1), b (x) AS (SELECT 2) SELECT * FROM a": true,
		"SELECT 'into outfile'": true,
		"WITH a AS (SELECT 1) DELETE FROM t WHERE id IN (TABLE a)": false,
		"WITH a AS (SELECT 1) UPDATE t SET b = 1":                  false,
		"SELECT * FROM t INTO OUTFILE '/tmp/a'":                    false,
		"SELECT * INTO DUMPFILE '/tmp/a' FROM t":                   false,
		"/*!50000 DELETE FROM t */":                                false,
		"/*!DELETE*/ FROM t":                                       false,
		"/*M!100100 DELETE FROM t */":                              false,
		"SELECT 1 /*!50000 INTO OUTFILE '/tmp/a' */":               false,
		"UPDATE t SET a = 1":                                       false,
		"SET SESSION TRANSACTION READ WRITE":                       false,
		"START TRANSACTION READ WRITE":                             false,
		"COMMIT":                                                   false,
		"CALL p()":                                                 false,
		"ANALYZE UPDATE t SET a = 1":                               false,
		"EXPLAIN ANALYZE DELETE FROM t":                            false,
		"":                                                         false,
	}
	for script, want := range cases {
		if got := sqltext.Parse(script, sqltext.BackslashEscapes).Reads(); got != want {
			t.Errorf("Reads(%q) = %t, want %t", script, got, want)
		}
	}
}

func TestReadsServerFile(t *testing.T) {
	cases := map[string]bool{
		"SELECT LOAD_FILE('/etc/passwd')":                    true,
		"select id, load_file (path) from t":                 true,
		"SELECT `LOAD_FILE`('/etc/passwd')":                  true,
		"SELECT /*!50000 LOAD_FILE('/etc/passwd') */":        true,
		"WITH a AS (SELECT LOAD_FILE('/a')) SELECT * FROM a": true,
		"SELECT 'LOAD_FILE'":                                 false,
		"SELECT id /* LOAD_FILE */ FROM t":                   false,
	}
	for script, want := range cases {
		if got := sqltext.Parse(script, sqltext.BackslashEscapes).ReadsServerFile(); got != want {
			t.Errorf("ReadsServerFile(%q) = %t, want %t", script, got, want)
		}
	}
}

func TestReachesEveryRow(t *testing.T) {
	cases := map[string]struct {
		every bool
		table string
	}{
		"DELETE FROM import_log":                              {true, "import_log"},
		"delete low_priority quick ignore from `my``log`":     {true, "`my``log`"},
		"DELETE FROM shop.orders":                             {true, "shop.orders"},
		"DELETE FROM `shop` . `orders` -- WHERE id = 1":       {true, "`shop`.`orders`"},
		"UPDATE IGNORE orders SET status = 'where'":           {true, "orders"},
		"UPDATE orders SET a = (SELECT 1 FROM b WHERE c = 1)": {true, "orders"},
		"UPDATE a JOIN b ON a.id = b.id SET a.x = 1":          {true, ""},
		"UPDATE a, b SET a.x = 1":                             {true, ""},
		"DELETE a FROM a JOIN b ON a.id = b.id":               {true, ""},
		"WITH x AS (SELECT 1 WHERE 1) DELETE FROM t":          {true, "t"},
		"DELETE FROM t WHERE id = 1":                          {false, ""},
		"UPDATE t SET a = 1 LIMIT 5":                          {false, ""},
		"SELECT * FROM t":                                     {false, ""},
		"EXPLAIN DELETE FROM t":                               {false, ""},
		"INSERT INTO t VALUES (1)":                            {false, ""},
	}
	for script, want := range cases {
		statement := sqltext.Parse(script, sqltext.BackslashEscapes)
		if statement.ReachesEveryRow() != want.every || (want.every && statement.Table() != want.table) {
			t.Errorf("%q: ReachesEveryRow() = %t, Table() = %q; want %t, %q",
				script, statement.ReachesEveryRow(), statement.Table(), want.every, want.table)
		}
	}
}

func TestLiteralsHoldAnyText(t *testing.T) {
	cases := map[string][2]string{
		"Ana":       {`'Ana'`, `'Ana'`},
		"it's":      {`'it''s'`, `'it''s'`},
		`C:\`:       {`'C:\\'`, `'C:\'`},
		`\' OR 1=1`: {`'\\'' OR 1=1'`, `'\'' OR 1=1'`},
	}
	for text, want := range cases {
		escaped, plain := sqltext.Quote(text, sqltext.BackslashEscapes), sqltext.Quote(text, sqltext.PlainBackslashes)
		if escaped != want[0] || plain != want[1] {
			t.Errorf("Quote(%q) = %s and %s, want %s and %s", text, escaped, plain, want[0], want[1])
		}
	}
	if got := sqltext.QuoteName("a`b"); got != "`a``b`" {
		t.Errorf("QuoteName() = %s", got)
	}
}

func ExampleSplit() {
	for _, statement := range sqltext.Split("SELECT 1; DELETE FROM orders", sqltext.BackslashEscapes) {
		fmt.Println(statement.Verb(), statement.Reads(), statement.ReachesEveryRow())
	}
	// Output:
	// SELECT true false
	// DELETE false true
}
