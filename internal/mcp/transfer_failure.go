package mcp

import (
	"context"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// What the agent reads about an approved transfer that did not complete. Only the
// text of one that read nothing of the source starts with notTransferred, which
// the audit takes for one that did not run (issue #24).
const (
	transferNothingFormat = notTransferred + ": %s. Nothing of the source was read and the destination was not written. %s"
	transferPartialFormat = "The transfer did not complete: %s. %d of %d bytes had left the source%s, and " +
		"the destination was not written. %s"
	transferUnknownFormat = "The outcome of the transfer is unknown: %s. %d of %d bytes had left the source. Check the " +
		"destination before you repeat it: the file may be in place, and a partial file named .pegasus-*.part may be left beside it."

	hostMayHaveThem = " and the host may have received them"
	partRemoved     = "No partial file is left."
	partLeft        = "A partial file named .pegasus-*.part may be left beside it."
)

// transferFailure tells how far the transfer got. read is what plan.Run returned
// with err.
func transferFailure(ctx context.Context, plan *transfer.Plan, read int64, err error) error {
	reason, size := failureReason(ctx, err), plan.Source.Size()
	if errors.Is(err, transfer.ErrCommit) {
		return &AgentError{Message: fmt.Sprintf(transferUnknownFormat, reason, read, size)}
	}
	receiver, remains := "", partRemoved
	if plan.Direction.ToServer() {
		receiver = hostMayHaveThem
	}
	if errors.Is(err, transfer.ErrPartLeft) {
		remains = partLeft
	}
	if read == 0 {
		return &AgentError{Message: fmt.Sprintf(transferNothingFormat, reason, remains)}
	}
	return &AgentError{Message: fmt.Sprintf(transferPartialFormat, reason, read, size, receiver, remains)}
}

// failureReason never quotes an error: it could name a path of the user.
func failureReason(ctx context.Context, err error) string {
	for _, known := range []error{errTransferTaken, errTransferCutOff, errTransferSlow, errFolderStopped} {
		if errors.Is(context.Cause(ctx), known) {
			return known.Error()
		}
	}
	switch {
	case ctx.Err() != nil:
		return "the call was cancelled"
	case errors.Is(err, transfer.ErrChanged):
		return "the source or the destination changed after the user was asked"
	case errors.Is(err, errVersionNotKept):
		return errVersionNotKept.Error()
	case errors.Is(err, transfer.ErrOwner):
		return "the file there belongs to another user or group, and the login cannot give the new one the same owner"
	default:
		return "the copy failed"
	}
}

// transferLogFields has the paths only as the agent sent them. The error stays
// out, because it names where they lead on this computer (issue #24).
func transferLogFields(client ClientID, id session.ID, request transfer.Request, err error) []any {
	return []any{
		"client_id", client, "session_id", id, "direction", request.Direction,
		"local_path", boundedField(request.LocalPath), "remote_path", boundedField(request.RemotePath),
		"reason", transferErrorKind(err),
	}
}

// transferErrorKind is the fixed text of the kind of err.
func transferErrorKind(err error) string {
	for _, kind := range []error{
		transfer.ErrInvalidPath, transfer.ErrProtected, transfer.ErrSymlink, transfer.ErrDirectory, transfer.ErrNotDirectory,
		transfer.ErrTooLarge, transfer.ErrCommit, transfer.ErrPartLeft, transfer.ErrChanged, transfer.ErrOwner,
		transfer.ErrUnusable, errVersionNotKept, errTransferTaken, errTransferCutOff, errTransferSlow, errFolderStopped, context.Canceled,
	} {
		if errors.Is(err, kind) {
			return kind.Error()
		}
	}
	return "other"
}
