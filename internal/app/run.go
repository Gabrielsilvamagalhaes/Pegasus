// Package app wires the core packages to the user interface. It is the only
// package that imports Wails: each feature exposes one service here, and
// wiring.go lists them.
package app

import (
	"context"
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
// application quits. If Pegasus is already open, it raises that window or says
// why it does not start.
//
//	assets, err := frontend.Assets()
//	err = app.Run(assets)
func Run(assets fs.FS) error {
	registerEvents()
	raiser := &mainWindowRaiser{}
	wails := application.New(applicationOptions(assets, raiser))
	// After New, which hands a second launch to the first when there is a session
	// bus, and before the services, which open the database.
	claim, err := claimInstance(context.Background(), instanceSocketPath())
	if err != nil {
		return refuseToStart(wails, err)
	}
	defer func() { _ = claim.Close() }()
	for _, service := range boundServices(composeDependencies(wails)) {
		wails.RegisterService(service)
	}
	raiser.watch(wails.Window.NewWithOptions(mainWindowOptions()))
	slog.Info("app_started")
	if err := wails.Run(); err != nil {
		return fmt.Errorf("run the desktop application: %w", err)
	}
	return nil
}

func applicationOptions(assets fs.FS, raiser *mainWindowRaiser) application.Options {
	return application.Options{
		Name:           "Pegasus",
		Logger:         newWailsLogger(os.Stderr),
		Assets:         application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		SingleInstance: singleInstanceOptions(raiser),
	}
}

func mainWindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title:            "Pegasus",
		Width:            windowWidth,
		Height:           windowHeight,
		MinWidth:         windowMinWidth,
		MinHeight:        windowMinHeight,
		// The color of the window in base.css, so that starting shows no flash.
		BackgroundColour: application.NewRGB(38, 46, 63),
		URL:              "/",
	}
}
