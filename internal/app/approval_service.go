package app

import (
	"errors"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of the approvals, translated under errors in
// locales/en/approval.json.
const (
	codeApprovalNotPending ErrorCode = "approval.not_pending"
	codeApprovalFailure    ErrorCode = "approval.unknown"
)

// ApprovalAsked is the payload of "approval:asked": the agent waits for
// AnswerApproval. Parts is the exact text of the request, ready to be shown.
//
//	emit("approval:asked", ApprovalAsked{ID: pending.ID, Kind: pending.Kind, SessionID: pending.SessionID})
type ApprovalAsked struct {
	ID        approval.ID           `json:"id"`
	Kind      approval.Kind         `json:"kind"`
	SessionID session.ID            `json:"sessionId"`
	Parts     []session.CommandPart `json:"parts"`
}

// ApprovalSettled is the payload of "approval:settled": the request was
// answered, expired or was dropped, and must leave the screen.
//
//	emit("approval:settled", ApprovalSettled{ID: id})
type ApprovalSettled struct {
	ID approval.ID `json:"id"`
}

// approvalQueue is the part of approval.Queue this service uses.
type approvalQueue interface {
	Answer(id approval.ID, decision approval.Decision) error
	Pending() []approval.Pending
	Close()
}

// ApprovalService is the frontend's access to what the agent waits for.
//
//	service := NewApprovalService(deps.approvals)
type ApprovalService struct {
	queue approvalQueue
}

// NewApprovalService returns the service over queue.
//
//	application.NewService(NewApprovalService(deps.approvals))
func NewApprovalService(queue approvalQueue) *ApprovalService {
	return &ApprovalService{queue: queue}
}

// newAnnouncedApprovals returns the queue whose requests reach the frontend as
// events. emit is (*application.EventManager).Emit, whose data is untyped.
func newAnnouncedApprovals(emit func(name string, data ...any) bool) *approval.Queue {
	queue := approval.NewQueue()
	queue.OnAsked(func(pending approval.Pending) { emit("approval:asked", askedEvent(pending)) })
	queue.OnSettled(func(id approval.ID) { emit("approval:settled", ApprovalSettled{ID: id}) })
	return queue
}

func askedEvent(pending approval.Pending) ApprovalAsked {
	return ApprovalAsked{
		ID: pending.ID, Kind: pending.Kind, SessionID: pending.SessionID,
		Parts: session.VisibleCommand(pending.Text),
	}
}

// ListApprovals returns the requests that wait, oldest first. Later ones arrive
// as "approval:asked" events.
//
//	waiting := service.ListApprovals()
func (a *ApprovalService) ListApprovals() []ApprovalAsked {
	listed := []ApprovalAsked{}
	for _, pending := range a.queue.Pending() {
		listed = append(listed, askedEvent(pending))
	}
	return listed
}

// AnswerApproval lets the agent do what it asked for, once, or denies it. It
// fails when the request does not wait anymore.
//
//	err := service.AnswerApproval(asked.ID, true)
func (a *ApprovalService) AnswerApproval(id approval.ID, isApproved bool) error {
	verdict := approval.Denied
	if isApproved {
		verdict = approval.Approved
	}
	if err := a.queue.Answer(id, approval.Decision{Verdict: verdict}); err != nil {
		return codeError(err, approvalFailureCode)
	}
	return nil
}

// ServiceShutdown releases the calls of the agent that wait for the user. Wails
// calls it.
//
//	err := service.ServiceShutdown()
func (a *ApprovalService) ServiceShutdown() error {
	a.queue.Close()
	return nil
}

func approvalFailureCode(err error) ErrorCode {
	if errors.Is(err, approval.ErrNotPending) {
		return codeApprovalNotPending
	}
	return codeApprovalFailure
}
