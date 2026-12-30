package mcp

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// HostPolicies reads the policy of a host. *host.Repository implements it.
//
//	var policies mcp.HostPolicies = host.NewRepository(database)
type HostPolicies interface {
	AgentPolicy(ctx context.Context, id host.ID) (policy.Policy, error)
}

type freeTabGate struct{ policies HostPolicies }

// NewFreeTabGate returns the gate that has open_session leave a tab alone in which the
// user is busy, on a host in auto mode. The agent gets a session of its own there and
// goes on, where it would wait for the user to leave their program.
//
//	gates := []mcp.Gate{mcp.NewFreeTabGate(hosts)}
func NewFreeTabGate(policies HostPolicies) Gate { return freeTabGate{policies: policies} }

// Pass implements Gate.
func (g freeTabGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isOpening := call.Input.(OpenSessionInput)
	if !isOpening {
		return next(ctx, call)
	}
	// A host that is gone is left to the tool, which explains it.
	chosen, err := g.policies.AgentPolicy(ctx, input.HostID)
	if err != nil {
		slog.Info("agent_policy_not_applied", "host_id", input.HostID, "reason", err.Error())
	}
	if err == nil && chosen.IsAutomatic() {
		ctx = session.WithFreeTabsOnly(ctx)
	}
	return next(ctx, call)
}
