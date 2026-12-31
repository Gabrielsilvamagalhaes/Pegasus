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
	"syscall"

	"github.com/wailsapp/wails/v3/pkg/application"
)

const (
	windowWidth  = 1100
	windowHeight = 700
	// The buttons of the window still fit in the one row of the header.
	windowMinWidth  = 520
	windowMinHeight = 320
)

// Run shows the main window with assets as its interface and blocks until the
// application quits. If Pegasus is already open, it raises that window or says
// why it does not start. version is the one of this build, empty in a
// development build. After an update that the user restarts into, Run does not
// return: the new version takes the place of this process.
//
//	assets, err := frontend.Assets()
//	err = app.Run(assets, "0.1.0")
func Run(assets fs.FS, version string) error {
	registerEvents()
	wantsRestart, err := runWindow(assets, version)
	if err != nil || !wantsRestart {
		return err
	}
	return replaceProcess(syscall.Exec)
}

// runWindow returns once the window closed and another process can be the only
// Pegasus. wantsRestart tells that this one has to be replaced.
func runWindow(assets fs.FS, version string) (wantsRestart bool, err error) {
	raiser := &mainWindowRaiser{}
	wails := application.New(applicationOptions(assets, raiser))
	// After New, which hands a second launch to the first when there is a session
	// bus, and before the services, which open the database.
	claim, err := claimInstance(context.Background(), instanceSocketPath())
	if err != nil {
		return false, refuseToStart(wails, err)
	}
	defer func() { _ = claim.Close() }()
	deps := composeDependencies(wails, raiser, version)
	for _, service := range boundServices(deps) {
		wails.RegisterService(service)
	}
	window := wails.Window.NewWithOptions(mainWindowOptions())
	raiser.watch(wailsRaisableWindow{window})
	deps.fileAttachment.watchDrops(window)
	defer revealOnceLoaded(window, longestHidden)()
	slog.Info("app_started", "version", version)
	if err := wails.Run(); err != nil {
		return false, fmt.Errorf("run the desktop application: %w", err)
	}
	return deps.updates.wantsRestart(), nil
}

func applicationOptions(assets fs.FS, raiser *mainWindowRaiser) application.Options {
	return application.Options{
		Name:           "Pegasus",
		Logger:         newWailsLogger(os.Stderr),
		Assets:         application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		SingleInstance: singleInstanceOptions(raiser),
		// The desktop takes the name and the icon of the window from the .desktop
		// file of this name: see build/linux/nfpm/nfpm.yaml.
		Linux: application.LinuxOptions{ApplicationID: instanceID},
	}
}

func mainWindowOptions() application.WebviewWindowOptions {
	return application.WebviewWindowOptions{
		Title: "Pegasus",
		// The header of the interface is the title bar: see WindowShell.vue.
		Frameless: true,
		// The chat takes files: see AttachmentService.
		EnableFileDrop: true,
		// See revealOnceLoaded.
		Hidden:    true,
		Width:     windowWidth,
		Height:    windowHeight,
		MinWidth:  windowMinWidth,
		MinHeight: windowMinHeight,
		// The color of the window in base.css, so that starting shows no flash.
		BackgroundColour: application.NewRGB(38, 46, 63),
		// Of the window behind the page, for its round corners: see WindowEdgeService.
		BackgroundType: application.BackgroundTypeTransparent,
		URL:            "/",
	}
}
