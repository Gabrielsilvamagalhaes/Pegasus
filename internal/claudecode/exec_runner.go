package claudecode

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const (
	// outputLimit bounds what is kept of the output of a command.
	outputLimit = 4096
	// answerLimit is for Ask. Claude Code lists its commands and skills there too.
	answerLimit = 4 * 1024 * 1024
	// pipeWait is how long a child of a finished or killed command may keep
	// the output open.
	pipeWait = 2 * time.Second
)

// ExecRunner runs real processes.
//
//	output, err := claudecode.ExecRunner{}.Run(ctx, "/usr/bin/claude", "--version")
type ExecRunner struct{}

// LookPath is exec.LookPath.
//
//	path, err := claudecode.ExecRunner{}.LookPath("claude")
func (ExecRunner) LookPath(name string) (string, error) { return exec.LookPath(name) }

// Run runs the program in a new empty folder. Claude Code takes the folder it
// runs in for a project: in an empty one no project registration hides the
// user's, and as the folder is not trusted `claude mcp get` does not start the
// relay to check it.
//
//	output, err := claudecode.ExecRunner{}.Run(ctx, path, "mcp", "get", "pegasus")
func (ExecRunner) Run(ctx context.Context, path string, args ...string) (string, error) {
	output := &boundedOutput{limit: outputLimit}
	command := exec.CommandContext(ctx, path, args...)
	command.Stdout, command.Stderr = output, output
	err := runInEmptyFolder(command)
	return output.String(), err
}

// Ask runs the program like Run, with input on its stdin, and drops its stderr.
//
//	output, err := claudecode.ExecRunner{}.Ask(ctx, path, "{}\n", "-p")
func (ExecRunner) Ask(ctx context.Context, path, input string, args ...string) (string, error) {
	output := &boundedOutput{limit: answerLimit}
	command := exec.CommandContext(ctx, path, args...)
	command.Stdin, command.Stdout = strings.NewReader(input), output
	err := runInEmptyFolder(command)
	return output.String(), err
}

func runInEmptyFolder(command *exec.Cmd) error {
	folder, err := os.MkdirTemp("", "pegasus-claude-*")
	if err != nil {
		return fmt.Errorf("create a folder to run %s in: %w", command.Path, err)
	}
	defer func() { _ = os.RemoveAll(folder) }()
	command.Dir, command.WaitDelay = folder, pipeWait
	killWithChildren(command)
	err = command.Run()
	// ErrWaitDelay means the program succeeded and left a child behind.
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}

// killWithChildren gives the command a process group of its own and makes the
// end of its context kill all of it: killing `claude` alone would leave the
// processes it started running.
func killWithChildren(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error {
		err := syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
		if errors.Is(err, syscall.ESRCH) {
			return os.ErrProcessDone
		}
		return err
	}
}

// boundedOutput keeps the first limit bytes and drops the rest. exec uses one
// pipe when stdout and stderr are the same writer, so it needs no lock.
type boundedOutput struct {
	kept  []byte
	limit int
}

func (b *boundedOutput) Write(chunk []byte) (int, error) {
	room := min(len(chunk), b.limit-len(b.kept))
	b.kept = append(b.kept, chunk[:room]...)
	return len(chunk), nil
}

// String returns the kept text, without a character the limit cut in half.
func (b *boundedOutput) String() string {
	return strings.TrimSpace(strings.ToValidUTF8(string(b.kept), ""))
}
