package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

// FakeConnectedAgents counts as many agents as its value.
type FakeConnectedAgents int

func (f FakeConnectedAgents) ClientCount() int { return int(f) }

func claudeCodeServiceOver(runner claudecode.CommandRunner) *ClaudeCodeService {
	return NewClaudeCodeService(claudecode.NewClient(runner, "/opt/pegasus"), FakeConnectedAgents(0))
}

func TestClaudeCodeServiceRegistersAndUnregisters(t *testing.T) {
	runner := &claudecodetest.FakeCommandRunner{
		Paths: map[string]string{"claude": "/bin/claude", "pegasus-mcp": "/bin/pegasus-mcp"},
	}
	service, ctx := claudeCodeServiceOver(runner), context.Background()
	if err := errors.Join(service.Register(ctx), service.Unregister(ctx)); err != nil {
		t.Fatalf("error = %v", err)
	}
	registration, err := service.Registration(ctx)
	if err != nil || !registration.Registered || len(runner.Ran) != 3 {
		t.Errorf("Registration() = %+v, %v after %q", registration, err, runner.Ran)
	}
}

func TestClaudeCodeServiceCodesEveryFailure(t *testing.T) {
	runner := &claudecodetest.FakeCommandRunner{
		Paths: map[string]string{"claude": "/bin/claude"},
		Replies: map[string]claudecodetest.Reply{
			"mcp get pegasus":                 {Output: "boom", Err: errors.New("exit status 1")},
			"mcp remove --scope user pegasus": {Output: "boom", Err: errors.New("exit status 1")},
		},
	}
	service, ctx := claudeCodeServiceOver(runner), context.Background()
	_, readErr := service.Registration(ctx)
	for err, want := range map[error]ErrorCode{
		readErr:                 "claudecode.command_failed",
		service.Unregister(ctx): "claudecode.command_failed",
		service.Register(ctx):   "claudecode.relay_missing",
	} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("error = %v, want code %s", err, want)
		}
	}
}

func TestClaudeCodeServiceSaysWhetherAnAgentIsConnected(t *testing.T) {
	for count, want := range map[FakeConnectedAgents]bool{0: false, 2: true} {
		if got := NewClaudeCodeService(nil, count).AgentConnected(); got != want {
			t.Errorf("AgentConnected() with %d = %t", count, got)
		}
	}
}
