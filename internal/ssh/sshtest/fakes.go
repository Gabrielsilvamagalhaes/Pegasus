// Package sshtest holds the named fakes of package ssh, for tests of the
// packages that use it. None of them touches the network.
package sshtest

import (
	"context"
	"errors"
	"io"
	"net/netip"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeHostKeyVerifier answers every host key with Err and records what it saw.
//
//	verifier := &sshtest.FakeHostKeyVerifier{Err: errors.New("changed key")}
type FakeHostKeyVerifier struct {
	Err error
	// Delay is how long each answer takes, as a user reading a prompt does.
	Delay     time.Duration
	Endpoints []ssh.Endpoint
	Keys      []ssh.HostKey
}

// VerifyHostKey records the call and returns Err.
//
//	err := verifier.VerifyHostKey(ctx, endpoint, key)
func (f *FakeHostKeyVerifier) VerifyHostKey(_ context.Context, endpoint ssh.Endpoint, key ssh.HostKey) error {
	f.Endpoints = append(f.Endpoints, endpoint)
	f.Keys = append(f.Keys, key)
	time.Sleep(f.Delay)
	return f.Err
}

// FakeSSHDialer returns Connection, after failing once per entry of Failures.
//
//	dialer := &sshtest.FakeSSHDialer{Failures: []error{ssh.ErrAuthRejected}, Connection: connection}
type FakeSSHDialer struct {
	Failures    []error
	Connection  ssh.Connection
	Credentials []ssh.Credential
}

// Dial records the credential and returns the next scripted result.
//
//	connection, err := dialer.Dial(ctx, target, credential)
func (f *FakeSSHDialer) Dial(_ context.Context, _ ssh.Target, credential ssh.Credential) (ssh.Connection, error) {
	f.Credentials = append(f.Credentials, credential)
	if attempt := len(f.Credentials); attempt <= len(f.Failures) && f.Failures[attempt-1] != nil {
		return nil, f.Failures[attempt-1]
	}
	return f.Connection, nil
}

// FakeConnection hands out one FakeShell, or OpenErr.
//
//	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
type FakeConnection struct {
	Shell   *FakeShell
	OpenErr error
	// Hang makes OpenShell wait for its context, as a stuck server does.
	Hang bool
	// DialErr makes DialTCP fail, as a server that cannot reach the target does.
	DialErr error
	// ExecOutput is what every Exec prints.
	ExecOutput string
	// Commands are the ones of Exec, in order.
	Commands []string
	// Inputs are what ExecInput gave its commands, in order.
	Inputs []string
	// ProgramShell is what OpenProgram returns, which fails without it.
	ProgramShell *FakeShell
	// Programs are the commands of OpenProgram, in order.
	Programs []string
	// Subsystem answers OpenSubsystem, which fails without it.
	Subsystem func(ctx context.Context, name string) (io.ReadWriteCloser, error)
	// Stream answers OpenCommand, which fails without it.
	Stream func(ctx context.Context, command string) (io.ReadWriteCloser, error)
	// Address is what RemoteAddress returns.
	Address netip.Addr
}

// RemoteAddress returns Address.
//
//	address := connection.RemoteAddress()
func (f *FakeConnection) RemoteAddress() netip.Addr { return f.Address }

// OpenShell records the initial size on the shell and returns it.
//
//	shell, err := connection.OpenShell(ctx, size)
func (f *FakeConnection) OpenShell(ctx context.Context, size ssh.WindowSize) (ssh.Shell, error) {
	if f.Hang {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if f.OpenErr != nil {
		return nil, f.OpenErr
	}
	return f.Shell, f.Shell.Resize(size)
}

// Close drops the shell, as closing a real connection does.
//
//	err := connection.Close()
func (f *FakeConnection) Close() error {
	if f.Shell != nil {
		f.Shell.end(ssh.ErrConnectionLost)
	}
	if f.ProgramShell != nil {
		f.ProgramShell.end(ssh.ErrConnectionLost)
	}
	return nil
}

// FakeShell is a shell whose output the test produces with Print and whose end
// it chooses with Exit or Drop.
//
//	shell := sshtest.NewFakeShell()
//	go shell.Print("hello")
type FakeShell struct {
	output *io.PipeReader
	remote *io.PipeWriter

	mutex sync.Mutex
	typed []byte
	sizes []ssh.WindowSize
	ended chan struct{}
	err   error
}

// NewFakeShell returns a running shell with no output yet.
//
//	connection := &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
func NewFakeShell() *FakeShell {
	output, remote := io.Pipe()
	return &FakeShell{output: output, remote: remote, ended: make(chan struct{})}
}

// Print makes text appear on the terminal, blocking until it is read.
//
//	shell.Print("$ ")
func (f *FakeShell) Print(text string) { _, _ = io.WriteString(f.remote, text) }

// Exit ends the shell the way typing "exit" does.
//
//	shell.Exit()
func (f *FakeShell) Exit() { f.end(nil) }

// Drop ends the shell the way a lost network does.
//
//	shell.Drop()
func (f *FakeShell) Drop() { f.end(ssh.ErrConnectionLost) }

// Typed returns everything written to the shell so far.
//
//	if shell.Typed() != "ls\n" { t.Error("command not typed") }
func (f *FakeShell) Typed() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return string(f.typed)
}

// Sizes returns the initial size and every later resize, in order.
//
//	last := shell.Sizes()[len(shell.Sizes())-1]
func (f *FakeShell) Sizes() []ssh.WindowSize {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]ssh.WindowSize(nil), f.sizes...)
}

// Read returns printed output and io.EOF once the shell ended.
//
//	count, err := shell.Read(buffer)
func (f *FakeShell) Read(buffer []byte) (int, error) { return f.output.Read(buffer) }

// Write records typed bytes and fails once the shell ended.
//
//	_, err := shell.Write([]byte("ls\n"))
func (f *FakeShell) Write(typed []byte) (int, error) {
	select {
	case <-f.ended:
		return 0, errors.New("fake shell already ended")
	default:
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.typed = append(f.typed, typed...)
	return len(typed), nil
}

// Resize records the size.
//
//	err := shell.Resize(ssh.WindowSize{Columns: 100, Rows: 30})
func (f *FakeShell) Resize(size ssh.WindowSize) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.sizes = append(f.sizes, size)
	return nil
}

// Wait blocks until Exit, Drop or a closed connection.
//
//	err := shell.Wait()
func (f *FakeShell) Wait() error {
	<-f.ended
	return f.err
}

func (f *FakeShell) end(err error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	select {
	case <-f.ended:
		return
	default:
	}
	f.err = err
	close(f.ended)
	_ = f.remote.Close()
}
