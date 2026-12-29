package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeAuthenticationRepository keeps one authentication. Err fails every call.
type FakeAuthenticationRepository struct {
	Saved host.Authentication
	Err   error
}

func (f *FakeAuthenticationRepository) Authentication(context.Context, host.ID) (host.Authentication, error) {
	return f.Saved, f.Err
}

func (f *FakeAuthenticationRepository) SetAuthentication(
	_ context.Context, _ host.ID, authentication host.Authentication,
) error {
	if f.Err == nil {
		f.Saved = authentication
	}
	return f.Err
}

// FakeKeyFileDialog chooses Chosen and keeps the folder it started in.
type FakeKeyFileDialog struct {
	Chosen string
	Err    error
	Folder string
}

func (f *FakeKeyFileDialog) chooseKeyFile(folder string) (string, error) {
	f.Folder = folder
	return f.Chosen, f.Err
}

// FakeKeyFiles has no file.
type FakeKeyFiles struct{}

func (FakeKeyFiles) ReadKey(string) ([]byte, error) { return nil, fs.ErrNotExist }

func newTestKeyAuth(hosts hostAuthentications) *KeyAuthService {
	return NewKeyAuthService(hosts, FakeKeyFiles{}, &FakeKeyFileDialog{})
}

func TestChooseKeyFileStartsWithTheKeysAndShortensTheHome(t *testing.T) {
	home := t.TempDir()
	cases := map[string]string{
		filepath.Join(home, ".ssh", "id"): "~/.ssh/id",
		"/media/usb/id":                   "/media/usb/id",
		home + "-other/id":                home + "-other/id",
		"":                                "",
	}
	for chosen, want := range cases {
		dialog := &FakeKeyFileDialog{Chosen: chosen}
		service := NewKeyAuthService(&FakeAuthenticationRepository{}, FakeKeyFiles{}, dialog)
		service.home = home
		if got, err := service.ChooseKeyFile(); err != nil || got != want {
			t.Errorf("ChooseKeyFile() = %q, %v; want %q", got, err, want)
		}
		if dialog.Folder != home {
			t.Errorf("started in %q, want the home folder without a .ssh", dialog.Folder)
		}
	}
	if err := os.Mkdir(filepath.Join(home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	dialog := &FakeKeyFileDialog{}
	service := NewKeyAuthService(&FakeAuthenticationRepository{}, FakeKeyFiles{}, dialog)
	service.home = home
	if _, err := service.ChooseKeyFile(); err != nil || dialog.Folder != filepath.Join(home, ".ssh") {
		t.Errorf("started in %q, %v; want ~/.ssh", dialog.Folder, err)
	}
}

func TestKeyAuthServiceCodesWhatTheKeyFileSays(t *testing.T) {
	service := newTestKeyAuth(&FakeAuthenticationRepository{})
	var coded *CodedError
	if _, err := service.CheckKeyFile("/keys/id"); !errors.As(err, &coded) || coded.Code != "keyauth.missing" {
		t.Errorf("CheckKeyFile() error = %v, want keyauth.missing", err)
	}
	service.dialog = &FakeKeyFileDialog{Err: errors.New("no portal")}
	if _, err := service.ChooseKeyFile(); !errors.As(err, &coded) || coded.Code != codeKeyAuthDialog {
		t.Errorf("ChooseKeyFile() error = %v, want %s", err, codeKeyAuthDialog)
	}
}

func TestKeyAuthServiceSavesAndReadsTheAuthentication(t *testing.T) {
	service := newTestKeyAuth(&FakeAuthenticationRepository{})
	want := host.Authentication{Method: host.KeyAuth, KeyPath: "/keys/id"}
	if err := service.SetHostAuthentication(t.Context(), "h1", want); err != nil {
		t.Fatalf("SetHostAuthentication() error = %v", err)
	}
	if got, err := service.HostAuthentication(t.Context(), "h1"); err != nil || got != want {
		t.Errorf("HostAuthentication() = %+v, %v; want %+v", got, err, want)
	}
}

func TestKeyAuthServiceCodesItsFailures(t *testing.T) {
	cases := map[ErrorCode]error{
		"keyauth.storage":       errors.New("disk full"),
		"keyauth.path_required": host.Authentication{Method: host.KeyAuth}.Validate(),
	}
	for code, cause := range cases {
		service := newTestKeyAuth(&FakeAuthenticationRepository{Err: cause})
		_, readErr := service.HostAuthentication(t.Context(), "h1")
		for _, err := range []error{readErr, service.SetHostAuthentication(t.Context(), "h1", host.Authentication{})} {
			var coded *CodedError
			if !errors.As(err, &coded) || coded.Code != code {
				t.Errorf("error = %v, want %s", err, code)
			}
		}
	}
}
