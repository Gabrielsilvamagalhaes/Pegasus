package app

import (
	"io"
	"log/slog"
)

// newWailsLogger returns the logger Wails writes its own messages to. The
// level is fixed: at debug Wails logs the arguments of every call from the
// frontend, and one of them is the password.
func newWailsLogger(output io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(output, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
