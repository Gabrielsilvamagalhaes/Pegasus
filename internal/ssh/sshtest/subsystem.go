package sshtest

import (
	"context"
	"errors"
	"io"
)

// OpenSubsystem is answered by Subsystem, and fails without it.
//
//	_, err := connection.OpenSubsystem(ctx, "sftp")
func (f *FakeConnection) OpenSubsystem(ctx context.Context, name string) (io.ReadWriteCloser, error) {
	if f.Subsystem != nil {
		return f.Subsystem(ctx, name)
	}
	return nil, errors.New("fake connection has no subsystem: expected none to be asked for")
}

// OpenCommand is answered by Stream, and fails without it.
//
//	_, err := connection.OpenCommand(ctx, "sudo -n true")
func (f *FakeConnection) OpenCommand(ctx context.Context, command string) (io.ReadWriteCloser, error) {
	if f.Stream != nil {
		return f.Stream(ctx, command)
	}
	return nil, errors.New("fake connection runs no command with an input: expected none to be asked for")
}
