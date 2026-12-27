package mcp_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

func ExampleServer_Serve() {
	parent, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(parent) }()
	ctx, stop := context.WithCancel(context.Background())
	listener, err := agentsocket.Listen(ctx, filepath.Join(parent, "pegasus", "mcp.sock"))
	if err != nil {
		stop()
		return
	}
	server := mcp.NewServer(mcp.Setup{})
	served := make(chan error)
	go func() { served <- server.Serve(ctx, listener) }()
	fmt.Println("connected agents:", server.ClientCount())
	stop()
	fmt.Println("stopped:", <-served)
	// Output:
	// connected agents: 0
	// stopped: <nil>
}
