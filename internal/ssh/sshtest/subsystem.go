package sshtest

import (
	"context"
	"errors"
	"io"
)

// OpenSubsystem fails: the fake server has no subsystems.
//
//	_, err := connection.OpenSubsystem(ctx, "sftp")
func (f *FakeConnection) OpenSubsystem(context.Context, string) (io.ReadWriteCloser, error) {
	return nil, errors.New("fake connection has no subsystem: expected none to be asked for")
}
