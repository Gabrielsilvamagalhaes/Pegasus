package host_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func ExampleNewRepository() {
	dir, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	database := sqlitedb.New(filepath.Join(dir, "example.db"), host.Migrations())
	defer func() { _ = database.Close() }()
	saved, err := host.NewRepository(database).Create(context.Background(), host.Details{
		Name: "web-1", Address: "203.0.113.7", Port: host.DefaultPort, User: "deploy",
	})
	fmt.Println(saved.Name, saved.Port, err)
	// Output: web-1 22 <nil>
}
