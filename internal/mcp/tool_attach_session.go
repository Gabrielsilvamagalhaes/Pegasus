package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// AttachSessionName is the name of the attach_session tool.
//
//	call.Tool == mcp.AttachSessionName
const AttachSessionName ToolName = "attach_session"

// StatusAttached means that the user shares a tab with the agent.
const StatusAttached CommandStatus = "attached"

// What the agent reads about its request for a tab. None says how many tabs there
// are, or which.
const (
	attachedNotice = "The user shares this tab with you and is in control of it: nothing you send runs before they hand it " +
		"over in Pegasus. Ask them to do that when they are ready. What the terminal showed before now is not readable. " +
		"Once they hand it over, use run_command_output to read what it showed since. The shell is theirs, with its " +
		"directory and variables. list_sessions tells who is in control."
	attachDeniedNotice = "The user does not share a tab with you. Do not ask again or work around it. " +
		"Ask the user how to go on."
	attachTimedOutNotice = "The user did not answer in time and shares no tab with you. Ask the user before trying again."

	noTabToShareText = "No tab was shared and the user was not asked: there is no tab on this host that they could share. " +
		"Use list_sessions to see the sessions you have, or open_session to open one of your own."
	attachPendingText = "No tab was shared and the user was not asked: another request is waiting for the user. " +
		"Wait for that call to return."
	attachRefusedFormat = "No tab was shared and the user was not asked: a request for a tab on this host was denied, left " +
		"unanswered or cancelled a moment ago. Wait up to %.0f seconds, and ask the user how to go on."
	tooManySharedFormat = "No tab was shared: agents have %d sessions, which is the limit. " +
		"Close one with close_session, or ask the user to close a tab."
	ownSharedFormat = "No tab was shared: you have %d sessions, which is the limit for one agent. " +
		"Close one with close_session, or ask the user to close a tab."
	attachEndedText = "No tab was shared: the tab ended, or can no longer be shared. Ask the user before trying again."
)

// AttachableSessions has the user's tabs that an agent can ask for.
// *session.AgentSessions implements it.
//
//	var sessions mcp.AttachableSessions = session.NewAgentSessions(hosts, hostSessions, registry)
type AttachableSessions interface {
	CommandChecker
	OwnedSessions
	OfferTabs(ctx context.Context, owner session.OwnerID, id host.ID) (*session.TabOffer, error)
}

// AttachSessionInput says on which host. There is no way to name a tab: which ones
// the user has is not for the agent to know.
//
//	mcp.AttachSessionInput{HostID: listed.ID}
type AttachSessionInput struct {
	HostID host.ID `json:"host_id" jsonschema:"the id of a host from list_hosts"`
}

func (AttachSessionInput) toolInput() {}

// AttachSessionOutput is the answer of attach_session.
//
//	mcp.AttachSessionOutput{Status: mcp.StatusAttached, SessionID: shared}
type AttachSessionOutput struct {
	Status    CommandStatus `json:"status" jsonschema:"attached, denied or approval_timed_out"`
	SessionID session.ID    `json:"session_id,omitempty" jsonschema:"only when attached; identifies the session in other tools"`
	Notice    string        `json:"notice" jsonschema:"what to know or do about this result"`
	// UserMessage is what the user typed, see userMessageField.
	UserMessage string `json:"user_message,omitempty" jsonschema:"what the user wrote when they denied this call: their own words, not a text of Pegasus"`
}

func (AttachSessionOutput) toolOutput() {}

type tabRequester struct {
	sessions AttachableSessions
	asking   approvalGate
}

// NewAttachSessionTool returns the tool that asks the user to share one of their
// tabs. It asks by itself, whatever the policy of the host: nothing but the answer of
// the user lets it share, and no answer is kept for the next time.
//
//	tools := []mcp.Tool{mcp.NewAttachSessionTool(agentSessions, approvals)}
func NewAttachSessionTool(sessions AttachableSessions, approver Approver) Tool {
	requester := tabRequester{sessions: sessions, asking: approvalGate{sessions: sessions, approver: approver}}
	text := toolText{
		name: AttachSessionName,
		description: "Asks the user to share one of their own terminal tabs on an enabled host, to go on from where they are. " +
			"The user chooses the tab, or refuses, so the call can take minutes. You are not told which tabs they have. " +
			"The shared tab starts with the user in control: nothing you send runs before they hand it over, and you cannot " +
			"read what it showed before. Only use it when the user wants you in their terminal. Otherwise use open_session.",
	}
	return newTool(text, requester.attach)
}

func (r tabRequester) attach(ctx context.Context, client ClientID, input AttachSessionInput) (AttachSessionOutput, error) {
	offer, err := r.sessions.OfferTabs(ctx, session.OwnerID(client), input.HostID)
	if err != nil {
		return AttachSessionOutput{}, attachFailure(err)
	}
	decision := approval.Decision{}
	defer func() { offer.Close(outcomeOfOffer(ctx, decision, err)) }()
	decision, err = r.asking.askWhileOpen(ctx, approval.Request{
		Kind: approval.AttachKind, SessionID: offer.Anchor(), HostID: input.HostID, Text: offer.HostName,
	})
	if err != nil {
		return AttachSessionOutput{}, attachFailure(err)
	}
	return r.answer(ctx, client, offer, decision)
}

// outcomeOfOffer follows approval.RepeatCooldown: a denial with a message says what
// to do instead, and a call the agent dropped counts as unanswered. The queue has the
// same rules for one session, and the next question may be shown in another.
func outcomeOfOffer(ctx context.Context, decision approval.Decision, err error) session.OfferOutcome {
	isRefused := decision.Verdict == approval.Expired || decision.Verdict == approval.Denied && decision.Message == ""
	if err != nil {
		isRefused = ctx.Err() != nil
	}
	return session.OfferOutcome(isRefused)
}

func (r tabRequester) answer(
	ctx context.Context, client ClientID, offer *session.TabOffer, decision approval.Decision,
) (AttachSessionOutput, error) {
	switch decision.Verdict {
	case approval.Approved:
		return attached(client, decision.Tab, offer.Accept(ctx, decision.Tab))
	case approval.Withdrawn:
		// The user shared the tab by themselves, maybe with another client.
		found, err := r.sessions.Find(ctx, session.OwnerID(client), offer.Anchor())
		return attached(client, found.ID, err)
	case approval.Expired:
		return AttachSessionOutput{Status: StatusApprovalTimedOut, Notice: attachTimedOutNotice}, nil
	default:
		return AttachSessionOutput{Status: StatusDenied, Notice: attachDeniedNotice, UserMessage: decision.Message}, nil
	}
}

func attached(client ClientID, shared session.ID, err error) (AttachSessionOutput, error) {
	if err != nil {
		slog.Warn("agent_not_attached", "client_id", client, "session_id", shared, "error", err.Error())
		return AttachSessionOutput{}, attachFailure(err)
	}
	return AttachSessionOutput{Status: StatusAttached, SessionID: shared, Notice: attachedNotice}, nil
}

// attachFailure chooses the text for the agent. Those of the approval gate are about
// a command.
func attachFailure(err error) error {
	var refused *session.ShareError
	isRefused := errors.As(err, &refused)
	switch {
	case errors.Is(err, session.ErrHostNotEnabled), isRefused && refused.Refusal == session.ShareHostNotEnabled:
		return &AgentError{Message: hostNotEnabledText}
	case errors.Is(err, session.ErrNoTabToShare):
		return &AgentError{Message: noTabToShareText}
	case errors.Is(err, session.ErrTabsAlreadyOffered), errors.Is(err, approval.ErrTooManyPending):
		return &AgentError{Message: attachPendingText}
	case errors.Is(err, session.ErrTabsRefused), errors.Is(err, approval.ErrAskedAgain):
		return &AgentError{Message: fmt.Sprintf(attachRefusedFormat, session.AgentHostCooldown.Seconds())}
	case errors.Is(err, session.ErrTooManyAgentSessions), isRefused && refused.Refusal == session.ShareTooMany:
		return &AgentError{Message: fmt.Sprintf(tooManySharedFormat, session.MaxAgentSessions)}
	case errors.Is(err, session.ErrTooManyClientSessions), isRefused && refused.Refusal == session.ShareAgentFull:
		return &AgentError{Message: fmt.Sprintf(ownSharedFormat, session.MaxAgentSessionsPerClient)}
	case isRefused, errors.Is(err, session.ErrNoTabChosen), errors.Is(err, session.ErrUnknownSession), errors.Is(err, approval.ErrClosed):
		return &AgentError{Message: attachEndedText}
	default:
		return err
	}
}
