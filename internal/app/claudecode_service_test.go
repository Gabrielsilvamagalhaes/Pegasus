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
		Replies: map[string]claudecodetest.Reply{"mcp get pegasus": {
			Output: "pegasus:\n  Scope: User config\n  Type: stdio\n  Command: /bin/pegasus-mcp\n  Args:",
		}},
	}
	service, ctx := claudeCodeServiceOver(runner), context.Background()
	if err := errors.Join(service.Register(ctx), service.Unregister(ctx)); err != nil {
		t.Fatalf("error = %v", err)
	}
	if got := service.Registration(ctx); got.State != claudecode.StateRegistered || len(runner.Ran) != 4 {
		t.Errorf("Registration() = %+v after %q", got, runner.Ran)
	}
}

func TestClaudeCodeServiceCodesEveryFailure(t *testing.T) {
	runner := &claudecodetest.FakeCommandRunner{
		Paths:   map[string]string{"claude": "/bin/claude"},
		Replies: map[string]claudecodetest.Reply{"mcp get pegasus": {Output: "boom", Err: errors.New("exit status 1")}},
	}
	service, ctx := claudeCodeServiceOver(runner), context.Background()
	for err, want := range map[error]ErrorCode{
		service.Unregister(ctx):      "claudecode.changed",
		service.Register(ctx):        "claudecode.relay_missing",
		service.Replace(ctx, "/old"): "claudecode.relay_missing",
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
