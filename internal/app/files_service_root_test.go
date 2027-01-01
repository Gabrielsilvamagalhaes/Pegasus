package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeRootFiles keeps the passwords it got, and answers all but Password with a refusal.
type FakeRootFiles struct {
	Password vault.Secret
	Got      []string
}

func (f *FakeRootFiles) take(password vault.Secret) error {
	f.Got = append(f.Got, string(password))
	switch password {
	case f.Password:
		return nil
	case "":
		return sftpchannel.ErrSudoPasswordNeeded
	default:
		return sftpchannel.ErrSudoRefused
	}
}

func (f *FakeRootFiles) List(_ context.Context, _ session.ID, password vault.Secret, target string) (files.Listing, error) {
	return files.Listing{Path: target}, f.take(password)
}

func (f *FakeRootFiles) Open(_ context.Context, _ session.ID, password vault.Secret, target string) (files.OpenedFile, error) {
	return files.OpenedFile{Path: target}, f.take(password)
}

func (f *FakeRootFiles) Save(
	_ context.Context, _ session.ID, password vault.Secret, _, _ string, expected files.Version,
) (files.Version, error) {
	return expected + "+", f.take(password)
}

func (f *FakeRootFiles) SaveNew(context.Context, session.ID, vault.Secret, string, string) (files.Version, error) {
	return "new", nil
}

// FakeSudoPasswords has Saved for every host until it is refused.
type FakeSudoPasswords struct {
	Saved   vault.Secret
	Login   ssh.Target
	Refused []host.ID
}

func (f *FakeSudoPasswords) SudoPassword(_ context.Context, _ host.ID, login ssh.Target) (vault.Secret, error) {
	f.Login = login
	if f.Saved == "" {
		return "", vault.ErrNotFound
	}
	if len(f.Refused) > 0 {
		return "", session.ErrSudoPasswordRefused
	}
	return f.Saved, nil
}

func (f *FakeSudoPasswords) NoteRefused(id host.ID) { f.Refused = append(f.Refused, id) }

// FakeEntries has the session "s" of a saved host and "quick" of none.
type FakeEntries struct{}

func (FakeEntries) entry(id session.ID) (session.Entry, error) {
	switch id {
	case "s":
		return session.Entry{SessionID: id, HostID: "h", Address: "web", Port: 22, User: "deploy"}, nil
	case "quick":
		return session.Entry{SessionID: id}, nil
	default:
		return session.Entry{}, session.ErrUnknownSession
	}
}

func rootService(root *FakeRootFiles, passwords *FakeSudoPasswords) *FilesService {
	return (&filesParts{}).service().withRoot(rootAccess{files: root, sessions: FakeEntries{}, passwords: passwords})
}

func TestTheFilesOfRootAreReachedWithTheTypedPassword(t *testing.T) {
	root := &FakeRootFiles{Password: "typed"}
	service, ctx := rootService(root, &FakeSudoPasswords{Saved: "saved"}), t.Context()
	listing, listErr := service.ListFolderAsRoot(ctx, "s", "/a", "typed")
	opened, openErr := service.OpenFileAsRoot(ctx, "s", "/a/b", "typed")
	version, saveErr := service.SaveFileAsRoot(ctx, "s", "/a/b", "text", "v", "typed")
	created, createErr := service.SaveNewFileAsRoot(ctx, "s", "/a/c", "text", "typed")
	if err := errors.Join(listErr, openErr, saveErr, createErr); err != nil {
		t.Fatal(err)
	}
	if listing.Path != "/a" || opened.Path != "/a/b" || version != "v+" || created != "new" {
		t.Errorf("answers = %v %v %v %v", listing, opened, version, created)
	}
	if want := []string{"typed", "typed", "typed"}; !slices.Equal(root.Got, want) {
		t.Errorf("sudo got %q, want %q", root.Got, want)
	}
	_, err := service.OpenFileAsRoot(ctx, "s", "/a", "two\nlines")
	expectFilesCode(t, err, codeSudoInvalidPassword)
	if len(root.Got) != 3 {
		t.Errorf("sudo got %q, want nothing of a password that is no line", root.Got)
	}
}

func TestTheSavedPasswordIsTriedOnceWhenNothingWasTyped(t *testing.T) {
	root, passwords := &FakeRootFiles{Password: "right"}, &FakeSudoPasswords{Saved: "outdated"}
	service := rootService(root, passwords)
	for range 2 {
		if _, err := service.OpenFileAsRoot(t.Context(), "s", "/a", ""); err == nil {
			t.Error("OpenFileAsRoot() succeeded, want a refusal")
		}
	}
	// The second try finds out whether sudo asks at all, and locks no account.
	if want := []string{"outdated", ""}; !slices.Equal(root.Got, want) {
		t.Errorf("sudo got %q, want %q", root.Got, want)
	}
	if !slices.Equal(passwords.Refused, []host.ID{"h"}) || passwords.Login != (ssh.Target{
		Endpoint: ssh.Endpoint{Address: "web", Port: 22}, User: "deploy",
	}) {
		t.Errorf("refused %q for %+v, want the host and the login of the session", passwords.Refused, passwords.Login)
	}
	if _, err := service.OpenFileAsRoot(t.Context(), "s", "/a", "wrong"); err == nil || len(passwords.Refused) != 1 {
		t.Errorf("a typed password that is wrong: %v, refused %q; want the saved one left alone", err, passwords.Refused)
	}
}

func TestASessionOfNoSavedHostHasNoSavedPassword(t *testing.T) {
	root := &FakeRootFiles{}
	service := rootService(root, &FakeSudoPasswords{Saved: "of somebody else"})
	for _, id := range []session.ID{"quick", "gone"} {
		if _, err := service.OpenFileAsRoot(t.Context(), id, "/a", ""); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{"", ""}; !slices.Equal(root.Got, want) {
		t.Errorf("sudo got %q, want no password", root.Got)
	}
}

func TestTheLogHasNeitherThePasswordNorThePath(t *testing.T) {
	var log bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	_, err := rootService(&FakeRootFiles{}, &FakeSudoPasswords{}).OpenFileAsRoot(t.Context(), "s", "/etc/secret", "typed-pw")
	if err == nil || strings.Contains(err.Error(), "typed-pw") {
		t.Errorf("error = %v, want one without the password", err)
	}
	if text := log.String(); !strings.Contains(text, "files_used_sudo") || strings.Contains(text, "typed-pw") || strings.Contains(text, "secret") {
		t.Errorf("log = %s, want the call alone", text)
	}
}
