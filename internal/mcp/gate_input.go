package mcp

import (
	"cmp"
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

const (
	// maxInputRequests is how often one call asks the user, each time with the screen
	// as it is by then. The last request that the screen outruns also pauses the
	// session, as one the agent dropped does: a program that never stands still must
	// not fill the window with questions.
	maxInputRequests = 3
	// withdrawInterval is for a request that was not in the queue yet when the screen
	// changed.
	withdrawInterval = 20 * time.Millisecond
)

// InputSessions shows what an input is about and tells when that changed.
// *session.AgentSessions implements it.
//
//	var sessions mcp.InputSessions = session.NewAgentSessions(hosts, hostSessions, registry)
type InputSessions interface {
	OwnedSessions
	LookAtInput(ctx context.Context, owner session.OwnerID, id session.ID, input session.AgentInput) (session.InputView, error)
	AwaitOutdated(ctx context.Context, owner session.OwnerID, view session.InputView) bool
}

// InputApprover asks the user about an input, and takes the question back.
// *approval.Queue implements it.
//
//	var approver mcp.InputApprover = approval.NewQueue()
type InputApprover interface {
	Approver
	WithdrawInput(id session.ID)
}

type inputGate struct {
	sessions InputSessions
	logins   SessionLogins
	approver InputApprover
}

// NewInputGate returns the gate that asks the user about every send_input, whatever
// the policy of the host, except for Ctrl+C alone. The question shows the end of the
// screen, and an answer holds for that screen only: when it changes, the question is
// taken back and asked again with the new one, which says so. Only the screen of a program
// that draws by itself, such as htop, goes on beside the question (issue #35). It belongs after the
// panic gate and before the approval gate. Unless the session is logged in as root, it
// refuses a text that would run as another user if a shell read it: the sudo gate asks
// about those, and only about commands. The question says when the input can run as root
// all the same, see rootWarning.
//
//	gates := []mcp.Gate{mcp.NewInputGate(agentSessions, registry, approvals)}
func NewInputGate(sessions InputSessions, logins SessionLogins, approver InputApprover) Gate {
	return inputGate{sessions: sessions, logins: logins, approver: approver}
}

// Pass implements Gate.
func (g inputGate) Pass(ctx context.Context, call ToolCall, next ToolHandler) (ToolOutput, error) {
	input, isInput := call.Input.(SendInputInput)
	if !isInput {
		return next(ctx, call)
	}
	found, err := g.sessions.Find(ctx, session.OwnerID(call.Client), input.SessionID)
	if err != nil {
		return inputAnswer(nil, err)
	}
	attempt := inputAttempt{gate: g, call: call, input: input, next: next}
	output, err := attempt.run(session.WithHandBacks(ctx, found.HandBacks))
	return inputAnswer(output, attempt.orLoss(ctx, err))
}

// inputAttempt is one call on its way through the gate.
type inputAttempt struct {
	gate  inputGate
	call  ToolCall
	input SendInputInput
	next  ToolHandler
}

// orLoss returns why the session is gone in place of err, when that only says that the
// user had the terminal: once they stopped sharing it, there is nothing to wait for
// (issue #22).
func (a inputAttempt) orLoss(ctx context.Context, err error) error {
	if !errors.Is(err, session.ErrUserInControl) && !errors.Is(err, session.ErrHandedBack) {
		return err
	}
	if _, lost := a.gate.sessions.Find(ctx, a.owner(), a.input.SessionID); lost != nil {
		return lost
	}
	return err
}

func (a inputAttempt) run(ctx context.Context) (ToolOutput, error) {
	if a.input.typed().IsInterrupt() {
		a.call.Decide(AllowedByPolicy)
		return a.next(ctx, a.call)
	}
	for asked := 0; ; asked++ {
		view, err := a.look(ctx)
		if err != nil {
			return nil, err
		}
		if asked == maxInputRequests {
			return nil, session.ErrScreenChanged
		}
		output, isOutdated, err := a.ask(ctx, view, asked)
		if !isOutdated {
			return output, err
		}
		if err := a.forgetApproval(ctx); err != nil {
			return nil, err
		}
	}
}

// forgetApproval is for one that counts for nothing, because its screen is gone.
func (a inputAttempt) forgetApproval(ctx context.Context) error {
	a.call.Decide(Undecided)
	return noteRootWarning(ctx, false)
}

// look also has the audit know the input, unless it may be a secret.
func (a inputAttempt) look(ctx context.Context) (session.InputView, error) {
	view, err := a.gate.sessions.LookAtInput(ctx, a.owner(), a.input.SessionID, a.input.typed())
	if unrecorded := noteInput(ctx, a.input, view, err); unrecorded != nil {
		return session.InputView{}, unrecorded
	}
	return view, cmp.Or(err, a.commandRefusal(ctx, view))
}

func (a inputAttempt) owner() session.OwnerID { return session.OwnerID(a.call.Client) }

// ask returns isOutdated when the answer, or the wait for one, counts for nothing
// because the screen changed. An approval can be outdated too: the session layer looks
// once more right before it types.
func (a inputAttempt) ask(ctx context.Context, view session.InputView, asked int) (output ToolOutput, isOutdated bool, err error) {
	request := a.requestFor(view, asked > 0)
	request.Reason = a.rootWarning(ctx, view)
	decision, isOutdated, err := a.askWhileSame(ctx, request, view, asked == maxInputRequests-1)
	if err != nil || isOutdated {
		return nil, isOutdated, err
	}
	if decision.Verdict != approval.Approved {
		return inputNotApproved(a.call, decision), false, nil
	}
	a.call.Decide(approvedBy(decision))
	if err := noteRootWarning(ctx, request.Reason != ""); err != nil {
		return nil, false, err
	}
	output, err = a.next(withInputView(ctx, view), a.call)
	return output, errors.Is(err, session.ErrScreenChanged), err
}

func (a inputAttempt) requestFor(view session.InputView, isRepeated bool) approval.Request {
	summary := approval.InputSummary{
		IsRepeated: isRepeated, Text: a.input.Text, Keys: strings.Join(a.input.typed().KeyNames(), " "),
		Command: boundedField(view.Command), Marked: view.Marked, Screen: view.Screen,
	}
	if view.Asked != nil {
		// The same request a moment later has other figures on the screen.
		summary.Marked, summary.Screen = nil, ""
	}
	return approval.Request{
		Kind: approval.InputKind, SessionID: view.ID, HostID: view.HostID, Text: summary.RequestText(), Screen: view.Asked,
	}
}

// askWhileSame takes the question back as soon as view is outdated. A request that is
// withdrawn may be asked again at once. The last one is dropped instead, which pauses
// the session. An answer that came first stands: an approval is checked again before
// anything is typed.
func (a inputAttempt) askWhileSame(
	ctx context.Context, request approval.Request, view session.InputView, isLast bool,
) (decision approval.Decision, isOutdated bool, err error) {
	asking, stop := context.WithCancel(ctx)
	var watching sync.WaitGroup
	watching.Go(func() {
		isOutdated := a.gate.sessions.AwaitOutdated(asking, a.owner(), view)
		if isOutdated && isLast {
			stop()
		}
		a.withdraw(asking)
	})
	decision, err = a.gate.approver.Ask(asking, request)
	stop()
	watching.Wait()
	// The user can also have taken the terminal. The next look tells.
	isWithdrawn := err == nil && decision.Verdict == approval.Withdrawn
	isDropped := errors.Is(err, context.Canceled) && ctx.Err() == nil
	if isDropped {
		err = nil
	}
	return decision, isWithdrawn || isDropped, err
}

// withdraw does nothing once the question is over.
func (a inputAttempt) withdraw(asking context.Context) {
	for asking.Err() == nil {
		a.gate.approver.WithdrawInput(a.input.SessionID)
		select {
		case <-time.After(withdrawInterval):
		case <-asking.Done():
		}
	}
}

func inputNotApproved(call ToolCall, decision approval.Decision) ToolOutput {
	if decision.Verdict == approval.Expired {
		call.Decide(ApprovalExpired)
		return RunCommandOutput{Status: StatusApprovalTimedOut, Notice: inputExpiredNotice}
	}
	call.Decide(DeniedByUser)
	return withUserMessage(RunCommandOutput{Status: StatusDenied, Notice: inputDeniedNotice}, decision.Message)
}
