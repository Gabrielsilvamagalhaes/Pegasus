// Package claudecodetest holds the fakes of package claudecode.
package claudecodetest

import (
	"context"
	"os/exec"
	"strings"
)

// Reply is what one command answers.
type Reply struct {
	Output string
	Err    error
}

// FakeCommandRunner runs nothing. It finds the names in Paths, answers each
// command line with its Reply and records what ran.
//
//	runner := &claudecodetest.FakeCommandRunner{Paths: map[string]string{"claude": "/bin/claude"}}
type FakeCommandRunner struct {
	// Paths maps a name given to LookPath to the executable it stands for.
	Paths map[string]string
	// Replies is keyed by the arguments joined with spaces. A command without
	// one succeeds in silence.
	Replies map[string]Reply
	// AfterRun is keyed like Replies and runs once the command answered, to
	// change what the next one finds.
	AfterRun map[string]func()
	Ran      []string
	// Answer is what Ask returns.
	Answer Reply
}

// LookPath answers from Paths.
//
//	path, err := runner.LookPath("claude")
func (f *FakeCommandRunner) LookPath(name string) (string, error) {
	if path, ok := f.Paths[name]; ok {
		return path, nil
	}
	return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
}

// Ask answers with Answer.
//
//	output, err := runner.Ask(ctx, "/bin/claude", "{}\n", "-p")
func (f *FakeCommandRunner) Ask(context.Context, string, string, ...string) (string, error) {
	return f.Answer.Output, f.Answer.Err
}

// Run records the command and answers from Replies.
//
//	output, err := runner.Run(ctx, "/bin/claude", "mcp", "get", "pegasus")
func (f *FakeCommandRunner) Run(_ context.Context, path string, args ...string) (string, error) {
	line := strings.Join(args, " ")
	f.Ran = append(f.Ran, path+" "+line)
	reply := f.Replies[line]
	if after := f.AfterRun[line]; after != nil {
		after()
	}
	return reply.Output, reply.Err
}
