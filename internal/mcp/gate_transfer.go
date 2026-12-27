package mcp

import (
	"context"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// TransferSessions finds the session of a transfer and tells when it ends.
// *session.AgentSessions implements it.
//
//	var sessions mcp.TransferSessions = session.NewAgentSessions(hosts, hostSessions, registry)
type TransferSessions interface {
	OwnedSessions
	CommandChecker
}

// TransferRemotes reaches the files of the server of a session.
// transfer.SessionRemotes implements it.
//
//	var remotes mcp.TransferRemotes = transfer.NewSessionRemotes(registry)
type TransferRemotes interface {
	Open(ctx context.Context, id session.ID) (transfer.RemoteFiles, error)
}

type transferGate struct {
	sessions TransferSessions
	remotes  TransferRemotes
	local    transfer.Files
	approver Approver

	mutex sync.Mutex
	// busy holds the sessions with a transfer in progress.
	busy map[session.ID]bool
}

// transferCall is what the two tools have in common.
type transferCall struct {
	sessionID session.ID
	request   transfer.Request
}

// NewTransferGate returns the gate that asks the user about every transfer,
// whatever the policy of the host. It opens both ends first, so that what is
// shown is what gets copied. It belongs right before the approval gate.
//
//	gates := []mcp.Gate{mcp.NewTransferGate(agentSessions, remotes, local, approvals)}
func NewTransferGate(sessions TransferSessions, remotes TransferRemotes, local transfer.Files, approver Approver) Gate {
	return &transferGate{sessions: sessions, remotes: remotes, local: local, approver: approver, busy: map[session.ID]bool{}}
}

func transferCallOf(input ToolInput) (transferCall, bool) {
	switch asked := input.(type) {
	case UploadFileInput:
		return transferCall{sessionID: asked.SessionID, request: transfer.Request{
			Direction: transfer.Upload, LocalPath: asked.LocalPath, RemotePath: asked.RemotePath,
		}}, true
	case DownloadFileInput:
		return transferCall{sessionID: asked.SessionID, request: transfer.Request{
			Direction: transfer.Download, LocalPath: asked.LocalPath, RemotePath: asked.RemotePath,
		}}, true
	default:
		return transferCall{}, false
	}
}

// Pass implements Gate.
func (g *transferGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	asked, isTransfer := transferCallOf(call.Input)
	if !isTransfer {
		return next(ctx, call)
	}
	if !g.reserve(asked.sessionID) {
		return nil, &AgentError{Message: transferBusyText}
	}
	defer g.free(asked.sessionID)
	found, err := g.sessions.Find(ctx, session.OwnerID(call.Client), asked.sessionID)
	if err != nil {
		return nil, ownedSessionFailure(err)
	}
	if found.Control == session.ControllerUser {
		return TransferOutput{Status: StatusUserInControl, Notice: transferControlNotice}, nil
	}
	return g.plan(ctx, call, next, asked, found)
}

// plan keeps both ends open from before the question until the tool returned.
func (g *transferGate) plan(
	ctx context.Context, call ToolCall, next ToolHandler, asked transferCall, found session.AgentSession,
) (ToolOutput, error) {
	remote, err := g.remotes.Open(ctx, found.ID)
	if err != nil {
		slog.Warn("agent_transfer_unavailable", "client_id", call.Client, "session_id", found.ID, "error", err.Error())
		return nil, &AgentError{Message: noSFTPText}
	}
	defer func() { _ = remote.Close() }()
	plan, err := transfer.Open(ctx, asked.request, g.local, remote)
	if err != nil {
		slog.Info("agent_transfer_refused", "client_id", call.Client, "session_id", found.ID, "error", err.Error())
		return nil, prepareFailure(asked.request, err)
	}
	defer func() { _ = plan.Close() }()
	if err := describeTransfer(ctx, plan, found.HostName); err != nil {
		return nil, &AgentError{Message: unrecordedTransferText}
	}
	return g.ask(ctx, call, next, plan, found)
}

func (g *transferGate) ask(
	ctx context.Context, call ToolCall, next ToolHandler, plan *transfer.Plan, found session.AgentSession,
) (ToolOutput, error) {
	asking := approvalGate{sessions: g.sessions, approver: g.approver}
	decision, err := asking.askWhileOpen(ctx, approval.Request{
		Kind: approval.TransferKind, SessionID: found.ID, HostID: found.HostID, Text: transferSummary(plan, found.HostName).Text(),
	})
	if err != nil {
		return nil, transferApprovalFailure(err)
	}
	if decision.Verdict != approval.Approved {
		return transferNotApproved(call, decision)
	}
	call.Decide(ApprovedByUser)
	if refusal, err := g.changedSince(ctx, call.Client, found); refusal != nil || err != nil {
		return refusal, err
	}
	return next(context.WithValue(ctx, plannedKey{}, plannedTransfer{input: call.Input, plan: plan}), call)
}

// changedSince looks at the session again, as the user may have taken minutes:
// the host may be switched off, or the terminal taken.
func (g *transferGate) changedSince(ctx context.Context, client ClientID, before session.AgentSession) (ToolOutput, error) {
	found, err := g.sessions.Find(ctx, session.OwnerID(client), before.ID)
	switch {
	case err != nil:
		return nil, ownedSessionFailure(err)
	case found.Control == session.ControllerUser:
		return TransferOutput{Status: StatusUserInControl, Notice: transferControlNotice}, nil
	case found.HandBacks != before.HandBacks:
		return TransferOutput{Status: StatusHandedBack, Notice: transferControlNotice}, nil
	default:
		return nil, nil
	}
}

func (g *transferGate) reserve(id session.ID) bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if g.busy[id] {
		return false
	}
	g.busy[id] = true
	return true
}

func (g *transferGate) free(id session.ID) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	delete(g.busy, id)
}

// transferSummary shows the local path as resolved and the remote one as sent.
func transferSummary(plan *transfer.Plan, hostName string) approval.TransferSummary {
	return approval.TransferSummary{
		Direction: string(plan.Direction), From: plan.Source.Path(), To: plan.Destination.Path(),
		Size: plan.Source.Size(), Overwrites: plan.Destination.Exists(), HostName: hostName,
	}
}
