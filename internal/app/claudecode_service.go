package app

import (
	"context"
	"log/slog"
	"os"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
)

// codeClaudeCodeUnknown covers what carries no code of its own. It is
// translated under errors in locales/en/claudecode.json, as are the codes
// package claudecode brings.
const codeClaudeCodeUnknown ErrorCode = "claudecode.unknown"

// claudeCodeRegistrar is the part of claudecode.Client this service uses.
type claudeCodeRegistrar interface {
	Registration(ctx context.Context) (claudecode.Registration, error)
	Register(ctx context.Context) error
	Unregister(ctx context.Context) error
}

// connectedAgents is the part of mcp.Server that counts the agents.
type connectedAgents interface {
	ClientCount() int
}

// ClaudeCodeService is the frontend's button that connects Claude Code to
// Pegasus.
//
//	service := NewClaudeCodeService(newClaudeCodeClient(), deps.agentServer)
type ClaudeCodeService struct {
	registrar claudeCodeRegistrar
	agents    connectedAgents
}

// NewClaudeCodeService returns the service.
//
//	application.NewService(NewClaudeCodeService(newClaudeCodeClient(), deps.agentServer))
func NewClaudeCodeService(registrar claudeCodeRegistrar, agents connectedAgents) *ClaudeCodeService {
	return &ClaudeCodeService{registrar: registrar, agents: agents}
}

// newClaudeCodeClient runs the real `claude`. Without the path of the
// application the relay is searched in PATH alone.
func newClaudeCodeClient() *claudecode.Client {
	executable, err := os.Executable()
	if err != nil {
		slog.Warn("executable_path_unknown", "error", err.Error())
	}
	return claudecode.NewClient(claudecode.ExecRunner{}, executable)
}

// Registration returns whether Pegasus is registered in Claude Code. It runs
// `claude`, so ask on demand and not in a loop.
//
//	registration, err := service.Registration(ctx)
func (c *ClaudeCodeService) Registration(ctx context.Context) (claudecode.Registration, error) {
	registration, err := c.registrar.Registration(ctx)
	if err != nil {
		return registration, codeError(err, claudeCodeFailureCode)
	}
	return registration, nil
}

// Register adds the relay to Claude Code.
//
//	err := service.Register(ctx)
func (c *ClaudeCodeService) Register(ctx context.Context) error {
	if err := c.registrar.Register(ctx); err != nil {
		return codeError(err, claudeCodeFailureCode)
	}
	slog.Info("claude_code_registered")
	return nil
}

// Unregister removes the registration from Claude Code.
//
//	err := service.Unregister(ctx)
func (c *ClaudeCodeService) Unregister(ctx context.Context) error {
	if err := c.registrar.Unregister(ctx); err != nil {
		return codeError(err, claudeCodeFailureCode)
	}
	slog.Info("claude_code_unregistered")
	return nil
}

// AgentConnected reports whether an agent is connected now. It is cheap.
//
//	connected := service.AgentConnected()
func (c *ClaudeCodeService) AgentConnected() bool { return c.agents.ClientCount() > 0 }

func claudeCodeFailureCode(error) ErrorCode { return codeClaudeCodeUnknown }
