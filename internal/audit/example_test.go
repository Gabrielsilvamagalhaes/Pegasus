package audit_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func ExampleRepository() {
	directory, err := os.MkdirTemp("", "audit")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(directory) }()
	database := sqlitedb.New(filepath.Join(directory, "pegasus.db"), audit.Migrations())
	defer func() { _ = database.Close() }()

	ctx, journal := context.Background(), audit.NewRepository(database)
	id, err := journal.Begin(ctx, audit.Attempt{ClientID: "agent", Command: "uptime"})
	if err != nil {
		return
	}
	if err := journal.Finish(ctx, id, audit.Result{Decision: "denied", Outcome: audit.OutcomeNotRun}); err != nil {
		return
	}
	page, err := journal.List(ctx, audit.Query{})
	if err != nil {
		return
	}
	fmt.Println(page.Entries[0].Command, page.Entries[0].Outcome)
	// Output: uptime not_run
}
