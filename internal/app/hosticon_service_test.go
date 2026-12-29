package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeHostIcons keeps one icon. Err fails every call.
type FakeHostIcons struct {
	Saved host.Icon
	Err   error
}

func (f *FakeHostIcons) Icons(context.Context) ([]host.ShownIcon, error) {
	return []host.ShownIcon{{HostID: "h1", Icon: f.Saved}}, f.Err
}

func (f *FakeHostIcons) SetIcon(_ context.Context, _ host.ID, icon host.Icon) error {
	if f.Err == nil {
		f.Saved = icon
	}
	return f.Err
}

// FakeIconFileDialog chooses Chosen.
type FakeIconFileDialog struct {
	Chosen string
	Err    error
}

func (f FakeIconFileDialog) chooseIconFile() (string, error) { return f.Chosen, f.Err }

func expectIconCode(t *testing.T, err error, want ErrorCode) {
	t.Helper()
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != want {
		t.Errorf("error = %v, want code %q", err, want)
	}
}

func TestHostIconServiceSavesAndLists(t *testing.T) {
	isClosed := false
	service := NewHostIconService(&FakeHostIcons{}, FakeIconFileDialog{}, func() { isClosed = true })
	icon := host.Icon{Kind: host.SystemIcon, Name: "debian"}
	if err := service.SetHostIcon(context.Background(), "h1", icon); err != nil {
		t.Fatalf("SetHostIcon() error = %v", err)
	}
	if icons, err := service.ListHostIcons(context.Background()); err != nil || icons[0].Icon != icon {
		t.Errorf("ListHostIcons() = %+v, %v; want %+v", icons, err, icon)
	}
	if err := service.ServiceShutdown(); err != nil || !isClosed {
		t.Errorf("ServiceShutdown() = %v, closed %t; want closed", err, isClosed)
	}
}

func TestHostIconServiceCodesAStorageFailure(t *testing.T) {
	service := NewHostIconService(&FakeHostIcons{Err: errors.New("disk")}, FakeIconFileDialog{}, func() {})
	_, listErr := service.ListHostIcons(context.Background())
	expectIconCode(t, listErr, codeHostIconsStorage)
	expectIconCode(t, service.SetHostIcon(context.Background(), "h1", host.Icon{}), codeHostIconsStorage)
}

func TestChooseIconImage(t *testing.T) {
	cases := map[string]struct {
		content string
		prefix  string
		code    ErrorCode
	}{
		"png":   {"\x89PNG\r\n\x1a\nrest", "data:image/png;base64,", ""},
		"svg":   {`<?xml version="1.0"?><svg/>`, "data:image/svg+xml;base64,", ""},
		"text":  {"hello", "", codeHostIconsNotImage},
		"large": {strings.Repeat("a", maxIconFile+1), "", codeHostIconsLargeFile},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "icon")
			if err := os.WriteFile(path, []byte(test.content), 0o600); err != nil {
				t.Fatal(err)
			}
			url, err := NewHostIconService(nil, FakeIconFileDialog{Chosen: path}, nil).ChooseIconImage()
			if test.code != "" {
				expectIconCode(t, err, test.code)
				return
			}
			if err != nil || !strings.HasPrefix(url, test.prefix) {
				t.Errorf("ChooseIconImage() = %.40q, %v; want %q", url, err, test.prefix)
			}
		})
	}
}

func TestChooseIconImageWithoutAFile(t *testing.T) {
	if url, err := NewHostIconService(nil, FakeIconFileDialog{}, nil).ChooseIconImage(); url != "" || err != nil {
		t.Errorf("ChooseIconImage() without a choice = %q, %v; want nothing", url, err)
	}
	_, err := NewHostIconService(nil, FakeIconFileDialog{Err: errors.New("no dialog")}, nil).ChooseIconImage()
	expectIconCode(t, err, codeHostIconsDialog)
	_, err = NewHostIconService(nil, FakeIconFileDialog{Chosen: filepath.Join(t.TempDir(), "gone")}, nil).ChooseIconImage()
	expectIconCode(t, err, codeHostIconsReadFile)
}
