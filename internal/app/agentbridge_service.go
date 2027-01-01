package app

import (
	"context"
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// codeAgentAccessStorage is translated under errors in
// locales/en/agentaccess.json. A host that is gone brings its code from
// package host.
const codeAgentAccessStorage ErrorCode = "agentaccess.storage"

// newAgentServer builds the MCP server out of the lists below. It comes last
// in composeDependencies: a tool may need any other dependency.
func newAgentServer(deps dependencies) *mcp.Server {
	return mcp.NewServer(mcp.Setup{
		Tools:     agentTools(deps),
		Gates:     agentGates(deps),
		Observers: agentObservers(deps),
	})
}

// agentTools lists what the agent can call, one line per tool.
func agentTools(deps dependencies) []mcp.Tool {
	return []mcp.Tool{
		mcp.NewListHostsTool(deps.hosts),
		mcp.NewOpenSessionTool(deps.agentSessions),
		mcp.NewListSessionsTool(deps.agentSessions),
		mcp.NewCloseSessionTool(deps.agentSessions),
		mcp.NewRunCommandTool(deps.agentSessions),
		mcp.NewRunCommandOutputTool(deps.agentSessions),
		mcp.NewReadScreenTool(deps.agentSessions),
		mcp.NewSendInputTool(deps.agentSessions),
		mcp.NewUploadFileTool(),
		mcp.NewDownloadFileTool(),
		mcp.NewEditFileTool(),
		mcp.NewListDatabasesTool(deps.agentDatabases),
		mcp.NewListTablesTool(deps.agentDatabases),
		mcp.NewDescribeTableTool(deps.agentDatabases),
		mcp.NewQueryDatabaseTool(deps.agentDatabases),
	}
}

// agentGates lists what every tool call goes through, one line per gate, the
// outermost first. The order is in docs/adr/0001.
func agentGates(deps dependencies) []mcp.Gate {
	approver := mcp.NewAutoModeApprover(deps.approvals, deps.registry, deps.hosts)
	return []mcp.Gate{
		mcp.NewAuditGate(deps.journal, deps.registry, deps.agentSessions),
		mcp.NewDatabaseAuditGate(deps.journal, deps.agentDatabases),
		deps.panicGate,
		deps.agentRules,
		mcp.NewFreeTabGate(deps.hosts),
		mcp.NewControlGate(deps.agentSessions),
		mcp.NewPolicyGate(deps.agentSessions, deps.registry, deps.hosts),
		mcp.NewSudoGate(deps.agentSessions, deps.registry, approver),
		newTransferGate(deps, approver),
		mcp.NewInputGate(deps.agentSessions, deps.registry, approver),
		mcp.NewDatabaseGate(deps.agentDatabases, deps.approvals, deps.agentSessions),
		mcp.NewApprovalGate(deps.agentSessions, approver),
	}
}

// agentObservers lists who hears about agents coming and going, one line each.
func agentObservers(deps dependencies) []mcp.ClientObserver {
	return []mcp.ClientObserver{
		mcp.NewSessionReleaser(deps.agentSessions),
		deps.clientNews,
		deps.agentRules,
	}
}

// agentServer is the part of mcp.Server this service runs.
type agentServer interface {
	Serve(ctx context.Context, listener net.Listener) error
	ClientCount() int
}

// agentAccess is the part of host.Repository that holds the switch.
type agentAccess interface {
	AgentAllowed(ctx context.Context, id host.ID) (bool, error)
	SetAgentAllowed(ctx context.Context, id host.ID, allowed bool) error
}

// AgentBridgeStatus says whether agents can connect and how many did.
//
//	status := AgentBridgeStatus{Listening: true, Clients: 1}
type AgentBridgeStatus struct {
	Listening bool `json:"listening"`
	Clients   int  `json:"clients"`
}

// AgentBridgeService runs the MCP server while the application is open, and is
// the frontend's access to the "allow agent" switch of each host.
//
//	service := NewAgentBridgeService(server, hosts, agentsocket.DefaultPath())
type AgentBridgeService struct {
	server     agentServer
	access     agentAccess
	socketPath string

	listening atomic.Bool
	stop      context.CancelFunc
	stopped   chan struct{}
}

// NewAgentBridgeService returns the service. Nothing listens before Wails
// calls ServiceStartup.
//
//	application.NewService(NewAgentBridgeService(deps.agentServer, deps.hosts, agentsocket.DefaultPath()))
func NewAgentBridgeService(server agentServer, access agentAccess, socketPath string) *AgentBridgeService {
	return &AgentBridgeService{server: server, access: access, socketPath: socketPath}
}

// ServiceStartup opens the agent socket. Wails calls it. A socket that cannot
// be opened, for instance because a second Pegasus is running, is not an error
// here: Wails would quit, and the terminal works without an agent.
//
//	err := service.ServiceStartup(ctx, options)
func (a *AgentBridgeService) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	listener, err := agentsocket.Listen(ctx, a.socketPath)
	if err != nil {
		slog.Error("agent_bridge_unavailable", "error", err.Error())
		return nil
	}
	ctx, a.stop = context.WithCancel(ctx)
	a.stopped = make(chan struct{})
	a.listening.Store(true)
	go a.serve(ctx, listener)
	return nil
}

func (a *AgentBridgeService) serve(ctx context.Context, listener net.Listener) {
	defer close(a.stopped)
	defer a.listening.Store(false)
	if err := a.server.Serve(ctx, listener); err != nil {
		slog.Error("agent_bridge_failed", "error", err.Error())
	}
}

// ServiceShutdown disconnects every agent, removes the socket and waits for
// both. Wails calls it.
//
//	err := service.ServiceShutdown()
func (a *AgentBridgeService) ServiceShutdown() error {
	if a.stop == nil {
		return nil
	}
	a.stop()
	<-a.stopped
	return nil
}

// BridgeStatus returns whether agents can connect and how many are connected.
//
//	status := service.BridgeStatus()
func (a *AgentBridgeService) BridgeStatus() AgentBridgeStatus {
	return AgentBridgeStatus{Listening: a.listening.Load(), Clients: a.server.ClientCount()}
}

// AgentAllowed reports whether the user lets the agent use the host.
//
//	allowed, err := service.AgentAllowed(ctx, id)
func (a *AgentBridgeService) AgentAllowed(ctx context.Context, id host.ID) (bool, error) {
	allowed, err := a.access.AgentAllowed(ctx, id)
	if err != nil {
		return false, codeError(err, agentAccessFailureCode)
	}
	return allowed, nil
}

// SetAgentAllowed turns the "allow agent" switch of a host on or off.
//
//	err := service.SetAgentAllowed(ctx, id, true)
func (a *AgentBridgeService) SetAgentAllowed(ctx context.Context, id host.ID, allowed bool) error {
	if err := a.access.SetAgentAllowed(ctx, id, allowed); err != nil {
		return codeError(err, agentAccessFailureCode)
	}
	slog.Info("agent_access_changed", "host_id", id, "allowed", allowed)
	return nil
}

// agentAccessFailureCode covers what carries no code of its own: the database.
func agentAccessFailureCode(error) ErrorCode { return codeAgentAccessStorage }
