package app

import (
	"context"
	"crypto/rand"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// maxUploadOffers is how many choices of files wait for an answer at most. Only one can
// be on screen: the others are of windows that were reloaded.
const maxUploadOffers = 8

// fileDialogs asks the user for files of this computer. No choice is an empty one.
type fileDialogs interface {
	// chooseTarget asks where to save a file, and about replacing the one that is there.
	chooseTarget(name string) (string, error)
	chooseFiles() ([]string, error)
}

// wailsFileDialogs are the dialogs of the operating system, over the window in use.
type wailsFileDialogs struct{ wails *application.App }

func (w wailsFileDialogs) chooseTarget(name string) (string, error) {
	dialog := w.wails.Dialog.SaveFile().SetFilename(name).CanCreateDirectories(true)
	if window := w.wails.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

func (w wailsFileDialogs) chooseFiles() ([]string, error) {
	dialog := w.wails.Dialog.OpenFile().CanChooseFiles(true)
	if window := w.wails.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForMultipleSelection()
}

// UploadOffer is what the user chose to upload. The paths on this computer stay in the
// backend, which uploads nothing that did not come from its own dialog.
//
//	UploadOffer{ID: "…", Names: []string{"app.conf"}, Taken: []string{}}
type UploadOffer struct {
	ID    string   `json:"id"`
	Names []string `json:"names"`
	// Taken are those that something in the folder already has.
	Taken []string `json:"taken"`
}

// pendingUpload is an UploadOffer that was not answered.
type pendingUpload struct {
	id      string
	session session.ID
	folder  string
	paths   []string
	taken   []string
}

// uploadOffers keeps the pending uploads, the oldest first.
type uploadOffers struct {
	mutex   sync.Mutex
	pending []pendingUpload
}

func (o *uploadOffers) add(upload pendingUpload) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.pending = append(o.pending, upload)
	if excess := len(o.pending) - maxUploadOffers; excess > 0 {
		o.pending = slices.Delete(o.pending, 0, excess)
	}
}

func (o *uploadOffers) take(id string) (pendingUpload, bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	index := slices.IndexFunc(o.pending, func(upload pendingUpload) bool { return upload.id == id })
	if index < 0 {
		return pendingUpload{}, false
	}
	found := o.pending[index]
	o.pending = slices.Delete(o.pending, index, index+1)
	return found, true
}

// ChooseUploads asks the user for files to copy to a folder of the server, and looks
// which names are taken there. Nothing is copied before StartUpload. Without a choice
// the offer has no names.
//
//	offer, err := service.ChooseUploads(ctx, id, "/srv/app")
func (f *FilesService) ChooseUploads(ctx context.Context, id session.ID, folder string) (UploadOffer, error) {
	paths, err := f.dialogs.chooseFiles()
	if err != nil {
		return UploadOffer{}, &CodedError{Code: codeFilesDialog, Detail: err.Error()}
	}
	offer := UploadOffer{ID: rand.Text(), Names: []string{}, Taken: []string{}}
	if len(paths) == 0 {
		return offer, nil
	}
	slices.Sort(paths)
	for _, chosen := range paths {
		offer.Names = append(offer.Names, filepath.Base(chosen))
	}
	taken, err := f.browser.Taken(ctx, id, folder, offer.Names)
	if err != nil {
		return coded(UploadOffer{}, err)
	}
	offer.Taken = append(offer.Taken, taken...)
	f.offers.add(pendingUpload{id: offer.ID, session: id, folder: folder, paths: paths, taken: taken})
	return offer, nil
}

// StartUpload copies the files of an offer. replaces is the answer of the user about the
// names that are taken: without it those files are left out.
//
//	err := service.StartUpload(offer.ID, false)
func (f *FilesService) StartUpload(offerID string, replaces bool) error {
	upload, isPending := f.offers.take(offerID)
	if !isPending {
		return &CodedError{Code: codeFilesNoOffer, Detail: "offer not found: expected the ID of a pending one"}
	}
	picks := []files.Pick{}
	for _, chosen := range upload.paths {
		isTaken := slices.Contains(upload.taken, filepath.Base(chosen))
		if replaces || !isTaken {
			picks = append(picks, files.Pick{Path: chosen, Replaces: isTaken})
		}
	}
	if len(picks) == 0 {
		return nil
	}
	_, err := coded(f.copies.Upload(upload.session, upload.folder, picks))
	return err
}

// DropUpload forgets an offer that the user turned down.
//
//	service.DropUpload(offer.ID)
func (f *FilesService) DropUpload(offerID string) { f.offers.take(offerID) }

// DownloadFile asks the user where to save a file of the server, and starts to copy it.
// It does nothing when they choose no place.
//
//	err := service.DownloadFile(id, "/var/log/app.log")
func (f *FilesService) DownloadFile(id session.ID, remotePath string) error {
	target, err := f.dialogs.chooseTarget(localName(path.Base(remotePath)))
	if err != nil {
		return &CodedError{Code: codeFilesDialog, Detail: err.Error()}
	}
	if target == "" {
		return nil
	}
	_, err = coded(f.copies.Download(id, remotePath, target))
	return err
}

// CancelCopy stops an upload or a download, and removes what is not complete.
//
//	service.CancelCopy(status.ID)
func (f *FilesService) CancelCopy(id files.CopyID) { f.copies.Cancel(id) }

// localName is the name that is proposed for a download. The one on the server can hold
// characters that do not show, and it is drawn by a dialog of the system.
func localName(name string) string {
	return strings.Map(func(char rune) rune {
		if !unicode.IsPrint(char) {
			return '_'
		}
		return char
	}, name)
}
