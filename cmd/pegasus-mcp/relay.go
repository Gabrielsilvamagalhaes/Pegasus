package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// relay connects the agent on stdin and stdout to the application, until one
// of the two closes.
func relay(ctx context.Context, socketPath string, stdin io.Reader, stdout io.Writer) error {
	app, err := agentsocket.Dial(ctx, socketPath)
	if err != nil {
		slog.Error("app_unreachable", "error", err.Error())
		return refuseRequests(stdin, stdout, unreachableText(err))
	}
	return forward(app, stdin, stdout)
}

// forward owns app and closes it. When the application closes first, the
// goroutine is still reading stdin, which cannot be interrupted: it ends with
// the process, right after this returns.
func forward(app net.Conn, stdin io.Reader, stdout io.Writer) error {
	go func() {
		_, _ = io.Copy(app, stdin)
		_ = app.Close()
	}()
	_, err := io.Copy(stdout, app)
	_ = app.Close()
	if errors.Is(err, net.ErrClosed) {
		return nil // the agent closed stdin
	}
	return err
}
