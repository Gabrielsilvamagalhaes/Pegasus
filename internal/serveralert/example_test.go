package serveralert_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func ExampleNewWatcher() {
	folder, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(folder) }()
	database := sqlitedb.New(filepath.Join(folder, "pegasus.db"), serveralert.Migrations())
	defer func() { _ = database.Close() }()

	fleet := &FakeFleet{connected: []serveralert.ConnectedServer{
		{Server: web, Name: "web-1", Connection: &FakeServer{disk: 93}},
	}}
	watcher := serveralert.NewWatcher(fleet, serveralert.NewLimitBook(context.Background(), database), time.Now)
	told := make(chan []serveralert.Alert, 1)
	watcher.OnChanged(func(untold []serveralert.Alert) { told <- untold })
	watcher.Start()
	defer watcher.Close()
	watcher.NoteConnections()
	for _, alert := range <-told {
		fmt.Printf("%s: %s is %d%% full\n", alert.Name, alert.MountedOn, alert.Percent)
	}
	// Output: web-1: /srv is 93% full
}
