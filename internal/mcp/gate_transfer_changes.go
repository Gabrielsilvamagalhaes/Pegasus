package mcp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// errVersionNotKept stops a copy whose earlier version could not be written down.
var errVersionNotKept = errors.New("the change could not be recorded, so that the user could undo it")

// changeWriteLimit leaves time for the unlock dialog of the keyring.
const changeWriteLimit = 45 * time.Second

// ChangeHistory keeps what agents change in files. *agentchange.History implements it.
//
//	var history mcp.ChangeHistory = agentchange.NewHistory(database, secrets, browser)
type ChangeHistory interface {
	Begin(ctx context.Context, attempt agentchange.Attempt) (agentchange.ID, error)
	Discard(ctx context.Context, id agentchange.ID) error
}

// TransferHistory is where the transfer gate keeps the versions of the files it replaces,
// and who tells the login of a session.
//
//	mcp.TransferHistory{Changes: history, Logins: registry}
type TransferHistory struct {
	Changes ChangeHistory
	Logins  SessionLogins
}

// fileChange is what a transfer does to a file of a server.
type fileChange struct {
	before, after agentchange.Version
	missing       agentchange.Missing
	// kept is the record in the history, 0 while there is none.
	kept agentchange.ID
}

// look reads both versions, for the user to compare and for the history. It leaves out
// what is too large to keep.
func (a *transferAttempt) look(ctx context.Context, plan *transfer.Plan) error {
	if !plan.Direction.ToServer() {
		return nil
	}
	before, err := plan.Before(ctx, agentchange.MaxContentBytes)
	if err != nil {
		return &transfer.PathError{Err: err}
	}
	after, err := plan.After(ctx, agentchange.MaxContentBytes)
	if err != nil {
		return &transfer.PathError{Local: true, Err: err}
	}
	a.change = &fileChange{before: versionOf(before), after: versionOf(after), missing: missingOf(before)}
	return nil
}

// heavyBatchBytes is from where the new files of a folder are kept without their content:
// they would push the earlier versions of other changes out of the history. Such a file can
// still be removed by an undo, and not be brought back after it.
const heavyBatchBytes = 64 << 20

// changeBatch is the copy of a folder as the history knows it.
type changeBatch struct {
	agentchange.Batch
	isHeavy bool
}

func versionOf(seen transfer.Snapshot) agentchange.Version {
	switch {
	case !seen.Exists:
		return agentchange.NoFile()
	case seen.Content != nil:
		return agentchange.VersionOf(seen.Content, seen.Mode)
	default:
		return agentchange.Version{Exists: true, Size: seen.Size, Mode: seen.Mode, Mark: largeMark(seen)}
	}
}

// largeMark is the version that package files gives such a file when it looks at it.
func largeMark(seen transfer.Snapshot) files.Version {
	return files.VersionOfLarge(seen.Size, seen.ModifiedAt)
}

func missingOf(before transfer.Snapshot) agentchange.Missing {
	switch {
	case !before.Exists || before.Content != nil:
		return agentchange.NothingMissing
	case before.IsUnreadable:
		return agentchange.Unreadable
	default:
		return agentchange.TooLarge
	}
}

// showChange adds the comparison to the question.
func (a *transferAttempt) showChange(request approval.Request) approval.Request {
	if a.change != nil {
		compared := agentchange.Compare(a.change.before, a.change.after)
		request.Changes = &compared
	}
	return request
}

// keepChange writes the change down right before the file is put in place, so that no
// crash loses the earlier version. It also makes sure that the user saw that version.
func (a *transferAttempt) keepChange(ctx context.Context, plan *transfer.Plan) error {
	if a.change == nil {
		return nil
	}
	if err := a.checkStillBefore(ctx, plan); err != nil {
		return err
	}
	if a.change.before.Mark == a.change.after.Mark {
		return nil
	}
	written, err := plan.Written()
	if err != nil {
		return err
	}
	a.change.after.Mode = written.Mode
	if a.change.after.Content == nil {
		a.change.after.Mark = largeMark(written)
	}
	return a.begin(ctx, plan)
}

// checkStillBefore compares contents that were read. For the others there is only what
// Commit looks at.
func (a *transferAttempt) checkStillBefore(ctx context.Context, plan *transfer.Plan) error {
	if a.change.before.Content == nil {
		return nil
	}
	now, err := plan.Before(ctx, agentchange.MaxContentBytes)
	if err != nil {
		return err
	}
	if !now.Exists || !bytes.Equal(now.Content, a.change.before.Content) {
		return fmt.Errorf("%w: %d bytes: expected the version the user was shown", transfer.ErrChanged, now.Size)
	}
	return nil
}

func (a *transferAttempt) begin(ctx context.Context, plan *transfer.Plan) (err error) {
	writing, stop := context.WithTimeout(ctx, changeWriteLimit)
	defer stop()
	after := a.change.after
	if a.batch.isHeavy && !a.change.before.Exists {
		after.Content = nil
	}
	a.change.kept, err = a.gate.history.Changes.Begin(writing, agentchange.Attempt{
		Tool: changeTool(plan.Direction), Approval: a.changeApproval(), Login: a.login(), HostName: a.found.HostName,
		Path: plan.Destination.Path(), Before: a.change.before, After: after, Missing: a.change.missing,
		Batch: a.batch.Batch,
	})
	if err != nil {
		slog.Error("agent_change_write_failed", "session_id", a.found.ID, "error", err.Error())
		return errors.Join(errVersionNotKept, err)
	}
	return nil
}

func (a *transferAttempt) login() agentchange.Login {
	target, _ := loginOf(a.gate.history.Logins, a.found.ID)
	return agentchange.Login{HostID: a.found.HostID, Address: target.Endpoint.Address, Port: target.Endpoint.Port, User: target.User}
}

func (a *transferAttempt) changeApproval() agentchange.Approval {
	if a.call.Decision() == AllowedByPolicy {
		return agentchange.ByAutoMode
	}
	return agentchange.ByUser
}

func changeTool(direction transfer.Direction) agentchange.Tool {
	if direction == transfer.Edit {
		return agentchange.Edited
	}
	return agentchange.Uploaded
}

// settle forgets the record of a copy that failed for certain. One whose end nobody
// knows stays: undoing it finds out.
func (a *transferAttempt) settle(failure error) {
	if a.change == nil || a.change.kept == 0 || failure == nil || errors.Is(failure, transfer.ErrCommit) {
		return
	}
	writing, stop := context.WithTimeout(context.Background(), changeWriteLimit)
	defer stop()
	if err := a.gate.history.Changes.Discard(writing, a.change.kept); err != nil {
		slog.Error("agent_change_write_failed", "session_id", a.found.ID, "error", err.Error())
	}
}
