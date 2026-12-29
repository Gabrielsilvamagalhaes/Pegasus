package ssh

import (
	"errors"
	"fmt"
	"io"

	gossh "golang.org/x/crypto/ssh"
)

const (
	// terminalType is what xterm.js emulates.
	terminalType = "xterm-256color"
	// lineSpeed is nominal: programs that read it only need a fast terminal.
	lineSpeed = 115200
)

// ErrConnectionLost means the shell ended without the server reporting an
// exit, so whatever ran in it may not have finished.
//
//	if errors.Is(shell.Wait(), ssh.ErrConnectionLost) { /* offer to reconnect */ }
var ErrConnectionLost = errors.New("SSH connection lost")

// WindowSize is the size of a terminal in character cells.
//
//	size := ssh.WindowSize{Columns: 120, Rows: 40}
type WindowSize struct {
	Columns int
	Rows    int
}

// Validate rejects sizes a PTY cannot have.
//
//	err := ssh.WindowSize{Columns: 0, Rows: 24}.Validate() // not nil
func (w WindowSize) Validate() error {
	const largest = 65535 // the kernel stores each dimension in 16 bits
	if w.Columns < 1 || w.Columns > largest || w.Rows < 1 || w.Rows > largest {
		return fmt.Errorf("invalid window size %dx%d: expected 1-%d columns and rows", w.Columns, w.Rows, largest)
	}
	return nil
}

// Shell is an interactive login shell on a remote PTY. Reading yields the raw
// terminal output and ends with io.EOF; writing types into it.
//
//	_, err := io.WriteString(shell, "uptime\n")
type Shell interface {
	io.ReadWriter
	// Resize changes the size of the remote PTY.
	Resize(size WindowSize) error
	// Wait blocks until the shell ends and must follow the final Read. It
	// returns nil after an exit with any status, ErrConnectionLost otherwise.
	Wait() error
}

type channelShell struct {
	channel *gossh.Session
	input   io.Writer
	output  io.Reader
}

// startShell runs start, which starts the login shell or a program, on a new PTY.
func startShell(channel *gossh.Session, size WindowSize, start func() error) (*channelShell, error) {
	input, err := channel.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("open shell input: %w", err)
	}
	output, err := channel.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("open shell output: %w", err)
	}
	modes := gossh.TerminalModes{gossh.ECHO: 1, gossh.TTY_OP_ISPEED: lineSpeed, gossh.TTY_OP_OSPEED: lineSpeed}
	if err := channel.RequestPty(terminalType, size.Rows, size.Columns, modes); err != nil {
		return nil, fmt.Errorf("request %dx%d PTY: %w", size.Columns, size.Rows, err)
	}
	if err := start(); err != nil {
		return nil, fmt.Errorf("start it on the PTY: %w", err)
	}
	return &channelShell{channel: channel, input: input, output: output}, nil
}

func (s *channelShell) Read(buffer []byte) (int, error) { return s.output.Read(buffer) }

func (s *channelShell) Write(typed []byte) (int, error) { return s.input.Write(typed) }

func (s *channelShell) Resize(size WindowSize) error {
	if err := size.Validate(); err != nil {
		return err
	}
	if err := s.channel.WindowChange(size.Rows, size.Columns); err != nil {
		return fmt.Errorf("resize PTY to %dx%d: %w", size.Columns, size.Rows, err)
	}
	return nil
}

func (s *channelShell) Wait() error {
	err := s.channel.Wait()
	var exit *gossh.ExitError
	if err == nil || errors.As(err, &exit) {
		return nil
	}
	return fmt.Errorf("%w: %w", ErrConnectionLost, err)
}
