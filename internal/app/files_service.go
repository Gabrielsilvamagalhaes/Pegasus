package app

import (
	"context"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

// Failures of the files panel, translated under errors in locales/en/files.json. The
// others come from package files.
const (
	codeFilesDialog      ErrorCode = "files.dialog"
	codeFilesNotAtPrompt ErrorCode = "files.not_at_prompt"
	codeFilesNoCommand   ErrorCode = "files.no_command"
	codeFilesNoOffer     ErrorCode = "files.no_offer"
	codeFilesUnknown     ErrorCode = "files.unknown"
)

// fileCopyChanged is the event about uploads and downloads.
const fileCopyChanged = "files:copy-changed"

// FileCopyChanged is the payload of the "files:copy-changed" event.
//
//	emit("files:copy-changed", FileCopyChanged{Copy: status})
type FileCopyChanged struct {
	Copy files.CopyStatus `json:"copy"`
	// Failure says why a copy failed, and is nil otherwise.
	Failure *CodedError `json:"failure"`
}

// fileBrowser is the part of files.Browser this service uses.
type fileBrowser interface {
	List(ctx context.Context, id session.ID, target string) (files.Listing, error)
	Open(ctx context.Context, id session.ID, target string) (files.OpenedFile, error)
	Save(ctx context.Context, id session.ID, target, text string, expected files.Version) (files.Version, error)
	SaveNew(ctx context.Context, id session.ID, target, text string) (files.Version, error)
	CreateFile(ctx context.Context, id session.ID, folder, name string) (string, error)
	CreateFolder(ctx context.Context, id session.ID, folder, name string) (string, error)
	Rename(ctx context.Context, id session.ID, target, name string) (string, error)
	Delete(ctx context.Context, id session.ID, target string, withContent bool) error
	Taken(ctx context.Context, id session.ID, folder string, names []string) ([]string, error)
	Close()
}

// fileCopies is the part of files.Copies this service uses.
type fileCopies interface {
	Download(id session.ID, remotePath, localPath string) (files.CopyID, error)
	Upload(id session.ID, folder string, picks []files.Pick) (files.CopyID, error)
	Cancel(id files.CopyID)
	Close()
}

// promptTyper types a line in the shell of the user. *session.Service implements it.
type promptTyper interface {
	EnterAtPrompt(id session.ID, line string) error
}

// FilesService is the user's access to the files of a server, over the connection of a
// live session. It has no MCP counterpart: no agent reaches it. The text of a file is in
// no log.
//
//	service := NewFilesService(browser, copies, dialogs, sessions)
type FilesService struct {
	browser fileBrowser
	copies  fileCopies
	dialogs fileDialogs
	prompt  promptTyper
	offers  uploadOffers
	root    rootAccess
}

// NewFilesService returns the service. It closes browser and copies with the
// application.
//
//	application.NewService(NewFilesService(browser, copies, dialogs, sessions))
func NewFilesService(browser fileBrowser, copies fileCopies, dialogs fileDialogs, prompt promptTyper) *FilesService {
	return &FilesService{browser: browser, copies: copies, dialogs: dialogs, prompt: prompt}
}

// composeFiles builds the service over the sessions of registry. emit is
// (*application.EventManager).Emit, whose data is untyped.
func composeFiles(registry *session.Registry, dialogs fileDialogs, emit func(string, ...any) bool) *FilesService {
	channels := sftpchannel.NewSessions(registry)
	copies := files.NewCopies(channels, func(status files.CopyStatus) { emit(fileCopyChanged, copyChangeOf(status)) })
	return NewFilesService(files.NewBrowser(channels), copies, dialogs, registry.Sessions())
}

func composeWailsFiles(wails *application.App, registry *session.Registry) *FilesService {
	return composeFiles(registry, wailsFileDialogs{wails}, wails.Event.Emit)
}

func copyChangeOf(status files.CopyStatus) FileCopyChanged {
	changed := FileCopyChanged{Copy: status}
	if status.Failure != nil {
		changed.Failure = codeError(status.Failure, filesFailureCode)
	}
	return changed
}

// ListFolder reads a folder, the home folder of the user when path is empty.
//
//	listing, err := service.ListFolder(ctx, id, "/etc")
func (f *FilesService) ListFolder(ctx context.Context, id session.ID, path string) (files.Listing, error) {
	return coded(f.browser.List(ctx, id, path))
}

// OpenFile reads a text file.
//
//	opened, err := service.OpenFile(ctx, id, "/etc/nginx/nginx.conf")
func (f *FilesService) OpenFile(ctx context.Context, id session.ID, path string) (files.OpenedFile, error) {
	return coded(f.browser.Open(ctx, id, path))
}

// SaveFile replaces the text of a file that still is the version expected, and returns
// the new version.
//
//	version, err := service.SaveFile(ctx, id, path, text, opened.Version)
func (f *FilesService) SaveFile(
	ctx context.Context, id session.ID, path, text string, expected files.Version,
) (files.Version, error) {
	return coded(f.browser.Save(ctx, id, path, text, expected))
}

// SaveNewFile writes text to a file that does not exist yet, and returns its version.
//
//	version, err := service.SaveNewFile(ctx, id, "/home/deploy/nginx.conf", text)
func (f *FilesService) SaveNewFile(ctx context.Context, id session.ID, path, text string) (files.Version, error) {
	return coded(f.browser.SaveNew(ctx, id, path, text))
}

// CreateFile creates an empty file and returns its path.
//
//	path, err := service.CreateFile(ctx, id, "/srv/app", ".env")
func (f *FilesService) CreateFile(ctx context.Context, id session.ID, folder, name string) (string, error) {
	return coded(f.browser.CreateFile(ctx, id, folder, name))
}

// CreateFolder creates a folder and returns its path.
//
//	path, err := service.CreateFolder(ctx, id, "/srv/app", "logs")
func (f *FilesService) CreateFolder(ctx context.Context, id session.ID, folder, name string) (string, error) {
	return coded(f.browser.CreateFolder(ctx, id, folder, name))
}

// RenameEntry gives a file or folder another name in its folder, and returns its path.
//
//	path, err := service.RenameEntry(ctx, id, "/srv/app/a.conf", "b.conf")
func (f *FilesService) RenameEntry(ctx context.Context, id session.ID, path, name string) (string, error) {
	return coded(f.browser.Rename(ctx, id, path, name))
}

// DeleteEntry removes a file or folder for good. The interface asks the user first, and
// asks again before it sets withContent.
//
//	err := service.DeleteEntry(ctx, id, "/srv/app/logs", false)
func (f *FilesService) DeleteEntry(ctx context.Context, id session.ID, path string, withContent bool) error {
	_, err := coded(struct{}{}, f.browser.Delete(ctx, id, path, withContent))
	return err
}

// ServiceShutdown ends the copies and the channels when the application quits. Wails
// calls it.
//
//	err := service.ServiceShutdown()
func (f *FilesService) ServiceShutdown() error {
	f.copies.Close()
	f.browser.Close()
	return nil
}

// coded gives the error of a call its code, and drops the result then.
func coded[T any](result T, err error) (T, error) {
	if err != nil {
		var none T
		return none, codeError(err, filesFailureCode)
	}
	return result, nil
}

func filesFailureCode(error) ErrorCode { return codeFilesUnknown }
