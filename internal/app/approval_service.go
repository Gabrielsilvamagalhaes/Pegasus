package app

import (
	"context"
	"errors"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/database"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failures of the approvals, translated under errors in
// locales/en/approval.json.
const (
	codeApprovalNotPending     ErrorCode = "approval.not_pending"
	codeApprovalFailure        ErrorCode = "approval.unknown"
	codeApprovalTooLateToKeep  ErrorCode = "approval.too_late_to_keep"
	codeApprovalNotRun         ErrorCode = "approval.not_run"
	codeApprovalNotKept        ErrorCode = "approval.not_kept"
	codeApprovalAskedEveryTime ErrorCode = "approval.asked_every_time"
	codeApprovalKeptAlready    ErrorCode = "approval.kept_already"
	codeApprovalHostChanged    ErrorCode = "approval.host_changed"
	codeApprovalAlwaysUnknown  ErrorCode = "approval.always_unknown"
	codeApprovalTimeoutStorage ErrorCode = "approval.timeout_storage"
	codeApprovalNoticeStorage  ErrorCode = "approval.notice_storage"
	codeApprovalScreenMoved    ErrorCode = "approval.screen_moved"
)

// ApprovalAsked is the payload of "approval:asked": the agent waits for an
// answer. Parts is the exact text of the request, ready to be shown.
//
//	emit("approval:asked", ApprovalAsked{ID: pending.ID, Kind: pending.Kind, SessionID: pending.SessionID})
type ApprovalAsked struct {
	ID        approval.ID           `json:"id"`
	Kind      approval.Kind         `json:"kind"`
	SessionID session.ID            `json:"sessionId"`
	Parts     []session.CommandPart `json:"parts"`
	// Database is where a query runs, or nil for any other request. SessionID is then the
	// terminal to show it in, which has nothing else to do with it, or empty.
	Database *ApprovalDatabase `json:"database"`
	// Client is the agent that asks for a query, or empty.
	Client session.OwnerID `json:"client"`
	// Reason is why the user is asked where they may not expect it, or empty.
	Reason approval.Reason `json:"reason"`
	// ReturnsTerminal is set when an approval also gives the terminal back to the agent.
	ReturnsTerminal bool `json:"returnsTerminal"`
	// IsApproved is set when it only waits for the terminal to be free.
	IsApproved bool `json:"isApproved"`
	// MayVary is set for a command that can do something else each time it runs, or
	// change what later ones mean.
	MayVary bool `json:"mayVary"`
	// HasChanges is set when ApprovalChanges tells what the request does to a file.
	HasChanges bool `json:"hasChanges"`
	// HasScreen is set when ApprovalScreen has the whole screen that the input is for. Such a
	// request is approved with ApproveScreen.
	HasScreen bool `json:"hasScreen"`
	// NoAlways is why AlwaysAllow is not offered, or nil when it is.
	NoAlways *CodedError `json:"noAlways"`
}

// ApprovalDatabase is the connection of a query as the user is shown it.
//
//	ApprovalDatabase{ConnectionID: saved.ID, Name: "storefront", Place: "db-primary", Database: "shop", User: "app"}
type ApprovalDatabase struct {
	ConnectionID database.ID `json:"connectionId"`
	Name         string      `json:"name"`
	// Place is the server it goes through, or its address.
	Place string `json:"place"`
	// Database is empty when the connection is for no single one.
	Database string `json:"database"`
	User     string `json:"user"`
}

// ApprovalSettled is the payload of "approval:settled": the request was
// answered, expired or was dropped, and must leave the screen.
//
//	emit("approval:settled", ApprovalSettled{ID: id})
type ApprovalSettled struct {
	ID approval.ID `json:"id"`
}

// ApprovalTimeout is how long a request waits, in minutes, and what the user can
// choose from. Beside that, approval.NoTimeout is no limit.
//
//	ApprovalTimeout{Minutes: 5, Min: approval.MinTimeoutMinutes, Max: approval.MaxTimeoutMinutes}
type ApprovalTimeout struct {
	Minutes int `json:"minutes"`
	Min     int `json:"min"`
	Max     int `json:"max"`
}

// approvalQueue is the part of approval.Queue this service uses.
type approvalQueue interface {
	Answer(id approval.ID, decision approval.Decision) error
	AnswerAlways(ctx context.Context, id approval.ID) error
	Pending() []approval.Pending
	Close()
}

// approvalTimeouts is the part of approval.TimeoutSetting this service uses.
type approvalTimeouts interface {
	Minutes() int
	SetMinutes(ctx context.Context, minutes int) error
}

// ApprovalService is the frontend's access to what the agent waits for.
//
//	service := NewApprovalService(deps.approvals, deps.approvalTimeout, deps.approvalNotices)
type ApprovalService struct {
	queue    approvalQueue
	timeouts approvalTimeouts
	notices  *approvalNotices
}

// NewApprovalService returns the service over queue. It stops notices with the
// application.
//
//	application.NewService(NewApprovalService(deps.approvals, deps.approvalTimeout, deps.approvalNotices))
func NewApprovalService(queue approvalQueue, timeouts approvalTimeouts, notices *approvalNotices) *ApprovalService {
	return &ApprovalService{queue: queue, timeouts: timeouts, notices: notices}
}

// newAnnouncedApprovals returns the queue whose requests reach the frontend as
// events. emit is (*application.EventManager).Emit, whose data is untyped.
func newAnnouncedApprovals(emit func(name string, data ...any) bool) *approval.Queue {
	queue := approval.NewQueue()
	queue.OnAsked(func(pending approval.Pending) { emit("approval:asked", askedEvent(pending)) })
	// The frontend knows the ID, and replaces the request.
	queue.OnApproved(func(pending approval.Pending) { emit("approval:asked", askedEvent(pending)) })
	queue.OnSettled(func(id approval.ID) { emit("approval:settled", ApprovalSettled{ID: id}) })
	return queue
}

func askedEvent(pending approval.Pending) ApprovalAsked {
	asked := ApprovalAsked{
		ID: pending.ID, Kind: pending.Kind, SessionID: pending.SessionID,
		Parts: session.VisibleCommand(pending.Text), Reason: pending.Reason,
		ReturnsTerminal: pending.ReturnsTerminal, HasChanges: pending.Changes != nil, HasScreen: pending.Screen != nil,
		IsApproved: pending.IsApproved, MayVary: pending.Kind == approval.CommandKind && policy.MayVary(pending.Text),
	}
	if pending.Kind == approval.DatabaseKind {
		asked.SessionID, asked.Client, asked.Parts = pending.ShownIn, pending.Client, session.VisibleQuery(pending.Text)
		asked.Database = &ApprovalDatabase{
			ConnectionID: pending.Database.ID, Name: pending.Database.Name, Place: pending.Database.Place,
			Database: pending.Database.Database, User: pending.Database.User,
		}
	}
	if pending.NoAlways != nil {
		asked.NoAlways = codeError(pending.NoAlways, noAlwaysCode)
	}
	return asked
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

// ApprovalChanges returns what a request that waits does to a file. It is no part of the
// events: it quotes the file, and can be long.
//
//	changes, err := service.ApprovalChanges(asked.ID)
func (a *ApprovalService) ApprovalChanges(id approval.ID) (linediff.Comparison, error) {
	for _, pending := range a.queue.Pending() {
		if pending.ID == id && pending.Changes != nil {
			return *pending.Changes, nil
		}
	}
	return linediff.Comparison{}, &CodedError{Code: codeApprovalNotPending, Detail: "the request does not wait, or changes no file"}
}

// ApproveOnce lets the agent do what it asked for, once. It fails when the
// request does not wait anymore.
//
//	err := service.ApproveOnce(asked.ID)
func (a *ApprovalService) ApproveOnce(id approval.ID) error {
	return a.answer(id, approval.Decision{Verdict: approval.Approved})
}

// DenyRequest denies the request. The agent reads message, which may be empty
// and is cut to approval.MaxDenialMessage characters.
//
//	err := service.DenyRequest(asked.ID, "use the staging host")
func (a *ApprovalService) DenyRequest(id approval.ID, message string) error {
	return a.answer(id, approval.Decision{Verdict: approval.Denied, Message: message})
}

func (a *ApprovalService) answer(id approval.ID, decision approval.Decision) error {
	if err := a.queue.Answer(id, decision); err != nil {
		return codeError(err, answerFailureCode)
	}
	return nil
}

// AlwaysAllow approves the request and, once its command ran, every later one
// that is exactly the same on the same host. It returns when that is known. For
// a request that cannot be allowed for good nothing runs, and it still waits.
//
//	err := service.AlwaysAllow(ctx, asked.ID)
func (a *ApprovalService) AlwaysAllow(ctx context.Context, id approval.ID) error {
	if err := a.queue.AnswerAlways(ctx, id); err != nil {
		failure := alwaysFailure(err)
		// Only the code: the message can hold an entry, which is a command.
		slog.Warn("approval_not_kept", "code", failure.Code)
		return failure
	}
	return nil
}

// ApprovalTimeout returns how long requests wait from now on.
//
//	shown := service.ApprovalTimeout()
func (a *ApprovalService) ApprovalTimeout() ApprovalTimeout {
	return ApprovalTimeout{
		Minutes: a.timeouts.Minutes(), Min: approval.MinTimeoutMinutes, Max: approval.MaxTimeoutMinutes,
	}
}

// SetApprovalTimeout changes how long requests wait, from the next one on.
//
//	err := service.SetApprovalTimeout(ctx, 10)
func (a *ApprovalService) SetApprovalTimeout(ctx context.Context, minutes int) error {
	if err := a.timeouts.SetMinutes(ctx, minutes); err != nil {
		return codeError(err, func(error) ErrorCode { return codeApprovalTimeoutStorage })
	}
	slog.Info("approval_timeout_changed", "minutes", minutes)
	return nil
}

// ApprovalNotices tells whether the desktop tells of a request that waits.
//
//	shown := service.ApprovalNotices()
func (a *ApprovalService) ApprovalNotices() bool { return a.notices.setting.Enabled() }

// SetApprovalNotices turns those notifications on or off.
//
//	err := service.SetApprovalNotices(ctx, false)
func (a *ApprovalService) SetApprovalNotices(ctx context.Context, isEnabled bool) error {
	if err := a.notices.setting.SetEnabled(ctx, isEnabled); err != nil {
		return codeError(err, func(error) ErrorCode { return codeApprovalNoticeStorage })
	}
	slog.Info("approval_notices_changed", "enabled", isEnabled)
	return nil
}

// ServiceShutdown releases the calls of the agent that wait for the user. Wails
// calls it.
//
//	err := service.ServiceShutdown()
func (a *ApprovalService) ServiceShutdown() error {
	a.queue.Close()
	a.notices.close()
	return nil
}

func answerFailureCode(err error) ErrorCode {
	if errors.Is(err, approval.ErrNotPending) {
		return codeApprovalNotPending
	}
	if errors.Is(err, session.ErrScreenChanged) {
		return codeApprovalScreenMoved
	}
	return codeApprovalFailure
}

// alwaysFailure says first that the command ran, whatever kept its line out.
func alwaysFailure(err error) *CodedError {
	if errors.Is(err, approval.ErrNotKept) {
		return &CodedError{Code: codeApprovalNotKept, Detail: err.Error()}
	}
	return codeError(err, alwaysFailureCode)
}

func alwaysFailureCode(err error) ErrorCode {
	switch {
	case errors.Is(err, approval.ErrNotRun):
		return codeApprovalNotRun
	case errors.Is(err, approval.ErrNotPending):
		return codeApprovalTooLateToKeep
	default:
		return knownAlwaysCode(err, codeApprovalFailure)
	}
}

// noAlwaysCode covers what carries no code of its own. A command that no entry
// can stand for brings one from package policy.
func noAlwaysCode(err error) ErrorCode { return knownAlwaysCode(err, codeApprovalAlwaysUnknown) }

func knownAlwaysCode(err error, unknown ErrorCode) ErrorCode {
	switch {
	case errors.Is(err, approval.ErrAskedEveryTime):
		return codeApprovalAskedEveryTime
	case errors.Is(err, approval.ErrKeptAlready):
		return codeApprovalKeptAlready
	case errors.Is(err, host.ErrLoginChanged):
		return codeApprovalHostChanged
	default:
		return unknown
	}
}
