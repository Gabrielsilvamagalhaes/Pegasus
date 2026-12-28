package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// rootLogin is the one login that has nothing to escalate to. Any other way to
// write it, such as "root:x", counts as another user and is asked about.
const rootLogin = "root"

type sudoGate struct {
	sessions OwnedSessions
	logins   SessionLogins
	asking   approvalGate
}

// SudoSessions is what the sudo gate knows of the sessions. *session.AgentSessions
// implements it.
//
//	var sessions mcp.SudoSessions = session.NewAgentSessions(hosts, hostSessions, registry)
type SudoSessions interface {
	OwnedSessions
	CommandChecker
}

// NewSudoGate returns the gate that asks the user about every command that can run
// as another user, whatever the policy of the host says, unless the session is
// logged in as root. It belongs after the policy gate, whose decision it takes
// back, and before the approval gate. The approval is of a kind of its own, which
// is never for good. Only for a command approved here does the session layer type
// the saved sudo password.
//
//	gates := []mcp.Gate{policyGate, mcp.NewSudoGate(agentSessions, registry, approvals), approvalGate}
func NewSudoGate(sessions SudoSessions, logins SessionLogins, approver Approver) Gate {
	asking := approvalGate{sessions: sessions, approver: sudoApprover{approver}}
	return sudoGate{sessions: sessions, logins: logins, asking: asking}
}

// Pass implements Gate.
func (g sudoGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isCommand := call.Input.(RunCommandInput)
	if !isCommand || !policy.InvokesOtherUser(input.Command) || isRootLogin(ctx, g.sessions, g.logins, call.Client, input.SessionID) {
		return next(ctx, call)
	}
	call.Decide(Undecided)
	return g.asking.Pass(ctx, call, func(ctx context.Context, call ToolCall) (ToolOutput, error) {
		return next(session.WithApprovedSudo(ctx, input.Command), call)
	})
}

// isRootLogin is false for a session that cannot be found, and for one whose login is not
// known, which loginOf returns as empty: the user is asked.
func isRootLogin(ctx context.Context, sessions OwnedSessions, logins SessionLogins, client ClientID, id session.ID) bool {
	found, err := sessions.Find(ctx, session.OwnerID(client), id)
	if err != nil {
		return false
	}
	login, _ := loginOf(logins, found.ID)
	return login.User == rootLogin
}

// sudoApprover asks what the approval gate asks as the kind of its own, which says
// more than that a command may be hidden. The user reads beforehand when they will have
// to type the password.
type sudoApprover struct{ approver Approver }

// Ask implements Approver.
func (s sudoApprover) Ask(ctx context.Context, request approval.Request) (approval.Decision, error) {
	request.Kind = approval.SudoKind
	request.Reason = sudoReason(policy.IsSoleSudo(request.Text), request.Reason == approval.SudoTicketLeft)
	return s.approver.Ask(ctx, request)
}

func sudoReason(isSole, isTicketLeft bool) approval.Reason {
	switch {
	case isSole && isTicketLeft:
		return approval.SudoTicketLeft
	case isTicketLeft:
		return approval.SudoNotAloneTicketLeft
	case isSole:
		return ""
	default:
		return approval.SudoNotAlone
	}
}
