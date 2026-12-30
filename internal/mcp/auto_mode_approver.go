package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

type autoModeApprover struct {
	InputApprover
	logins   SessionLogins
	policies SessionPolicies
}

// NewAutoModeApprover returns an approver that answers for the user on a host in auto
// mode, and has approver ask them everywhere else. Every gate that asks gets it, so auto
// mode covers what they ask about whatever the policy: sudo, inputs and file transfers.
// The gates keep all of their other checks.
//
// It reads the policy for every request. When that cannot be read, or is for another login
// than that of the session, the user is asked. A command that needs the terminal they took
// is approved too, and waits in approver until a clean prompt shows: nothing is ever typed
// into a program or a line of theirs.
//
//	approver := mcp.NewAutoModeApprover(approvals, registry, hosts)
func NewAutoModeApprover(approver InputApprover, logins SessionLogins, policies SessionPolicies) InputApprover {
	return autoModeApprover{InputApprover: approver, logins: logins, policies: policies}
}

// Ask implements Approver.
func (a autoModeApprover) Ask(ctx context.Context, request approval.Request) (approval.Decision, error) {
	if ctx.Err() != nil || !a.isAutomatic(ctx, request) {
		return a.InputApprover.Ask(ctx, request)
	}
	if !request.ReturnsTerminal {
		return approval.Decision{Verdict: approval.Approved, IsByPolicy: true}, nil
	}
	return a.awaitTerminal(ctx, request)
}

// awaitTerminal asks after all when the user left auto mode while the command waited.
func (a autoModeApprover) awaitTerminal(ctx context.Context, request approval.Request) (approval.Decision, error) {
	approved := request
	approved.IsApproved = true
	decision, err := a.InputApprover.Ask(ctx, approved)
	if err == nil && decision.IsByPolicy && !a.isAutomatic(ctx, request) {
		return a.InputApprover.Ask(ctx, request)
	}
	return decision, err
}

func (a autoModeApprover) isAutomatic(ctx context.Context, request approval.Request) bool {
	login, isLive := loginOf(a.logins, request.SessionID)
	if !isLive {
		return false
	}
	chosen, err := a.policies.SessionPolicy(ctx, request.HostID, login)
	return err == nil && chosen.IsAutomatic()
}

// approvedBy tells the audit who approved a request: the user, or the policy they chose.
func approvedBy(decision approval.Decision) CallDecision {
	if decision.IsByPolicy {
		return AllowedByPolicy
	}
	return ApprovedByUser
}
