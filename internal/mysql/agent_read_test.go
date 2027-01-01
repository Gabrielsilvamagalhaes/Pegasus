package mysql

import "testing"

func TestAnAgentOnlyReads(t *testing.T) {
	cases := map[string]FailureKind{
		"SELECT * FROM orders":                 "",
		"select count(*) from orders;":         "",
		"SHOW CREATE TABLE orders":             "",
		"WITH a AS (SELECT 1) SELECT * FROM a": "",
		`SELECT 'C:\'`:                         "",
		"":                                     EmptyQuery,
		"-- nothing":                           EmptyQuery,
		"DELETE FROM orders":                   ReadOnly,
		"SET SESSION TRANSACTION READ WRITE":   ReadOnly,
		"CALL clean_up()":                      ReadOnly,
		"SELECT * FROM orders INTO OUTFILE '/tmp/a'": ReadOnly,
		"SELECT 1; DELETE FROM orders":               SeveralStatements,
		"SELECT LOAD_FILE('/etc/passwd')":            ServerFile,
	}
	for text, want := range cases {
		err := CheckReading(text)
		if want == "" && err != nil || want != "" && !isKind(err, want) {
			t.Errorf("CheckReading(%q) = %v, want %q", text, err, want)
		}
	}
}

func TestABytesLimitEndsAResult(t *testing.T) {
	limit := &byteCount{left: 30}
	if cell := limit.cell([]byte("abc"), Text); cell.Text != "abc" || cell.IsCut || limit.isReachedBy(nil) {
		t.Errorf("cell() = %+v after %d bytes left", cell, limit.left)
	}
	limit.cell(nil, Text)
	if !limit.isReachedBy(nil) {
		t.Errorf("%d bytes are left, want none", limit.left)
	}
}
