package sessiontest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

const (
	fakePrompt = "\x1b[?2004h$ "
	// fakeProcess is the process ID of every fake shell.
	fakeProcess = "4242"
)

var (
	loaderID    = regexp.MustCompile(`133\\;R\\;aid=(\w+)`)
	scriptKey   = regexp.MustCompile(`__pegasus_key=(\w+)`)
	encodedChar = regexp.MustCompile(`\\0([0-7]{3})`)
)

// FakeCommand is what a FakeIntegratedShell runs. It prints with print and
// returns the exit code.
//
//	shell.Run = func(command string, print func(string)) int { print("hi\r\n"); return 0 }
type FakeCommand func(command string, print func(output string)) (exitCode int)

// FakeIntegratedShell speaks the protocol of the shell integration as bash and
// zsh do, without a server: it loads the script, takes commands and marks their
// output. The integration tests run the real script in the real shells.
//
//	server := &sessiontest.FakeIntegratedServer{Run: run}
//	registry := session.NewRegistry(server, observer)
type FakeIntegratedShell struct {
	run    FakeCommand
	output *io.PipeReader
	remote *io.PipeWriter

	mutex sync.Mutex
	// typed is what was not read yet, all everything ever typed.
	typed bytes.Buffer
	all   bytes.Buffer
	more  *sync.Cond
	ended bool
	key   string
	// isBusy is set while a command runs.
	isBusy bool
}

// NewFakeIntegratedShell returns a shell that shows its prompt and runs
// commands with run.
//
//	shell := sessiontest.NewFakeIntegratedShell(run)
//	defer shell.End()
func NewFakeIntegratedShell(run FakeCommand) *FakeIntegratedShell {
	output, remote := io.Pipe()
	shell := &FakeIntegratedShell{run: run, output: output, remote: remote}
	shell.more = sync.NewCond(&shell.mutex)
	go shell.serve()
	return shell
}

// Key returns the ID of the markers of the session, which no program may know.
//
//	forged := "\x1b]133;A;aid=" + shell.Key() + "\x07"
func (f *FakeIntegratedShell) Key() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.key
}

// Typed returns everything that reached the shell.
//
//	if strings.Contains(shell.Typed(), "rm") { t.Error("the command was typed") }
func (f *FakeIntegratedShell) Typed() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.all.String()
}

// Read implements ssh.Shell.
//
//	count, err := shell.Read(buffer)
func (f *FakeIntegratedShell) Read(buffer []byte) (int, error) { return f.output.Read(buffer) }

// Write implements ssh.Shell.
//
//	_, err := shell.Write([]byte("ls\r"))
func (f *FakeIntegratedShell) Write(keys []byte) (int, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.ended {
		return 0, errors.New("fake shell already ended")
	}
	f.all.Write(keys)
	f.more.Broadcast()
	return f.typed.Write(keys)
}

// Resize implements ssh.Shell.
//
//	err := shell.Resize(ssh.WindowSize{Columns: 80, Rows: 24})
func (f *FakeIntegratedShell) Resize(ssh.WindowSize) error { return nil }

// Wait implements ssh.Shell.
//
//	err := shell.Wait()
func (f *FakeIntegratedShell) Wait() error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for !f.ended {
		f.more.Wait()
	}
	return nil
}

// End exits the shell.
//
//	shell.End()
func (f *FakeIntegratedShell) End() {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.ended = true
	f.more.Broadcast()
	_ = f.remote.Close()
}

// Print makes text appear on the terminal.
//
//	shell.Print("a message of another user\r\n")
func (f *FakeIntegratedShell) Print(text string) { _, _ = io.WriteString(f.remote, text) }

func (f *FakeIntegratedShell) serve() {
	f.Print("Welcome\r\n" + fakePrompt)
	for {
		line, ok := f.readUntil("\r", "\x18\x1f")
		switch {
		case !ok:
			return
		case strings.HasSuffix(line, "\x18\x1f"):
			f.takeCommand()
		case strings.Contains(line, "__pegasus_script"):
			f.load(line)
		default:
			f.Print(line + "\n" + fakePrompt)
		}
	}
}

func (f *FakeIntegratedShell) load(loader string) {
	f.Print("echo of the loader\r\n\x1b[?2004l\x1b]133;R;aid=" + loaderID.FindStringSubmatch(loader)[1] + "\x07")
	script, ok := f.readUntil("\n,__pegasus_script_ends\n")
	if !ok {
		return
	}
	if found := scriptKey.FindStringSubmatch(script); found != nil {
		f.mutex.Lock()
		f.key = found[1]
		f.mutex.Unlock()
		f.Print("\x1b]133;P;" + fakeProcess + ";aid=" + found[1] + "\x07")
	}
	f.prompt()
}

func (f *FakeIntegratedShell) setBusy(isBusy bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.isBusy = isBusy
}

// answerIfFree is what the shell does when it gets the signal that asks. A key it
// makes nothing of, such as Ctrl+D, stays unread and keeps it from being free.
func (f *FakeIntegratedShell) answerIfFree() {
	f.mutex.Lock()
	isBusy, isFree, key := f.isBusy, f.typed.Len() == 0, f.key
	f.mutex.Unlock()
	switch {
	case isBusy || key == "":
	case isFree:
		f.Print("\x1b]133;I;1;aid=" + key + "\x07")
	default:
		f.Print("\x1b]133;I;0;aid=" + key + "\x07")
	}
}

func (f *FakeIntegratedShell) prompt() {
	if key := f.Key(); key != "" {
		f.Print("\x1b]133;A;aid=" + key + "\x07")
	}
	f.Print(fakePrompt)
}

func (f *FakeIntegratedShell) takeCommand() {
	f.Print("echo of the trigger\r\n\x1b[?2004l\x1b]133;R;aid=" + f.Key() + "\x07")
	payload, ok := f.readUntil("\n.\n")
	id, text, _ := strings.Cut(strings.TrimSuffix(payload, "\n.\n"), "\n")
	_, encoded, _ := strings.Cut(text, "\n")
	if !ok || id == "" {
		f.prompt()
		return
	}
	f.Print("echo of the payload\r\n\x1b]133;C;aid=" + id + "\x07")
	f.setBusy(true)
	code := f.run(decodeCommand(encoded), f.Print)
	f.setBusy(false)
	f.Print(fmt.Sprintf("\x1b]133;D;%d;aid=%s\x07", code, id))
	f.prompt()
}

func decodeCommand(encoded string) string {
	return encodedChar.ReplaceAllStringFunc(strings.ReplaceAll(encoded, "\n", ""), func(char string) string {
		code, _ := strconv.ParseUint(char[2:], 8, 8)
		return string([]byte{byte(code)})
	})
}

// readUntil waits for one of the ends to be typed and returns what came up to
// it, or false when the shell ended.
func (f *FakeIntegratedShell) readUntil(ends ...string) (string, bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for !f.ended {
		for _, end := range ends {
			if at := bytes.Index(f.typed.Bytes(), []byte(end)); at >= 0 {
				return string(f.typed.Next(at + len(end))), true
			}
		}
		f.more.Wait()
	}
	return "", false
}

// FakeIntegratedServer gives every connection a FakeIntegratedShell of its own.
// Fields are set before the first connection.
//
//	registry := session.NewRegistry(&sessiontest.FakeIntegratedServer{Run: run}, observer)
type FakeIntegratedServer struct {
	Run FakeCommand
	// LoginShell is the answer about the login shell, /bin/bash when empty.
	LoginShell string

	mutex  sync.Mutex
	shells []*FakeIntegratedShell
}

// Dial implements session.SSHDialer.
//
//	connection, err := server.Dial(ctx, target, credential)
func (f *FakeIntegratedServer) Dial(context.Context, ssh.Target, ssh.Credential) (ssh.Connection, error) {
	loginShell := f.LoginShell
	if loginShell == "" {
		loginShell = "/bin/bash"
	}
	shell := NewFakeIntegratedShell(f.Run)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.shells = append(f.shells, shell)
	info := &sshtest.FakeConnection{ExecOutput: "welcome\npegasus-shell:" + loginShell + "\n"}
	return integratedConnection{FakeConnection: info, shell: shell}, nil
}

// Shell returns the shell of a connection, counted from 0.
//
//	server.Shell(0).Print("a message\r\n")
func (f *FakeIntegratedServer) Shell(number int) *FakeIntegratedShell {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.shells[number]
}

type integratedConnection struct {
	*sshtest.FakeConnection
	shell *FakeIntegratedShell
}

// Exec implements ssh.Connection.
func (i integratedConnection) Exec(ctx context.Context, command string) (string, error) {
	if strings.HasPrefix(command, "kill -URG "+fakeProcess+";") {
		i.shell.answerIfFree()
		return "", nil
	}
	return i.FakeConnection.Exec(ctx, command)
}

// OpenShell implements ssh.Connection.
func (i integratedConnection) OpenShell(context.Context, ssh.WindowSize) (ssh.Shell, error) {
	return i.shell, nil
}

// Close implements ssh.Connection.
func (i integratedConnection) Close() error {
	i.shell.End()
	return nil
}
