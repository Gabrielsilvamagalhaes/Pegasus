package app

import (
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// folderCopiesChanged tells that ListFolderCopies is to be read again.
const folderCopiesChanged = "foldercopies:changed"

// FolderCopyShown is a folder that an agent copies, or copied until the user closes it
// (issue #36).
//
//	FolderCopyShown{SessionID: id, Direction: transfer.Upload, Files: 35, DoneFiles: 14, State: transfer.FolderCopying}
type FolderCopyShown struct {
	ID        transfer.FolderCopyID    `json:"id"`
	SessionID session.ID               `json:"sessionId"`
	Direction transfer.Direction       `json:"direction"`
	HostName  string                   `json:"hostName"`
	Folder    string                   `json:"folder"`
	Files     int                      `json:"files"`
	DoneFiles int                      `json:"doneFiles"`
	Bytes     int64                    `json:"bytes"`
	DoneBytes int64                    `json:"doneBytes"`
	LeftOut   int                      `json:"leftOut"`
	State     transfer.FolderCopyState `json:"state"`
	// Current is the file that is copied, or that the copy ended at.
	Current string `json:"current"`
	// IsUnsure is set when nobody knows whether Current is in place.
	IsUnsure bool `json:"isUnsure"`
}

// folderCopies is the part of transfer.FolderCopies this service uses.
type folderCopies interface {
	List() []transfer.FolderCopy
	Stop(id transfer.FolderCopyID)
	Dismiss(id transfer.FolderCopyID)
}

// FolderCopyService shows the user the folders that agents copy, and stops them.
//
//	service := NewFolderCopyService(deps.folderCopies)
type FolderCopyService struct{ copies folderCopies }

// NewFolderCopyService returns the service over copies.
//
//	application.NewService(NewFolderCopyService(deps.folderCopies))
func NewFolderCopyService(copies folderCopies) *FolderCopyService {
	return &FolderCopyService{copies: copies}
}

func newAnnouncedFolderCopies(emit func(string, ...any) bool) *transfer.FolderCopies {
	copies := transfer.NewFolderCopies()
	copies.OnChanged(func() { emit(folderCopiesChanged) })
	return copies
}

// ListFolderCopies returns the copies, the oldest first.
//
//	shown := service.ListFolderCopies()
func (f *FolderCopyService) ListFolderCopies() []FolderCopyShown {
	shown := []FolderCopyShown{}
	for _, copied := range f.copies.List() {
		shown = append(shown, FolderCopyShown(copied))
	}
	return shown
}

// StopFolderCopy ends a copy. The files that are in place stay, and the agent is told.
//
//	service.StopFolderCopy(shown.ID)
func (f *FolderCopyService) StopFolderCopy(id transfer.FolderCopyID) {
	slog.Info("folder_copy_stopped", "copy_id", id)
	f.copies.Stop(id)
}

// CloseFolderCopy forgets a copy that ended.
//
//	service.CloseFolderCopy(shown.ID)
func (f *FolderCopyService) CloseFolderCopy(id transfer.FolderCopyID) { f.copies.Dismiss(id) }
