// Command pegasus-mcp is what the agent launches to reach the application. It
// copies JSON-RPC between its stdio and the application's Unix socket and
// understands none of it. It logs to stderr: stdout carries the protocol.
//
// The one argument it takes is the path of another socket of the application, which the
// chat gives each of its agents when there are several.
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := relay(context.Background(), socketOf(os.Args[1:]), os.Stdin, os.Stdout); err != nil {
		slog.Error("relay_failed", "error", err.Error())
		os.Exit(1)
	}
}

func socketOf(arguments []string) string {
	if len(arguments) > 0 {
		return arguments[0]
	}
	return agentsocket.DefaultPath()
}
