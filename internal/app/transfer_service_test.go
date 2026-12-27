package app

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func TestNoAgentTransfersWhatPegasusKeeps(t *testing.T) {
	data, runtime := t.TempDir(), t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	t.Setenv("XDG_RUNTIME_DIR", runtime)
	rules := transfer.NewPathRules("", ownDirectories()...)
	for _, path := range []string{
		filepath.Join(data, "pegasus", "pegasus.db"), filepath.Join(runtime, "pegasus", "mcp.sock"),
	} {
		if !slices.Contains(ownDirectories(), filepath.Dir(path)) || rules.Check(path) == nil {
			t.Errorf("Check(%q) allows it, want it off limits", path)
		}
	}
}
