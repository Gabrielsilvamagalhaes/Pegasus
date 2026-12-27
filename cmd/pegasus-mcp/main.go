// Command pegasus-mcp is what the agent launches to reach the application. It
// copies JSON-RPC between its stdio and the application's Unix socket and
// understands none of it. It logs to stderr: stdout carries the protocol.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := relay(context.Background(), agentsocket.DefaultPath(), os.Stdin, os.Stdout); err != nil {
		slog.Error("relay_failed", "error", err.Error())
		os.Exit(1)
	}
}
