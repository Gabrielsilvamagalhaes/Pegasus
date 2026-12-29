package app

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// Failure codes of this service, translated under errors in locales/en/hosticons.json.
// An icon that cannot be saved brings its own.
const (
	codeHostIconsStorage   ErrorCode = "hosticons.storage"
	codeHostIconsDialog    ErrorCode = "hosticons.dialog"
	codeHostIconsNotImage  ErrorCode = "hosticons.not_image"
	codeHostIconsLargeFile ErrorCode = "hosticons.large_file"
	codeHostIconsReadFile  ErrorCode = "hosticons.read_file"
)

// hostIconsChanged is the event about an icon that changed without the user.
const hostIconsChanged = "hosticons:changed"

// maxIconFile is the largest file the user can choose as an icon.
const maxIconFile = 1 << 20

// hostIcons is the part of host.Repository this service uses.
type hostIcons interface {
	Icons(ctx context.Context) ([]host.ShownIcon, error)
	SetIcon(ctx context.Context, id host.ID, icon host.Icon) error
}

// iconFileDialog asks the user for an image file. No choice is empty.
type iconFileDialog interface {
	chooseIconFile() (string, error)
}

// wailsIconFileDialog is the dialog of the operating system, over the window in use.
type wailsIconFileDialog struct{ wails *application.App }

func (w wailsIconFileDialog) chooseIconFile() (string, error) {
	dialog := w.wails.Dialog.OpenFile().CanChooseFiles(true).
		SetTitle("Choose an image").AddFilter("PNG or SVG image", "*.png;*.svg")
	if window := w.wails.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// HostIconService is the frontend's access to the icons of the hosts.
//
//	service := NewHostIconService(repository, dialog, systems.Close)
type HostIconService struct {
	icons  hostIcons
	dialog iconFileDialog
	// close ends what finds the automatic icons.
	close func()
}

// NewHostIconService returns the service over icons. It calls closeSystems with the application.
//
//	application.NewService(NewHostIconService(deps.hosts, dialog, systems.Close))
func NewHostIconService(icons hostIcons, dialog iconFileDialog, closeSystems func()) *HostIconService {
	return &HostIconService{icons: icons, dialog: dialog, close: closeSystems}
}

func composeHostIcons(wails *application.App, registry *session.Registry, hosts *host.Repository) *HostIconService {
	systems := session.NewHostSystems(registry, hosts, func() { wails.Event.Emit(hostIconsChanged) })
	return NewHostIconService(hosts, wailsIconFileDialog{wails}, systems.Close)
}

// ServiceShutdown is called by Wails when the application ends.
//
//	err := service.ServiceShutdown()
func (h *HostIconService) ServiceShutdown() error {
	h.close()
	return nil
}

// ListHostIcons returns the icon of every saved host.
//
//	icons, err := service.ListHostIcons(ctx)
func (h *HostIconService) ListHostIcons(ctx context.Context) ([]host.ShownIcon, error) {
	icons, err := h.icons.Icons(ctx)
	if err != nil {
		return nil, codeError(err, hostIconsFailureCode)
	}
	return icons, nil
}

// SetHostIcon saves the icon of a host.
//
//	err := service.SetHostIcon(ctx, id, host.Icon{Kind: host.AutomaticIcon})
func (h *HostIconService) SetHostIcon(ctx context.Context, id host.ID, icon host.Icon) error {
	if err := h.icons.SetIcon(ctx, id, icon); err != nil {
		return codeError(err, hostIconsFailureCode)
	}
	return nil
}

// ChooseIconImage asks the user for a PNG or SVG file and returns it as a data URL,
// which the interface draws into a small PNG. Without a choice it is empty.
//
//	url, err := service.ChooseIconImage() // "data:image/svg+xml;base64,…"
func (h *HostIconService) ChooseIconImage() (string, error) {
	path, err := h.dialog.chooseIconFile()
	if err != nil {
		return "", &CodedError{Code: codeHostIconsDialog, Detail: err.Error()}
	}
	if path == "" {
		return "", nil
	}
	content, err := readIconFile(path)
	if err != nil {
		return "", err
	}
	kind := imageKindOf(content)
	if kind == "" {
		return "", &CodedError{Code: codeHostIconsNotImage, Detail: fmt.Sprintf("invalid image %q: expected PNG or SVG", path)}
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(content), nil
}

func readIconFile(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, &CodedError{Code: codeHostIconsReadFile, Detail: err.Error()}
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxIconFile+1))
	if err != nil {
		return nil, &CodedError{Code: codeHostIconsReadFile, Detail: err.Error()}
	}
	if len(content) > maxIconFile {
		detail := fmt.Sprintf("image %q is too large: expected at most %d bytes", path, maxIconFile)
		return nil, &CodedError{Code: codeHostIconsLargeFile, Detail: detail}
	}
	return content, nil
}

// imageKindOf goes by the content: the name of a file says nothing.
func imageKindOf(content []byte) string {
	switch {
	case bytes.HasPrefix(content, []byte("\x89PNG\r\n\x1a\n")):
		return "image/png"
	case utf8.Valid(content) && bytes.Contains(content, []byte("<svg")):
		return "image/svg+xml"
	}
	return ""
}

// hostIconsFailureCode covers what carries no code of its own: the database.
func hostIconsFailureCode(error) ErrorCode { return codeHostIconsStorage }
