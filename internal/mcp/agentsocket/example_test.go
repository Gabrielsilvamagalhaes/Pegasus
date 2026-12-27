package agentsocket_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

func ExampleListen() {
	parent, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(parent) }()
	ctx, path := context.Background(), filepath.Join(parent, "pegasus", "mcp.sock")
	listener, err := agentsocket.Listen(ctx, path)
	if err != nil {
		return
	}
	connection, err := agentsocket.Dial(ctx, path)
	fmt.Println("running:", err)
	_ = connection.Close()
	_ = listener.Close()
	_, err = agentsocket.Dial(ctx, path)
	fmt.Println("closed:", errors.Is(err, agentsocket.ErrNotRunning))
	// Output:
	// running: <nil>
	// closed: true
}
