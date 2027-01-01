package agentsmd_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func ExampleStore() {
	root, err := os.MkdirTemp("", "servers")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func() { _ = os.RemoveAll(root) }()
	hosts := &FakeHosts{Saved: []host.Host{named("ABCDEFGH234567", "web-prod-1")}}
	store := agentsmd.NewStore(root, hosts)
	saved, err := store.Save(context.Background(), "ABCDEFGH234567", "- Do not restart the database.", "")
	if err != nil {
		fmt.Println(err)
		return
	}
	shown, _ := filepath.Rel(root, saved.Path)
	fmt.Println(shown, saved.HasRules())
	// Output: web-prod-1-abcdefgh/AGENTS.md true
}
