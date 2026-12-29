package sshtest

import (
	"context"
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Close ends the program as killing a real one does.
//
//	err := shell.Close()
func (f *FakeShell) Close() error {
	f.end(ssh.ErrConnectionLost)
	return nil
}

// OpenProgram keeps the command in Programs and returns ProgramShell, or an error
// without one.
//
//	connection := &sshtest.FakeConnection{Shell: shell, ProgramShell: sshtest.NewFakeShell()}
func (f *FakeConnection) OpenProgram(_ context.Context, command string, size ssh.WindowSize) (ssh.Program, error) {
	f.Programs = append(f.Programs, command)
	if f.ProgramShell == nil {
		return nil, errors.New("fake server runs no programs")
	}
	return f.ProgramShell, f.ProgramShell.Resize(size)
}
