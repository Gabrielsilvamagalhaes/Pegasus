package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// What the agent reads when a transfer is refused before the user is asked.
// Paths in them are the ones it sent, never where they lead.
const (
	transferBusyText       = notTransferred + ": another transfer of this session is in progress. Wait for it to return."
	noSFTPText             = notTransferred + ": SFTP could not be started in this session."
	unrecordedTransferText = notTransferred + ": Pegasus cannot write its audit log. Ask the user to check Pegasus."
	invalidPathFormat      = notTransferred + ": invalid %s %q: expected an absolute path without . or .. elements or line breaks."
	protectedFormat        = notTransferred + ": Pegasus does not let an agent use %s %q: hidden files, keys, credentials, " +
		"its own data and system directories are off limits."
	unusableFormat     = notTransferred + ": %s %q cannot be used: expected a regular file that exists, or a new one in an existing directory."
	directoryFormat    = notTransferred + ": %s %q is a directory, and the other path is a file: send the path of the file to write, name included."
	symlinkFormat      = notTransferred + ": %s %q goes through a symbolic link: send the path it leads to."
	changedFormat      = notTransferred + ": %s %q changed while Pegasus read it. Try again."
	tooLargeFormat     = notTransferred + ": %s %q is too large: expected at most %d bytes."
	transferFailedText = notTransferred + ": the call failed or was cancelled before anything was copied."
	transferQuitting   = notTransferred + ": Pegasus is closing."
	transferPending    = notTransferred + " and the user was not asked: another request is waiting for the user."
	transferAskedAgain = notTransferred + " and the user was not asked: a request in this session was denied, " +
		"left unanswered or cancelled a moment ago. Wait up to %.0f seconds, and ask the user how to go on."
	transferDeniedNotice = "The user denied this transfer and no file was copied. Do not try it again or work around it. " +
		"Ask the user how to go on."
	transferExpiredNotice = "The user did not answer in time and no file was copied. Ask the user before trying again."
	transferControlNotice = "No file was transferred: the user is, or was meanwhile, in control of this terminal. " +
		"Wait until they hand it back, and ask again only if it still makes sense."
)

// prepareFailure names the path that could not be opened, as the agent sent it.
func prepareFailure(ctx context.Context, request transfer.Request, err error) error {
	if ctx.Err() != nil {
		return &AgentError{Message: fmt.Sprintf(transferNothingFormat, failureReason(ctx, err), partRemoved)}
	}
	var refused *AgentError
	if errors.As(err, &refused) {
		return refused
	}
	var failed *transfer.PathError
	if !errors.As(err, &failed) {
		return &AgentError{Message: noSFTPText}
	}
	if failed.Local {
		return pathFailure("local_path", request.LocalPath, err)
	}
	return pathFailure("remote_path", request.RemotePath, err)
}

func pathFailure(field, path string, err error) error {
	switch {
	case errors.Is(err, transfer.ErrInvalidPath):
		return &AgentError{Message: fmt.Sprintf(invalidPathFormat, field, path)}
	case errors.Is(err, transfer.ErrProtected):
		return &AgentError{Message: fmt.Sprintf(protectedFormat, field, path)}
	case errors.Is(err, transfer.ErrSymlink):
		return &AgentError{Message: fmt.Sprintf(symlinkFormat, field, path)}
	case errors.Is(err, transfer.ErrDirectory):
		return &AgentError{Message: fmt.Sprintf(directoryFormat, field, path)}
	case errors.Is(err, transfer.ErrChanged):
		return &AgentError{Message: fmt.Sprintf(changedFormat, field, path)}
	case errors.Is(err, transfer.ErrTooLarge):
		return &AgentError{Message: fmt.Sprintf(tooLargeFormat, field, path, transfer.MaxFileBytes)}
	default:
		return &AgentError{Message: fmt.Sprintf(unusableFormat, field, path)}
	}
}

func transferApprovalFailure(err error) error {
	switch {
	case errors.Is(err, approval.ErrTooManyPending):
		return &AgentError{Message: transferPending}
	case errors.Is(err, approval.ErrAskedAgain):
		return &AgentError{Message: fmt.Sprintf(transferAskedAgain, approval.RepeatCooldown.Seconds())}
	case errors.Is(err, approval.ErrClosed):
		return &AgentError{Message: transferQuitting}
	case errors.Is(err, session.ErrUnknownSession):
		return ownedSessionFailure(err)
	default:
		return &AgentError{Message: transferFailedText}
	}
}

func transferNotApproved(call ToolCall, decision approval.Decision) (ToolOutput, error) {
	switch decision.Verdict {
	case approval.Expired:
		call.Decide(ApprovalExpired)
		return TransferOutput{Status: StatusApprovalTimedOut, Notice: transferExpiredNotice}, nil
	case approval.Withdrawn:
		return TransferOutput{Status: StatusUserInControl, Notice: transferControlNotice}, nil
	default:
		call.Decide(DeniedByUser)
		return withUserMessage(TransferOutput{Status: StatusDenied, Notice: transferDeniedNotice}, decision.Message), nil
	}
}
