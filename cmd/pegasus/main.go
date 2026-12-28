// Command pegasus is the desktop application.
package main

import (
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/frontend"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/app"
)

// version is set at link time from PEGASUS_VERSION (Taskfile.yml). Without it this
// is a development build, which offers no updates.
var version string

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("app_failed", "error", err.Error())
		os.Exit(1)
	}
}

func run() error {
	assets, err := frontend.Assets()
	if err != nil {
		return err
	}
	return app.Run(assets, version)
}
