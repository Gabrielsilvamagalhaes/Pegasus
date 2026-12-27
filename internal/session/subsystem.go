package session

import (
	"context"
	"io"
)

// OpenSubsystem starts a subsystem, such as "sftp", on the server of the
// session, beside its shell and out of the sight of the user (issue #24).
//
//	stream, err := tunnel.OpenSubsystem(ctx, "sftp")
func (t Tunnel) OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	return t.connection.OpenSubsystem(ctx, name)
}
