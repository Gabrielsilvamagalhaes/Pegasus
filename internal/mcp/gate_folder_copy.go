package mcp

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// folderTally is how far the copy of a folder got.
type folderTally struct {
	files   int
	bytes   int64
	current string
	// hasFolders is set once a folder may have been created.
	hasFolders bool
	// hasRead is set once something of a file left the source.
	hasRead bool
}

// copyAll copies the files one after the other and stops at the first that fails. What is
// in place stays: each file is complete, and is in the history.
func (f *folderAttempt) copyAll(ctx context.Context, client ClientID) (TransferOutput, error) {
	size := f.plan.Size()
	progress := f.gate.copies.Begin(transfer.FolderCopy{
		SessionID: f.found.ID, Direction: f.plan.Direction, HostName: f.found.HostName, Folder: f.plan.To,
		Files: size.Files, Bytes: size.Bytes, LeftOut: len(f.plan.LeftOut),
	}, func() { f.stop(errFolderStopped) })
	tally := &folderTally{}
	err := f.copyInto(ctx, tally, progress)
	if err != nil {
		// A connection that ended can show as a failed request first.
		f.awaitSessionEnd(ctx)
		f.stopIfChanged(ctx)
	}
	progress.End(folderStateOf(ctx, err), errors.Is(err, transfer.ErrCommit))
	if err != nil {
		slog.Warn("agent_transfer_failed", transferLogFields(client, f.found.ID, f.request, err)...)
		_ = transferEntryOf(ctx).describe(f.auditTextOf(tally))
		return TransferOutput{}, f.failure(ctx, tally, err)
	}
	return f.output(tally), nil
}

func (f *folderAttempt) copyInto(ctx context.Context, tally *folderTally, progress *transfer.FolderProgress) error {
	tally.hasFolders = f.plan.IsNew || len(f.plan.NewFolders()) > 0
	if err := f.plan.CreateFolders(ctx); err != nil {
		return err
	}
	for _, file := range f.plan.Files {
		if ctx.Err() != nil {
			return context.Cause(ctx)
		}
		tally.current = file.Name
		progress.At(file.Name)
		read, err := f.copyFile(ctx, file, progress)
		tally.hasRead = tally.hasRead || read > 0
		if err != nil {
			return err
		}
		tally.files, tally.bytes = tally.files+1, tally.bytes+read
		progress.FileDone()
	}
	return nil
}

func (f *folderAttempt) copyFile(ctx context.Context, file transfer.FolderFile, progress *transfer.FolderProgress) (int64, error) {
	opened, err := f.plan.OpenFile(ctx, file)
	if err != nil {
		return 0, err
	}
	defer func() { _ = opened.Close() }()
	f.change = nil
	if err := f.look(ctx, opened); err != nil {
		return 0, err
	}
	if err := f.checkShown(file); err != nil {
		return 0, err
	}
	opened.Confirm, opened.OnRead = f.confirmed(opened), progress.Read
	read, err := opened.Run(ctx)
	f.settle(err)
	return read, err
}

// sessionEndGrace is far longer than a session takes to notice that its connection ended.
const sessionEndGrace = 250 * time.Millisecond

// awaitSessionEnd gives the session of a copy that failed the time to end too, so that the
// user reads that it was cut off and not that the file failed.
func (f *folderAttempt) awaitSessionEnd(ctx context.Context) {
	select {
	case <-f.gate.sessions.SessionEnd(f.found.ID):
	case <-ctx.Done():
	case <-time.After(sessionEndGrace):
	}
}

// checkShown fails when the file that is replaced is not the one the user was shown.
func (f *folderAttempt) checkShown(file transfer.FolderFile) error {
	seen := f.compared[file.Name]
	if f.change == nil || seen.before == "" || f.change.before.Mark == seen.before {
		return nil
	}
	return fmt.Errorf("%w: %q: expected the version the user was shown", transfer.ErrChanged, file.Name)
}

// folderStateOf is what the user reads at the end.
func folderStateOf(ctx context.Context, err error) transfer.FolderCopyState {
	switch {
	case err == nil:
		return transfer.FolderCopied
	case errors.Is(context.Cause(ctx), errTransferCutOff):
		return transfer.FolderCutOff
	case errors.Is(context.Cause(ctx), errTransferSlow):
		return transfer.FolderFailed
	case ctx.Err() != nil:
		return transfer.FolderStopped
	case errors.Is(err, transfer.ErrChanged):
		return transfer.FolderChanged
	default:
		return transfer.FolderFailed
	}
}
