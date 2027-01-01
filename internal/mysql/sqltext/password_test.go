package sqltext_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mysql/sqltext"
)

func TestSetsPassword(t *testing.T) {
	tests := map[string]bool{
		"CREATE USER app IDENTIFIED BY 'hunter2'":                                        true,
		"alter user app identified by 'hunter2'":                                         true,
		"ALTER USER app IDENTIFED BY 'hunter2'":                                          true,
		"SET PASSWORD = 'hunter2'":                                                       true,
		"SET PASSWORD FOR app = 'hunter2'":                                               true,
		"GRANT ALL ON shop.* TO app IDENTIFIED BY 'hunter2'":                             true,
		"CHANGE REPLICATION SOURCE TO SOURCE_PASSWORD = 'hunter2'":                       true,
		"CREATE SERVER s FOREIGN DATA WRAPPER mysql OPTIONS (PASSWORD 'hu')":             true,
		"UPDATE users SET `password` = 'hunter2' WHERE id = 1":                           true,
		"INSERT INTO users (name, password_hash) VALUES ('ana', 'x')":                    true,
		"SELECT 1; SET PASSWORD = 'hunter2'":                                             true,
		"/*!80000 SET PASSWORD = 'hunter2' */":                                           true,
		"SET @path = 'C:\\'; SET PASSWORD = 'hunter2'":                                   true,
		"CREATE EVENT e DO BEGIN CREATE TABLE t (id INT); SET PASSWORD = 'hunter2'; END": true,
		"SELECT id, password FROM users":                                                 false,
		"CREATE TABLE users (id INT, password VARCHAR(80))":                              false,
		"ALTER TABLE users ADD password VARCHAR(80)":                                     false,
		"UPDATE notes SET text = 'the password is lost' WHERE id = 1":                    false,
		"UPDATE orders SET status = 'paid' WHERE id = 1":                                 false,
		"": false,
	}
	for script, want := range tests {
		if got := sqltext.SetsPassword(script); got != want {
			t.Errorf("SetsPassword(%q) = %t, want %t", script, got, want)
		}
	}
}
