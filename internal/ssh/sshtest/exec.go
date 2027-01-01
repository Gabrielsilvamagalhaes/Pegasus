package sshtest

import (
	"context"
	"errors"
)

// Exec returns ExecOutput, or an error when it is empty, as a server that
// refuses commands does.
//
//	connection := &sshtest.FakeConnection{Shell: shell, ExecOutput: "/bin/bash\n"}
func (f *FakeConnection) Exec(_ context.Context, command string) (string, error) {
	f.Commands = append(f.Commands, command)
	if f.ExecOutput == "" {
		return "", errors.New("fake server runs no commands")
	}
	return f.ExecOutput, nil
}

// ExecInput is Exec, and keeps the input in Inputs.
//
//	output, err := connection.ExecInput(ctx, "sudo -S true", "secret\n")
func (f *FakeConnection) ExecInput(ctx context.Context, command, input string) (string, error) {
	f.Inputs = append(f.Inputs, input)
	return f.Exec(ctx, command)
}
