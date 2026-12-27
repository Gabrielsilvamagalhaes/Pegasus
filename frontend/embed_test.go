package frontend_test

import (
	"io/fs"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/frontend"
)

func TestAssetsIsRootedAtDist(t *testing.T) {
	assets, err := frontend.Assets()
	if err != nil {
		t.Fatalf("Assets() error = %v", err)
	}
	// .gitkeep is the one file present both before and after a frontend build.
	if _, err := fs.Stat(assets, ".gitkeep"); err != nil {
		t.Errorf("Assets() has no .gitkeep at its root: %v", err)
	}
}
