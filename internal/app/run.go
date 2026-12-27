// Package app wires the core packages to the user interface. It is the only
// package that imports Wails: each feature exposes one service here, and
// wiring.go lists them.
package app

import (
	"fmt"
	"io/fs"
	"log/slog"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	windowWidth     = 1100
	windowHeight    = 700
	windowMinWidth  = 480
	windowMinHeight = 320
)

// Run shows the main window with assets as its interface and blocks until the
// application quits.
//
//	assets, err := frontend.Assets()
//	err = app.Run(assets)
func Run(assets fs.FS) error {
	registerEvents()
	wails := application.New(application.Options{
		Name:   "Pegasus",
		Logger: newWailsLogger(os.Stderr),
		Assets: application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
	})
	for _, service := range boundServices(composeDependencies(wails)) {
		wails.RegisterService(service)
	}
	wails.Window.NewWithOptions(mainWindowOptions())
	slog.Info("app_started")
	if err := wails.Run(); err != nil {
		return fmt.Errorf("run the desktop application: %w", err)
	}
	return nil
}

func mainWindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:            "Pegasus",
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		BackgroundColour: application.NewRGB(16, 20, 24),
		URL:              "/",
	}
}
