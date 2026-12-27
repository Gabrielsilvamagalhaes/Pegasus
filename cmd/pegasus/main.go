// Command pegasus is the desktop application.
package main

import (
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/frontend"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/app"
)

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
	return app.Run(assets)
}
