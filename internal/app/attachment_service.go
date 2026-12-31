package app

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"log/slog"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

// codeChatAttachDialog is translated under errors in locales/en/chat.json.
const codeChatAttachDialog ErrorCode = "chat.attach_dialog"

// chatFilesDropped is the event with the ID of what the user dropped on the chat.
const chatFilesDropped = "chat:files-dropped"

// attachmentDialog asks the user for files of this computer. No choice is an empty one.
type attachmentDialog interface {
	chooseFiles() ([]string, error)
}

// textClipboard is the clipboard of the desktop. *application.ClipboardManager implements it.
type textClipboard interface {
	Text() (string, bool)
}

// AttachedFile is a file the message has now.
//
//	AttachedFile{File: content.File, Preview: "data:image/png;base64,…"}
type AttachedFile struct {
	attachment.File
	// Preview is an image as a data URL, and empty for other files.
	Preview string `json:"preview"`
}

// AttachmentRefusal is a file the message does not get.
//
//	AttachmentRefusal{Name: "id_ed25519", Reason: "secret"}
type AttachmentRefusal struct {
	Name string `json:"name"`
	// Reason is a key under attachments.refusals in locales/en/chat.json.
	Reason string `json:"reason"`
	// Size is in bytes, and 0 when the reason is another one.
	Size int64 `json:"size"`
}

// AttachmentOutcome is what became of the files the user picked, in their order.
//
//	outcome, err := service.ChooseAttachments(held)
type AttachmentOutcome struct {
	Files    []AttachedFile      `json:"files"`
	Refusals []AttachmentRefusal `json:"refusals"`
}

// PastedFile is a file from the clipboard, which has no path.
//
//	PastedFile{Name: "Pasted image", Data: png}
type PastedFile struct {
	Name string `json:"name"`
	Data []byte `json:"data"`
}

// droppedFiles are the paths of the last drop, which wait for the interface to say what
// the message has already.
type droppedFiles struct {
	mutex sync.Mutex
	id    string
	paths []string
}

func (d *droppedFiles) put(paths []string) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.id, d.paths = rand.Text(), paths
	return d.id
}

func (d *droppedFiles) take(id string) []string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if id != d.id {
		return nil
	}
	paths := d.paths
	d.id, d.paths = "", nil
	return paths
}

// AttachmentService attaches files of this computer to a message of the chat. It reads
// none that the user did not choose, drop or paste: a path never comes from the
// interface.
//
//	service := NewAttachmentService(deps.attachments, dialogs, wails.Clipboard, wails.Event.Emit)
type AttachmentService struct {
	shelf  *attachment.Shelf
	dialog attachmentDialog
	copied textClipboard
	emit   func(string, ...any) bool
	drops  droppedFiles
}

// NewAttachmentService returns the service that puts the files on shelf.
//
//	application.NewService(NewAttachmentService(deps.attachments, dialogs, wails.Clipboard, wails.Event.Emit))
func NewAttachmentService(
	shelf *attachment.Shelf, dialog attachmentDialog, copied textClipboard, emit func(string, ...any) bool,
) *AttachmentService {
	return &AttachmentService{shelf: shelf, dialog: dialog, copied: copied, emit: emit}
}

// watchDrops hears of the files that are dropped on the chat, which is the only place of
// the window with the attribute data-file-drop-target.
func (a *AttachmentService) watchDrops(window application.Window) {
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(event *application.WindowEvent) {
		a.noteDrop(event.Context().DroppedFiles())
	})
}

func (a *AttachmentService) noteDrop(paths []string) {
	if len(paths) > 0 {
		a.emit(chatFilesDropped, a.drops.put(paths))
	}
}

// ChooseAttachments asks the user for files and attaches them to the message that has
// those in held.
//
//	outcome, err := service.ChooseAttachments([]attachment.ID{first.ID})
func (a *AttachmentService) ChooseAttachments(held []attachment.ID) (AttachmentOutcome, error) {
	paths, err := a.dialog.chooseFiles()
	if err != nil {
		return AttachmentOutcome{}, &CodedError{Code: codeChatAttachDialog, Detail: err.Error()}
	}
	return a.attachPaths(paths, held), nil
}

// AttachDropped attaches what the user dropped, by the ID in the event of it.
//
//	outcome := service.AttachDropped(id, held)
func (a *AttachmentService) AttachDropped(dropID string, held []attachment.ID) AttachmentOutcome {
	return a.attachPaths(a.drops.take(dropID), held)
}

// AttachPasted attaches what the user pasted.
//
//	outcome := service.AttachPasted([]PastedFile{{Name: "Pasted image", Data: png}}, held)
func (a *AttachmentService) AttachPasted(pasted []PastedFile, held []attachment.ID) AttachmentOutcome {
	round := a.newRound(held)
	for _, file := range pasted {
		round.attach(file.Name, func() (attachment.Content, error) {
			return attachment.FromBytes(file.Name, file.Data)
		})
	}
	return round.outcome
}

// AttachCopied attaches the files that the user copied in a file manager and pasted here.
// WebKitGTK tells a page that there are some, and neither which nor what is in them (seen in
// 2.52), so the clipboard is read here.
//
//	outcome := service.AttachCopied(held)
func (a *AttachmentService) AttachCopied(held []attachment.ID) AttachmentOutcome {
	text, _ := a.copied.Text()
	return a.attachPaths(copiedPaths(text), held)
}

// copiedPaths reads what file managers put beside the files as text: a path or a file URL
// in each line.
func copiedPaths(text string) []string {
	var paths []string
	for line := range strings.Lines(text) {
		path := strings.TrimRight(line, "\r\n")
		if address, err := url.Parse(path); err == nil && address.Scheme == "file" {
			path = address.Path
		}
		if filepath.IsAbs(path) {
			paths = append(paths, path)
		}
	}
	return paths
}

// RemoveAttachment forgets a file that the user took off the message.
//
//	service.RemoveAttachment(file.ID)
func (a *AttachmentService) RemoveAttachment(id attachment.ID) { a.shelf.Remove(id) }

func (a *AttachmentService) attachPaths(paths []string, held []attachment.ID) AttachmentOutcome {
	round := a.newRound(held)
	for _, path := range paths {
		round.attach(filepath.Base(path), func() (attachment.Content, error) { return attachment.Read(path) })
	}
	return round.outcome
}

// attachmentRound attaches the files the user picked at once.
type attachmentRound struct {
	shelf   *attachment.Shelf
	held    []attachment.ID
	outcome AttachmentOutcome
}

func (a *AttachmentService) newRound(held []attachment.ID) *attachmentRound {
	empty := AttachmentOutcome{Files: []AttachedFile{}, Refusals: []AttachmentRefusal{}}
	return &attachmentRound{shelf: a.shelf, held: slices.Clone(held), outcome: empty}
}

func (r *attachmentRound) attach(name string, read func() (attachment.Content, error)) {
	content, err := r.keep(read)
	if err != nil {
		refusal := refusalOf(name, err)
		slog.Info("chat_file_refused", "reason", refusal.Reason)
		r.outcome.Refusals = append(r.outcome.Refusals, refusal)
		return
	}
	r.held = append(r.held, content.ID)
	r.outcome.Files = append(r.outcome.Files, AttachedFile{File: content.File, Preview: previewOf(content)})
}

func (r *attachmentRound) keep(read func() (attachment.Content, error)) (attachment.Content, error) {
	// Before anything is read: a folder of photos can be dropped.
	if len(r.held) >= attachment.MaxFiles {
		return attachment.Content{}, attachment.ErrTooMany
	}
	content, err := read()
	if err != nil {
		return attachment.Content{}, err
	}
	return content, r.shelf.Add(content, r.held)
}

func previewOf(content attachment.Content) string {
	if content.Kind != attachment.KindImage {
		return ""
	}
	return "data:" + content.MediaType + ";base64," + base64.StdEncoding.EncodeToString(content.Data)
}

// refusalReasons has the key of each reason under attachments.refusals.
var refusalReasons = []struct {
	cause  error
	reason string
}{
	{attachment.ErrSecret, "secret"},
	{attachment.ErrKind, "kind"},
	{attachment.ErrTextTooLarge, "text_too_large"},
	{attachment.ErrTooLarge, "too_large"},
	{attachment.ErrEmpty, "empty"},
	{attachment.ErrTooMany, "too_many"},
	{attachment.ErrTotalTooLarge, "total_too_large"},
}

func refusalOf(name string, err error) AttachmentRefusal {
	refusal := AttachmentRefusal{Name: name, Reason: "unusable"}
	for _, known := range refusalReasons {
		if errors.Is(err, known.cause) {
			refusal.Reason = known.reason
		}
	}
	if tooLarge, isSize := errors.AsType[*attachment.SizeError](err); isSize {
		refusal.Size = tooLarge.Size
	}
	return refusal
}
