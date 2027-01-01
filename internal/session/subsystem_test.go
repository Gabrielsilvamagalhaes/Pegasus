package session

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func TestATunnelAsksItsConnectionForTheSubsystem(t *testing.T) {
	tunnel := Tunnel{connection: &sshtest.FakeConnection{}}
	if _, err := tunnel.OpenSubsystem(t.Context(), "sftp"); err == nil {
		t.Error("OpenSubsystem() succeeded, want the error of the connection")
	}
}

func TestATunnelAsksItsConnectionForTheCommand(t *testing.T) {
	tunnel := Tunnel{connection: &sshtest.FakeConnection{}}
	if _, err := tunnel.OpenCommand(t.Context(), "true"); err == nil {
		t.Error("OpenCommand() succeeded, want the error of the connection")
	}
}
