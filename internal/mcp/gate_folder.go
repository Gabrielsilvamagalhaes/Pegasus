package mcp

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentchange"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// folderAttempt is a call whose source turned out to be a folder (issue #36). The user is
// asked once, about everything in it.
type folderAttempt struct {
	*transferAttempt
	plan *transfer.FolderPlan
	// compared are the files that an upload replaces, by name.
	compared map[string]comparedFile
	// unchanged are not in the plan anymore.
	unchanged []approval.FolderItem
}

// isOfFolder tells that the source is a folder. One that is the destination of a file stays
// refused.
func isOfFolder(request transfer.Request, err error) bool {
	var failed *transfer.PathError
	return request.Direction != transfer.Edit && errors.Is(err, transfer.ErrDirectory) && errors.As(err, &failed) &&
		failed.Local == (request.Direction == transfer.Upload)
}

func (a *transferAttempt) runFolder(ctx context.Context, remote transfer.FolderFiles, opening *time.Timer) (ToolOutput, error) {
	folder, err := a.openFolder(ctx, remote)
	if err != nil {
		slog.Info("agent_transfer_refused", transferLogFields(a.call.Client, a.found.ID, a.request, err)...)
		return nil, folderPrepareFailure(ctx, a.request, err)
	}
	opening.Stop()
	if err := transferEntryOf(ctx).describe(folder.auditText()); err != nil {
		return nil, &AgentError{Message: unrecordedTransferText}
	}
	if refusal, err := a.ask(ctx, folder.question()); refusal != nil || err != nil {
		return refusal, err
	}
	return a.runWatched(ctx, plannedTransfer{folder: folder})
}

func (a *transferAttempt) openFolder(ctx context.Context, remote transfer.FolderFiles) (*folderAttempt, error) {
	plan, err := transfer.OpenFolder(ctx, a.request, a.gate.local, remote)
	if err != nil {
		return nil, err
	}
	folder := &folderAttempt{transferAttempt: a, plan: plan, compared: map[string]comparedFile{}}
	if plan.Direction.ToServer() {
		if err := folder.compare(ctx); err != nil {
			return nil, err
		}
	}
	a.batch = changeBatch{
		Batch:   agentchange.Batch{ID: agentchange.BatchID(rand.Text()), Folder: plan.To},
		isHeavy: plan.Size().Bytes > heavyBatchBytes,
	}
	return folder, nil
}

// question also goes out when every file is the same already: without it, an agent could
// find out what is in files of the user by comparing them with its own.
func (f *folderAttempt) question() approval.Request {
	return approval.Request{
		SessionID: f.found.ID, HostID: f.found.HostID, Kind: approval.FolderKind,
		Text: f.summary(f.found.HostName).Text(), Folder: f.contents(),
	}
}

func (f *folderAttempt) summary(hostName string) approval.FolderSummary {
	size, remote := f.plan.Size(), f.plan.To
	if f.plan.Direction == transfer.Download {
		remote = f.plan.From
	}
	summary := approval.FolderSummary{
		Direction: string(f.plan.Direction), From: f.plan.From, To: f.plan.To, Files: size.Files, Bytes: size.Bytes,
		Overwritten: f.overwritten(), Creates: f.plan.IsNew, HostName: hostName,
	}
	if remote != f.plan.RemotePath {
		summary.AskedRemote = f.plan.RemotePath
	}
	return summary
}

// overwritten counts the files that replace another. They are the first of the plan.
func (f *folderAttempt) overwritten() int {
	created := slices.IndexFunc(f.plan.Files, func(file transfer.FolderFile) bool { return !file.Exists })
	if created < 0 {
		return len(f.plan.Files)
	}
	return created
}

func (f *folderAttempt) contents() *approval.FolderContents {
	contents := &approval.FolderContents{NewFolders: f.plan.NewFolders(), Unchanged: f.unchanged}
	for _, file := range f.plan.Files {
		item := approval.FolderItem{Name: file.Name, Size: file.Size}
		if !file.Exists {
			contents.Created = append(contents.Created, item)
			continue
		}
		seen := f.compared[file.Name]
		contents.Overwritten = append(contents.Overwritten, approval.FolderOverwrite{
			FolderItem: item, BeforeSize: file.Before.Size, Changes: seen.changes, IsKept: seen.isKept,
		})
	}
	for _, left := range f.plan.LeftOut {
		contents.LeftOut = append(contents.LeftOut, approval.FolderLeftOut{Name: left.Name, Reason: string(left.Reason)})
	}
	return contents
}
