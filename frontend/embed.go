// Package frontend embeds the bundled user interface. go:embed cannot reach
// parent directories, so the directive lives beside dist instead of in
// cmd/pegasus.
package frontend

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:dist
var bundle embed.FS

// Assets returns the bundled interface rooted at its index.html, for the
// window's asset server.
//
//	assets, err := frontend.Assets()
//	err = app.Run(assets, "0.1.0")
func Assets() (fs.FS, error) {
	assets, err := fs.Sub(bundle, "dist")
	if err != nil {
		return nil, fmt.Errorf("open embedded frontend directory %q: %w", "dist", err)
	}
	return assets, nil
}
