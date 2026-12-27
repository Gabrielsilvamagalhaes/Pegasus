package sqlitedb_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing/fstest"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func ExampleNew() {
	dir, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	source := fstest.MapFS{"migrations/0001_notes.sql": {Data: []byte("CREATE TABLE notes (body TEXT)")}}
	database := sqlitedb.New(filepath.Join(dir, "example.db"), source)
	defer func() { _ = database.Close() }()
	_, err = database.Handle(context.Background())
	fmt.Println(err)
	// Output: <nil>
}
