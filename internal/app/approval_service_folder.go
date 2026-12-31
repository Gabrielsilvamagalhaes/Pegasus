package app

import (
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/linediff"
)

// FolderToCopy is what a request does to a folder, file by file (issue #36). Names are
// paths in the folder.
//
//	folder, err := service.ApprovalFolder(asked.ID)
type FolderToCopy struct {
	Overwritten []OverwrittenFile `json:"overwritten"`
	Created     []FileToCopy      `json:"created"`
	// NewFolders do not exist at the destination yet.
	NewFolders []string `json:"newFolders"`
	// Unchanged are the same on both sides, and not copied.
	Unchanged []FileToCopy  `json:"unchanged"`
	LeftOut   []FileLeftOut `json:"leftOut"`
}

// FileToCopy is a file with its size in bytes.
//
//	FileToCopy{Name: "pages/cart.html", Size: 2048}
type FileToCopy struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
}

// OverwrittenFile is a file that is replaced. Its changed lines are asked for one file at a
// time, with ApprovalFolderFile.
//
//	OverwrittenFile{Name: "index.html", Size: 4300, BeforeSize: 4100, HasLines: true, Added: 2, Removed: 1}
type OverwrittenFile struct {
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	BeforeSize int64  `json:"beforeSize"`
	// HasLines is set when both versions are text, whose changed lines were counted.
	HasLines bool `json:"hasLines"`
	Added    int  `json:"added"`
	Removed  int  `json:"removed"`
	// IsCompared tells whether ApprovalFolderFile has an answer.
	IsCompared bool `json:"isCompared"`
	// CanUndo tells whether the earlier version is kept.
	CanUndo bool `json:"canUndo"`
}

// FileLeftOut is a file or a folder that is not copied. Reason is one of package transfer,
// translated under transfer.leftOut in locales/en/transfer.json.
//
//	FileLeftOut{Name: ".env", Reason: "off_limits"}
type FileLeftOut struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

// ApprovalFolder returns what a request that waits does to a folder. It is no part of the
// events, because it can be long.
//
//	folder, err := service.ApprovalFolder(asked.ID)
func (a *ApprovalService) ApprovalFolder(id approval.ID) (FolderToCopy, error) {
	contents, err := a.folderOf(id)
	if err != nil {
		return FolderToCopy{}, err
	}
	folder := FolderToCopy{
		Overwritten: make([]OverwrittenFile, 0, len(contents.Overwritten)),
		Created:     filesToCopy(contents.Created), Unchanged: filesToCopy(contents.Unchanged),
		NewFolders: append([]string{}, contents.NewFolders...),
		LeftOut:    make([]FileLeftOut, 0, len(contents.LeftOut)),
	}
	for _, file := range contents.Overwritten {
		folder.Overwritten = append(folder.Overwritten, overwrittenFile(file))
	}
	for _, left := range contents.LeftOut {
		folder.LeftOut = append(folder.LeftOut, FileLeftOut{Name: left.Name, Reason: left.Reason})
	}
	return folder, nil
}

func (a *ApprovalService) folderOf(id approval.ID) (*approval.FolderContents, error) {
	for _, pending := range a.queue.Pending() {
		if pending.ID == id && pending.Folder != nil {
			return pending.Folder, nil
		}
	}
	return nil, &CodedError{Code: codeApprovalNotPending, Detail: "the request does not wait, or copies no folder"}
}

func filesToCopy(items []approval.FolderItem) []FileToCopy {
	files := make([]FileToCopy, 0, len(items))
	for _, item := range items {
		files = append(files, FileToCopy{Name: item.Name, Size: item.Size})
	}
	return files
}

func overwrittenFile(file approval.FolderOverwrite) OverwrittenFile {
	shown := OverwrittenFile{Name: file.Name, Size: file.Size, BeforeSize: file.BeforeSize, CanUndo: file.IsKept}
	if file.Changes != nil {
		shown.IsCompared, shown.HasLines = true, file.Changes.Outcome == linediff.Lines
		shown.Added, shown.Removed = file.Changes.Diff.Added, file.Changes.Diff.Removed
	}
	return shown
}

// ApprovalFolderFile returns what a request that waits does to one of the files that it
// overwrites, by the place it has in FolderToCopy.
//
//	comparison, err := service.ApprovalFolderFile(asked.ID, 0)
func (a *ApprovalService) ApprovalFolderFile(id approval.ID, place int) (linediff.Comparison, error) {
	contents, err := a.folderOf(id)
	if err != nil {
		return linediff.Comparison{}, err
	}
	if place < 0 || place >= len(contents.Overwritten) || contents.Overwritten[place].Changes == nil {
		return linediff.Comparison{}, &CodedError{Code: codeApprovalNotPending, Detail: "the file was not compared"}
	}
	return *contents.Overwritten[place].Changes, nil
}
