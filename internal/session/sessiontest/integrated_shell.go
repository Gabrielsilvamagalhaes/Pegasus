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

const fakePrompt = "\x1b[?2004h$ "

// FakeDirectory is where a FakeIntegratedShell always is, and every line of the
// user in it ends with 0.
//
//	if mark.Directory != sessiontest.FakeDirectory { t.Error("another directory") }
const FakeDirectory = "/home/fake"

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
	hangs bool
	key   string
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
	for f.hangs && !f.ended {
		f.more.Wait()
	}
	if f.ended {
		return 0, errors.New("fake shell already ended")
	}
	f.all.Write(keys)
	f.more.Broadcast()
	return f.typed.Write(keys)
}

// Hang has every Write wait until Resume, as a server does that takes nothing in.
//
//	shell.Hang()
//	defer shell.Resume()
func (f *FakeIntegratedShell) Hang() { f.setHangs(true) }

// Resume ends Hang.
//
//	shell.Resume()
func (f *FakeIntegratedShell) Resume() { f.setHangs(false) }

func (f *FakeIntegratedShell) setHangs(hangs bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.hangs = hangs
	f.more.Broadcast()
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
		line, ok := f.readUntil("\r", "\x18\x1f", "\x03")
		switch {
		case !ok:
			return
		case strings.HasSuffix(line, "\x18\x1f"):
			f.takeCommand()
		case strings.HasSuffix(line, "\x03"):
			f.prompt()
		case strings.Contains(line, "__pegasus_script"):
			f.load(line)
		default:
			f.runLine(line)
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
	}
	f.prompt()
}

// runLine takes a line of the user, and shows it as the output. An empty one runs
// nothing.
func (f *FakeIntegratedShell) runLine(line string) {
	if key := f.Key(); key != "" && line != "\r" {
		f.Print("\x1b]133;S;aid=" + key + "\x07")
	}
	f.Print(line + "\n")
	f.prompt()
}

// prompt says that the prompt is clean unless keys wait. One the shell makes
// nothing of, such as Ctrl+D, waits forever.
func (f *FakeIntegratedShell) prompt() {
	if key := f.Key(); key != "" {
		f.Print(fmt.Sprintf("\x1b]133;A;%d;exit=0;dir=%s;aid=%s\x07", f.cleanness(), FakeDirectory, key))
	}
	f.Print(fakePrompt)
}

func (f *FakeIntegratedShell) cleanness() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.typed.Len() > 0 {
		return 0
	}
	return 1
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
	code := f.run(decodeCommand(encoded), f.Print)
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
// the first of them, or false when the shell ended.
func (f *FakeIntegratedShell) readUntil(ends ...string) (string, bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for !f.ended {
		if length := lengthUntil(f.typed.Bytes(), ends); length > 0 {
			return string(f.typed.Next(length)), true
		}
		f.more.Wait()
	}
	return "", false
}

// lengthUntil returns 0 when there is no end yet.
func lengthUntil(typed []byte, ends []string) int {
	length := 0
	for _, end := range ends {
		at := bytes.Index(typed, []byte(end))
		if at >= 0 && (length == 0 || at+len(end) < length) {
			length = at + len(end)
		}
	}
	return length
}

// FakeIntegratedServer gives every connection a FakeIntegratedShell of its own.
// Fields are set before the first connection.
//
//	registry := session.NewRegistry(&sessiontest.FakeIntegratedServer{Run: run}, observer)
type FakeIntegratedServer struct {
	Run FakeCommand
	// LoginShell is the answer about the login shell, /bin/bash when empty.
	LoginShell string
	// AboutTerminal is what the server also says to every question beside the
	// shell, such as which program reads the terminal.
	AboutTerminal string
	// SudoStays has sudo keep the password it was given, whoever asks it to forget. Use
	// KeepSudo once there is a connection.
	SudoStays bool
	// Meanwhile, if set, runs while a question beside the shell is on its way.
	Meanwhile func(question string)

	mutex     sync.Mutex
	shells    []*FakeIntegratedShell
	questions []string
}

// Questions returns what was asked beside the shells of all connections so far.
//
//	if len(server.Questions()) != 1 { t.Error("want only the question about the shell") }
func (f *FakeIntegratedServer) Questions() []string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]string(nil), f.questions...)
}

func (f *FakeIntegratedServer) noteQuestion(command string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.questions = append(f.questions, command)
}

// Dial implements session.SSHDialer.
//
//	connection, err := server.Dial(ctx, target, credential)
func (f *FakeIntegratedServer) Dial(context.Context, ssh.Target, ssh.Credential) (ssh.Connection, error) {
	loginShell := f.LoginShell
	if loginShell == "" {
		loginShell = "/bin/bash"
	}
	answer := "welcome\npegasus-shell:" + loginShell + "\n" + f.AboutTerminal
	shell := NewFakeIntegratedShell(f.Run)
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.shells = append(f.shells, shell)
	info := &sshtest.FakeConnection{ExecOutput: answer}
	return integratedConnection{FakeConnection: info, shell: shell, server: f}, nil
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
	shell  *FakeIntegratedShell
	server *FakeIntegratedServer
}

// Exec implements ssh.Connection.
func (i integratedConnection) Exec(ctx context.Context, command string) (string, error) {
	i.server.noteQuestion(command)
	if i.server.Meanwhile != nil {
		i.server.Meanwhile(command)
	}
	answer, err := i.FakeConnection.Exec(ctx, command)
	return answer + i.server.aboutTicket(), err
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
