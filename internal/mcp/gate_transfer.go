package mcp

import (
	"context"
	"errors"
	"log/slog"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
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
	// SessionLoss is closed when the session stops belonging to owner.
	SessionLoss(owner session.OwnerID, id session.ID) <-chan struct{}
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
	local    transfer.FolderFiles
	approver Approver
	history  TransferHistory
	copies   *transfer.FolderCopies

	limits transferTimes

	mutex sync.Mutex
	// busy holds the sessions with a transfer in progress.
	busy map[session.ID]bool
}

// transferCall is what the tools have in common.
type transferCall struct {
	sessionID session.ID
	request   transfer.Request
	// edit is the input of edit_file, which has no file on this computer.
	edit *EditFileInput
}

// NewTransferGate returns the gate that asks the user about every transfer,
// whatever the policy of the host; in auto mode, NewAutoModeApprover answers for them. It opens both ends first, so that what is
// shown is what gets copied. What a transfer changes on a server goes to history before it
// is done (issue #91), and folders that are on their way are in copies, where the user can
// stop them (issue #36). It belongs right before the approval gate.
//
//	gates := []mcp.Gate{mcp.NewTransferGate(agentSessions, remotes, local, approvals, history, copies)}
func NewTransferGate(
	sessions TransferSessions, remotes TransferRemotes, local transfer.FolderFiles, approver Approver,
	history TransferHistory, copies *transfer.FolderCopies,
) Gate {
	return &transferGate{
		sessions: sessions, remotes: remotes, local: local, approver: approver, history: history, copies: copies,
		limits: defaultTransferTimes, busy: map[session.ID]bool{},
	}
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
	case EditFileInput:
		return transferCall{sessionID: asked.SessionID, edit: &asked, request: transfer.Request{
			Direction: transfer.Edit, RemotePath: asked.RemotePath,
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
	attempt := &transferAttempt{gate: g, call: call, next: next, request: asked.request, edit: asked.edit}
	if refusal, err := attempt.find(ctx, asked.sessionID); refusal != nil || err != nil {
		return refusal, err
	}
	// After Find: "busy" would tell another client that the session exists, and its
	// call would hold up those of the owner (issue #23).
	if !g.reserve(asked.sessionID) {
		return nil, &AgentError{Message: transferBusyText}
	}
	defer g.free(asked.sessionID)
	running, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	attempt.stop = stop
	return attempt.run(running)
}

// transferAttempt is one call on its way through the gate. stop ends its context
// with the reason, which the agent is told.
type transferAttempt struct {
	gate    *transferGate
	call    ToolCall
	next    ToolHandler
	request transfer.Request
	edit    *EditFileInput
	// change is what happens to a file of the server, nil for a download.
	change *fileChange
	// batch is the copy of the folder that the file is in, if any.
	batch changeBatch
	found session.AgentSession
	stop  context.CancelCauseFunc
	// lost is closed when the session is not the one of the client anymore.
	lost <-chan struct{}
}

// find notes the session as it is now. The event comes first, so that no loss falls in
// between.
func (a *transferAttempt) find(ctx context.Context, id session.ID) (refusal ToolOutput, err error) {
	owner := session.OwnerID(a.call.Client)
	a.lost = a.gate.sessions.SessionLoss(owner, id)
	a.found, err = a.gate.sessions.Find(ctx, owner, id)
	if err != nil {
		return nil, ownedSessionFailure(err)
	}
	if a.found.Control == session.ControllerUser {
		return TransferOutput{Status: StatusUserInControl, Notice: transferControlNotice}, nil
	}
	return nil, nil
}

// run keeps both ends open from before the question until the tool returned.
func (a *transferAttempt) run(ctx context.Context) (ToolOutput, error) {
	opening := a.stopAfter(a.gate.limits.open)
	defer opening.Stop()
	remote, err := a.gate.remotes.Open(ctx, a.found.ID)
	if err != nil {
		slog.Warn("agent_transfer_unavailable", transferLogFields(a.call.Client, a.found.ID, a.request, err)...)
		return nil, prepareFailure(ctx, a.request, err)
	}
	defer func() { _ = remote.Close() }()
	plan, err := a.open(ctx, remote)
	if isOfFolder(a.request, err) {
		opening.Reset(a.gate.limits.openFolder)
		return a.runFolder(ctx, remote, opening)
	}
	if err != nil {
		slog.Info("agent_transfer_refused", transferLogFields(a.call.Client, a.found.ID, a.request, err)...)
		return nil, prepareFailure(ctx, a.request, err)
	}
	defer func() { _ = plan.Close() }()
	opening.Stop()
	return a.runFile(ctx, plan)
}

func (a *transferAttempt) runFile(ctx context.Context, plan *transfer.Plan) (ToolOutput, error) {
	if err := transferEntryOf(ctx).describe(transferText(plan)); err != nil {
		return nil, &AgentError{Message: unrecordedTransferText}
	}
	if refusal, err := a.ask(ctx, a.showChange(a.question(plan))); refusal != nil || err != nil {
		return refusal, err
	}
	return a.copy(ctx, plan)
}

// open returns the plan with both versions of a file of the server read.
func (a *transferAttempt) open(ctx context.Context, remote transfer.Files) (plan *transfer.Plan, err error) {
	if a.edit != nil {
		plan, err = transfer.OpenEdit(ctx, a.request.RemotePath, remote, agentchange.MaxContentBytes, a.edit.rewrite)
	} else {
		plan, err = transfer.Open(ctx, a.request, a.gate.local, remote)
	}
	if err != nil {
		return nil, err
	}
	if err := a.look(ctx, plan); err != nil {
		return nil, errors.Join(err, plan.Close())
	}
	return plan, nil
}

// ask returns nothing once the user approved and the entry in the audit says so.
func (a *transferAttempt) ask(ctx context.Context, request approval.Request) (refusal ToolOutput, err error) {
	asking := approvalGate{sessions: a.gate.sessions, approver: a.gate.approver}
	decision, err := asking.askWhileOpen(ctx, request)
	if err != nil {
		return nil, transferApprovalFailure(err)
	}
	if decision.Verdict != approval.Approved {
		return a.notApproved(ctx, decision)
	}
	a.call.Decide(approvedBy(decision))
	if refusal, err := a.changedSince(ctx); refusal != nil || err != nil {
		return refusal, err
	}
	if err := transferEntryOf(ctx).start(a.call.Decision()); err != nil {
		return nil, &AgentError{Message: unrecordedTransferText}
	}
	return nil, nil
}

func (a *transferAttempt) question(plan *transfer.Plan) approval.Request {
	request := approval.Request{SessionID: a.found.ID, HostID: a.found.HostID}
	if plan.Direction == transfer.Edit {
		request.Kind, request.Text = approval.EditKind, editSummary(plan, a.found.HostName).Text()
		return request
	}
	request.Kind, request.Text = approval.TransferKind, transferSummary(plan, a.found.HostName).Text()
	return request
}

// notApproved tells an agent whose request was withdrawn whether to wait for the
// terminal: there is nothing to wait for once the user stopped sharing it (issue #22).
func (a *transferAttempt) notApproved(ctx context.Context, decision approval.Decision) (ToolOutput, error) {
	if decision.Verdict != approval.Withdrawn {
		return transferNotApproved(a.call, decision)
	}
	_, err := a.gate.sessions.Find(ctx, session.OwnerID(a.call.Client), a.found.ID)
	if errors.Is(err, session.ErrUnknownSession) {
		return nil, ownedSessionFailure(err)
	}
	return transferNotApproved(a.call, decision)
}

// changedSince looks at the session again, as the user may have taken minutes:
// the host may be switched off, or the terminal taken.
func (a *transferAttempt) changedSince(ctx context.Context) (ToolOutput, error) {
	found, err := a.gate.sessions.Find(ctx, session.OwnerID(a.call.Client), a.found.ID)
	switch {
	case err != nil:
		return nil, ownedSessionFailure(err)
	case found.Control == session.ControllerUser:
		return TransferOutput{Status: StatusUserInControl, Notice: transferControlNotice}, nil
	case found.HandBacks != a.found.HandBacks:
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

func editSummary(plan *transfer.Plan, hostName string) approval.EditSummary {
	summary := approval.EditSummary{
		Path: plan.Destination.Path(), Size: plan.Source.Size(), Creates: !plan.Destination.Exists(), HostName: hostName,
	}
	if summary.Path != plan.RemotePath {
		summary.AskedPath = plan.RemotePath
	}
	return summary
}

// transferSummary shows both paths as they really are, and the remote one as sent
// too when a link makes them differ.
func transferSummary(plan *transfer.Plan, hostName string) approval.TransferSummary {
	remote := plan.Source.Path()
	if plan.Direction.ToServer() {
		remote = plan.Destination.Path()
	}
	summary := approval.TransferSummary{
		Direction: string(plan.Direction), From: plan.Source.Path(), To: plan.Destination.Path(),
		Size: plan.Source.Size(), Overwrites: plan.Destination.Exists(), HostName: hostName,
	}
	if remote != plan.RemotePath {
		summary.AskedRemote = plan.RemotePath
	}
	return summary
}
