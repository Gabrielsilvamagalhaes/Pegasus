package ssh_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

var programSize = ssh.WindowSize{Columns: 100, Rows: 30}

func TestProgramRunsOnAPTYOfItsOwn(t *testing.T) {
	server := newServer(t)
	program, err := connect(t, server).OpenProgram(t.Context(), "top", programSize)
	if err != nil {
		t.Fatalf("OpenProgram() error = %v", err)
	}
	if output, err := io.ReadAll(program); string(output) != "ran top" || err != nil {
		t.Errorf("ReadAll() = %q, %v; want what the program printed", output, err)
	}
	if err := program.Wait(); err != nil {
		t.Errorf("Wait() error = %v, want nil after an exit", err)
	}
	if size := <-server.Sizes; size != [2]uint32{100, 30} {
		t.Errorf("remote PTY size = %v, want 100 by 30", size)
	}
}

func TestClosingAProgramKillsItAndKeepsTheConnection(t *testing.T) {
	server := newServer(t)
	server.Stall = sshtest.StallExit
	connection := connect(t, server)
	program, err := connection.OpenProgram(t.Context(), "hang", programSize)
	if err != nil {
		t.Fatalf("OpenProgram() error = %v", err)
	}
	_ = program.Close()
	server.EndCommands()
	_ = within(t, func() error { _, err := io.ReadAll(program); return err })
	if got := server.Signals(); !slices.Equal(got, []string{"KILL"}) {
		t.Errorf("the program got the signals %q, want it killed", got)
	}
	if err := connection.Probe(); err != nil {
		t.Errorf("Probe() error = %v, want an open connection", err)
	}
}

func TestOpenProgramRefusesWhatCannotStart(t *testing.T) {
	connection := connect(t, newServer(t))
	if _, err := connection.OpenProgram(t.Context(), "top", ssh.WindowSize{}); err == nil {
		t.Error("OpenProgram() without a size error = nil, want an error")
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := connection.OpenProgram(ended, "top", programSize); !errors.Is(err, context.Canceled) {
		t.Errorf("OpenProgram() error = %v, want context.Canceled", err)
	}
	_ = connection.Close()
	if _, err := connection.OpenProgram(t.Context(), "top", programSize); err == nil {
		t.Error("OpenProgram() on a closed connection error = nil, want an error")
	}
}
