package update

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unicode"
)

const (
	outputLimit = 4096
	lineLimit   = 12
)

// ExecRunner runs real processes.
//
//	installer := update.NewInstaller(update.ExecRunner{})
type ExecRunner struct{}

// Exists tells whether there is a file at path.
//
//	hasPkexec := update.ExecRunner{}.Exists("/usr/bin/pkexec")
func (ExecRunner) Exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

// Run starts program in a session of its own and waits for it. It prints to a
// file and not to a pipe: apt that outlives Pegasus would be killed by its next
// line on a pipe that nobody reads, and leave the package half installed.
//
//	exit, err := update.ExecRunner{}.Run(ctx, program)
func (ExecRunner) Run(ctx context.Context, program Program) (ProgramExit, error) {
	output, err := os.CreateTemp("", "pegasus-install-*")
	if err != nil {
		return ProgramExit{}, fmt.Errorf("create a file for the output of %s: %w", program.Path, err)
	}
	defer func() { _ = output.Close() }()
	// It lives on without a name for as long as it is open.
	_ = os.Remove(output.Name())
	command := exec.CommandContext(ctx, program.Path, program.Args...)
	command.Dir, command.Env = "/", program.Env
	command.Stdout, command.Stderr = output, output
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return command.Process.Signal(syscall.SIGTERM) }
	err = command.Run()
	if err != nil && ctx.Err() != nil {
		return ProgramExit{}, fmt.Errorf("run %s: %w", program.Path, ctx.Err())
	}
	if _, hasExited := errors.AsType[*exec.ExitError](err); err != nil && !hasExited {
		return ProgramExit{}, fmt.Errorf("run %s: %w", program.Path, err)
	}
	return ProgramExit{Code: command.ProcessState.ExitCode(), Output: endOf(output)}, nil
}

// endOf returns the last lines of a file.
func endOf(file *os.File) string {
	info, err := file.Stat()
	if err != nil {
		return ""
	}
	start := max(0, info.Size()-outputLimit)
	text, _ := io.ReadAll(io.NewSectionReader(file, start, outputLimit))
	return lastLines(string(text))
}

// lastLines returns the end of what a program printed, ready to be shown: without
// controls, and of a line that was drawn over itself what it showed last.
func lastLines(text string) string {
	lines := strings.Split(strings.TrimSpace(strings.ToValidUTF8(text, "")), "\n")
	lines = lines[max(0, len(lines)-lineLimit):]
	for i, line := range lines {
		line = strings.TrimRight(line, "\r")
		lines[i] = strings.Map(dropControl, line[strings.LastIndex(line, "\r")+1:])
	}
	return strings.Join(lines, "\n")
}

func dropControl(letter rune) rune {
	if unicode.IsControl(letter) {
		return -1
	}
	return letter
}
