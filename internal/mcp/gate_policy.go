package mcp

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// OwnedSessions finds a session of an agent client. *session.AgentSessions
// implements it.
//
//	var owned mcp.OwnedSessions = session.NewAgentSessions(hosts, hostSessions, registry)
type OwnedSessions interface {
	Find(ctx context.Context, owner session.OwnerID, id session.ID) (session.AgentSession, error)
}

// SessionLogins tells what each live session is logged in to.
// *session.Registry implements it.
//
//	var logins mcp.SessionLogins = session.NewRegistry(dialer, observer)
type SessionLogins interface {
	List() []session.Entry
}

// SessionPolicies reads the policy of a host for a session with that login.
// *host.Repository implements it.
//
//	var policies mcp.SessionPolicies = host.NewRepository(database)
type SessionPolicies interface {
	SessionPolicy(ctx context.Context, id host.ID, login ssh.Target) (policy.Policy, error)
}

type policyGate struct {
	sessions OwnedSessions
	logins   SessionLogins
	policies SessionPolicies
}

// NewPolicyGate returns the gate that allows the commands the user lets the
// agent run alone on the host. It reads the policy for every call. It refuses
// nothing: a command it does not allow, or cannot judge, is left to the
// approval gate, which belongs after it.
//
//	gates := []mcp.Gate{mcp.NewPolicyGate(agentSessions, registry, hosts), approvalGate}
func NewPolicyGate(sessions OwnedSessions, logins SessionLogins, policies SessionPolicies) Gate {
	return policyGate{sessions: sessions, logins: logins, policies: policies}
}

// Pass implements Gate.
func (g policyGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isCommand := call.Input.(RunCommandInput)
	if isCommand && g.allows(ctx, call.Client, input) {
		call.Decide(AllowedByPolicy)
	}
	return next(ctx, call)
}

func (g policyGate) allows(ctx context.Context, client ClientID, input RunCommandInput) bool {
	found, err := g.sessions.Find(ctx, session.OwnerID(client), input.SessionID)
	if err != nil {
		return false
	}
	login, isLive := loginOf(g.logins, found.ID)
	if !isLive {
		return false
	}
	chosen, err := g.policies.SessionPolicy(ctx, found.HostID, login)
	if err != nil {
		logUnreadPolicy(found, err)
		return false
	}
	return chosen.Allows(login.User, input.Command)
}

// loginOf returns the login the session was opened with. That of the host may
// have been edited since, and the shell is still the one of the old user.
func loginOf(logins SessionLogins, id session.ID) (login ssh.Target, isLive bool) {
	entries := logins.List()
	index := slices.IndexFunc(entries, func(entry session.Entry) bool { return entry.SessionID == id })
	if index < 0 {
		return ssh.Target{}, false
	}
	entry := entries[index]
	return ssh.Target{Endpoint: ssh.Endpoint{Address: entry.Address, Port: entry.Port}, User: entry.User}, true
}

func logUnreadPolicy(found session.AgentSession, err error) {
	if errors.Is(err, host.ErrLoginChanged) {
		slog.Info("agent_policy_not_applied", "session_id", found.ID, "host_id", found.HostID, "reason", "login changed")
		return
	}
	slog.Warn("agent_policy_unread", "session_id", found.ID, "host_id", found.HostID, "error", err.Error())
}
