package systemtray_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
)

func ExampleNewClosingSetting() {
	folder, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(folder) }()
	database := sqlitedb.New(filepath.Join(folder, "pegasus.db"), systemtray.Migrations())
	defer func() { _ = database.Close() }()

	setting := systemtray.NewClosingSetting(context.Background(), database)
	fmt.Println(setting.KeepsRunning(), setting.TakeFirstTime(context.Background()))
	// Output: true true
}
