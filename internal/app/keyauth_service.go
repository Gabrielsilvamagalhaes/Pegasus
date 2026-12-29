package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Failure codes of this service, translated under errors in locales/en/keyauth.json.
// Invalid input, a host that is gone and a key file bring their own.
const (
	codeKeyAuthStorage ErrorCode = "keyauth.storage"
	codeKeyAuthDialog  ErrorCode = "keyauth.dialog"
)

// hostAuthentications is the part of host.Repository this service uses.
type hostAuthentications interface {
	Authentication(ctx context.Context, id host.ID) (host.Authentication, error)
	SetAuthentication(ctx context.Context, id host.ID, authentication host.Authentication) error
}

// keyFileDialog asks the user for a file, starting in folder. No choice is empty.
type keyFileDialog interface {
	chooseKeyFile(folder string) (string, error)
}

// wailsKeyFileDialog is the dialog of the operating system, over the window in use.
type wailsKeyFileDialog struct{ wails *application.App }

func (w wailsKeyFileDialog) chooseKeyFile(folder string) (string, error) {
	// Keys are in a folder whose name starts with a dot.
	dialog := w.wails.Dialog.OpenFile().CanChooseFiles(true).ShowHiddenFiles(true).
		SetTitle("Choose the private key file").SetDirectory(folder)
	if window := w.wails.Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	return dialog.PromptForSingleSelection()
}

// KeyAuthService is the frontend's access to how each host authenticates. Of a
// key file it tells what kind it is, never its content.
//
//	service := NewKeyAuthService(repository, files, dialog)
type KeyAuthService struct {
	hosts  hostAuthentications
	files  session.KeyFiles
	dialog keyFileDialog
	// home is what ~ stands for, empty when it is not known.
	home string
}

// NewKeyAuthService returns the service over hosts and the key files of this computer.
//
//	application.NewService(NewKeyAuthService(deps.hosts, session.NewDiskKeyFiles(), dialog))
func NewKeyAuthService(hosts hostAuthentications, files session.KeyFiles, dialog keyFileDialog) *KeyAuthService {
	home, err := os.UserHomeDir()
	if err != nil {
		home = "" // the dialog then starts where the system wants
	}
	return &KeyAuthService{hosts: hosts, files: files, dialog: dialog, home: home}
}

// ChooseKeyFile asks the user for a key file and returns its path, which starts
// with ~/ inside the home folder. Without a choice it is empty.
//
//	path, err := service.ChooseKeyFile() // "~/.ssh/id_ed25519"
func (k *KeyAuthService) ChooseKeyFile() (string, error) {
	chosen, err := k.dialog.chooseKeyFile(k.keyFolder())
	if err != nil {
		return "", &CodedError{Code: codeKeyAuthDialog, Detail: err.Error()}
	}
	inHome, isInHome := strings.CutPrefix(chosen, k.home+string(filepath.Separator))
	if k.home == "" || !isInHome {
		return chosen, nil
	}
	return "~/" + filepath.ToSlash(inHome), nil
}

// CheckKeyFile tells what the file at path is, or why Pegasus cannot use it.
//
//	facts, err := service.CheckKeyFile("~/.ssh/id_ed25519")
func (k *KeyAuthService) CheckKeyFile(path string) (ssh.KeyFacts, error) {
	facts, err := session.CheckKeyFile(k.files, path)
	if err != nil {
		return ssh.KeyFacts{}, codeError(err, keyAuthFailureCode)
	}
	return facts, nil
}

// keyFolder is ~/.ssh, or the home folder of a user without one.
func (k *KeyAuthService) keyFolder() string {
	folder := filepath.Join(k.home, ".ssh")
	if info, err := os.Stat(folder); err == nil && info.IsDir() {
		return folder
	}
	return k.home
}

// HostAuthentication returns how the host authenticates.
//
//	authentication, err := service.HostAuthentication(ctx, id)
func (k *KeyAuthService) HostAuthentication(ctx context.Context, id host.ID) (host.Authentication, error) {
	authentication, err := k.hosts.Authentication(ctx, id)
	if err != nil {
		return host.Authentication{}, codeError(err, keyAuthFailureCode)
	}
	return authentication, nil
}

// SetHostAuthentication saves how the host authenticates.
//
//	err := service.SetHostAuthentication(ctx, id, host.Authentication{Method: host.PasswordAuth})
func (k *KeyAuthService) SetHostAuthentication(
	ctx context.Context, id host.ID, authentication host.Authentication,
) error {
	if err := k.hosts.SetAuthentication(ctx, id, authentication); err != nil {
		return codeError(err, keyAuthFailureCode)
	}
	return nil
}

// keyAuthFailureCode covers what carries no code of its own: the database.
func keyAuthFailureCode(error) ErrorCode { return codeKeyAuthStorage }
