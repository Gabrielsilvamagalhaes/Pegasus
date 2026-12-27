package sshtest

import (
	"context"
	"errors"
)

// Exec returns ExecOutput, or an error when it is empty, as a server that
// refuses commands does.
//
//	connection := &sshtest.FakeConnection{Shell: shell, ExecOutput: "/bin/bash\n"}
func (f *FakeConnection) Exec(context.Context, string) (string, error) {
	if f.ExecOutput == "" {
		return "", errors.New("fake server runs no commands")
	}
	return f.ExecOutput, nil
}
