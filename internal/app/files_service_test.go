package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeFileBrowser answers every call with what it was asked, or with Err.
type FakeFileBrowser struct {
	Err   error
	Names []string // that are taken
	Calls []string
}

func (f *FakeFileBrowser) note(call ...string) (string, error) {
	f.Calls = append(f.Calls, call...)
	return call[len(call)-1], f.Err
}

func (f *FakeFileBrowser) List(_ context.Context, _ session.ID, target string) (files.Listing, error) {
	path, err := f.note("list", target)
	return files.Listing{Path: path}, err
}

func (f *FakeFileBrowser) Open(_ context.Context, _ session.ID, target string) (files.OpenedFile, error) {
	path, err := f.note("open", target)
	return files.OpenedFile{Path: path}, err
}

func (f *FakeFileBrowser) Save(_ context.Context, _ session.ID, target, _ string, expected files.Version) (files.Version, error) {
	_, err := f.note("save", target)
	return expected + "+", err
}

func (f *FakeFileBrowser) SaveNew(_ context.Context, _ session.ID, target, _ string) (files.Version, error) {
	_, err := f.note("saveNew", target)
	return "new", err
}

func (f *FakeFileBrowser) CreateFile(_ context.Context, _ session.ID, folder, name string) (string, error) {
	return f.note("createFile", folder+"/"+name)
}

func (f *FakeFileBrowser) CreateFolder(_ context.Context, _ session.ID, folder, name string) (string, error) {
	return f.note("createFolder", folder+"/"+name)
}

func (f *FakeFileBrowser) Rename(_ context.Context, _ session.ID, target, name string) (string, error) {
	return f.note("rename", target, name)
}

func (f *FakeFileBrowser) Delete(_ context.Context, _ session.ID, target string, _ bool) error {
	_, err := f.note("delete", target)
	return err
}

func (f *FakeFileBrowser) Taken(context.Context, session.ID, string, []string) ([]string, error) {
	return f.Names, f.Err
}

func (f *FakeFileBrowser) Close() { f.Calls = append(f.Calls, "close") }

// FakeFileCopies keeps what it was told to copy.
type FakeFileCopies struct {
	Picks     []files.Pick
	Downloads []string
	Cancelled []files.CopyID
	IsClosed  bool
}

func (f *FakeFileCopies) Download(_ session.ID, remotePath, localPath string) (files.CopyID, error) {
	f.Downloads = append(f.Downloads, remotePath, localPath)
	return "c", nil
}

func (f *FakeFileCopies) Upload(_ session.ID, _ string, picks []files.Pick) (files.CopyID, error) {
	f.Picks = append(f.Picks, picks...)
	return "c", nil
}

func (f *FakeFileCopies) Cancel(id files.CopyID) { f.Cancelled = append(f.Cancelled, id) }
func (f *FakeFileCopies) Close()                 { f.IsClosed = true }

// FakeFileDialogs answers as a user who chose Target or Files.
type FakeFileDialogs struct {
	Target   string
	Files    []string
	Err      error
	Proposed string
}

func (f *FakeFileDialogs) chooseTarget(name string) (string, error) {
	f.Proposed = name
	return f.Target, f.Err
}

func (f *FakeFileDialogs) chooseFiles() ([]string, error) { return f.Files, f.Err }

// FakePromptTyper keeps the lines, or fails with Err.
type FakePromptTyper struct {
	Err   error
	Lines []string
}

func (f *FakePromptTyper) EnterAtPrompt(_ session.ID, line string) error {
	f.Lines = append(f.Lines, line)
	return f.Err
}

type filesParts struct {
	browser FakeFileBrowser
	copies  FakeFileCopies
	dialogs FakeFileDialogs
	prompt  FakePromptTyper
}

func (p *filesParts) service() *FilesService {
	return NewFilesService(&p.browser, &p.copies, &p.dialogs, &p.prompt)
}

func expectFilesCode(t *testing.T, err error, code ErrorCode) map[string]string {
	t.Helper()
	coded, isCoded := errors.AsType[*CodedError](err)
	if !isCoded || coded.Code != code {
		t.Fatalf("error = %v, want the code %s", err, code)
	}
	return coded.Params
}

func TestTheCallsAboutFilesReachTheServer(t *testing.T) {
	parts := &filesParts{}
	service, ctx := parts.service(), t.Context()
	listing, listErr := service.ListFolder(ctx, "s", "/a")
	opened, openErr := service.OpenFile(ctx, "s", "/a/b")
	version, saveErr := service.SaveFile(ctx, "s", "/a/b", "text", "v")
	_, newErr := service.SaveNewFile(ctx, "s", "/a/c", "text")
	created, createErr := service.CreateFile(ctx, "s", "/a", "d")
	_, folderErr := service.CreateFolder(ctx, "s", "/a", "e")
	renamed, renameErr := service.RenameEntry(ctx, "s", "/a/d", "f")
	err := errors.Join(listErr, openErr, saveErr, newErr, createErr, folderErr, renameErr,
		service.DeleteEntry(ctx, "s", "/a/f", true), service.ServiceShutdown())
	if err != nil {
		t.Fatal(err)
	}
	if listing.Path != "/a" || opened.Path != "/a/b" || version != "v+" || created != "/a/d" || renamed != "f" {
		t.Errorf("answers = %v %v %v %v %v", listing, opened, version, created, renamed)
	}
	want := []string{
		"list", "/a", "open", "/a/b", "save", "/a/b", "saveNew", "/a/c", "createFile", "/a/d",
		"createFolder", "/a/e", "rename", "/a/d", "f", "delete", "/a/f", "close",
	}
	if !slices.Equal(parts.browser.Calls, want) || !parts.copies.IsClosed {
		t.Errorf("calls = %q, want %q", parts.browser.Calls, want)
	}
}

func TestAFailureAboutFilesHasACode(t *testing.T) {
	parts := &filesParts{browser: FakeFileBrowser{Err: errors.New("boom")}}
	version, err := parts.service().SaveFile(t.Context(), "s", "/a", "text", "v")
	expectFilesCode(t, err, codeFilesUnknown)
	if version != "" {
		t.Errorf("SaveFile() = %q, want no version with an error", version)
	}
	changed := copyChangeOf(files.CopyStatus{ID: "c", State: files.CopyFailed, Failure: errors.New("boom")})
	if changed.Copy.ID != "c" || changed.Failure == nil || changed.Failure.Code != codeFilesUnknown {
		t.Errorf("copyChangeOf() = %+v, want the code", changed)
	}
	if copyChangeOf(files.CopyStatus{}).Failure != nil {
		t.Error("copyChangeOf() has a failure, want none")
	}
}

func TestAnUploadTakesOnlyWhatTheDialogGaveAndTheUserAgreedTo(t *testing.T) {
	for name, tc := range map[string]struct {
		replaces bool
		want     []files.Pick
	}{
		"replace": {true, []files.Pick{{Path: "/h/a"}, {Path: "/h/b", Replaces: true}}},
		"skip":    {false, []files.Pick{{Path: "/h/a"}}},
	} {
		parts := &filesParts{
			browser: FakeFileBrowser{Names: []string{"b"}}, dialogs: FakeFileDialogs{Files: []string{"/h/b", "/h/a"}},
		}
		service := parts.service()
		offer, err := service.ChooseUploads(t.Context(), "s", "/srv")
		if err != nil || !slices.Equal(offer.Names, []string{"a", "b"}) || !slices.Equal(offer.Taken, []string{"b"}) {
			t.Fatalf("%s: ChooseUploads() = %+v, %v", name, offer, err)
		}
		if err := service.StartUpload(offer.ID, tc.replaces); err != nil || !slices.Equal(parts.copies.Picks, tc.want) {
			t.Errorf("%s: uploaded %+v, %v; want %+v", name, parts.copies.Picks, err, tc.want)
		}
		expectFilesCode(t, service.StartUpload(offer.ID, true), codeFilesNoOffer)
	}
}

func TestAnUploadThatWasTurnedDownIsForgotten(t *testing.T) {
	parts := &filesParts{dialogs: FakeFileDialogs{Files: []string{"/h/a"}}}
	service := parts.service()
	first, _ := service.ChooseUploads(t.Context(), "s", "/srv")
	service.DropUpload(first.ID)
	expectFilesCode(t, service.StartUpload(first.ID, true), codeFilesNoOffer)

	oldest, _ := service.ChooseUploads(t.Context(), "s", "/srv")
	for range maxUploadOffers {
		_, _ = service.ChooseUploads(t.Context(), "s", "/srv")
	}
	expectFilesCode(t, service.StartUpload(oldest.ID, true), codeFilesNoOffer)

	parts.dialogs.Files = nil
	if offer, err := service.ChooseUploads(t.Context(), "s", "/srv"); err != nil || len(offer.Names) != 0 {
		t.Errorf("ChooseUploads() without a choice = %+v, %v; want no names", offer, err)
	}
	parts.dialogs.Err = errors.New("no portal")
	_, err := service.ChooseUploads(t.Context(), "s", "/srv")
	expectFilesCode(t, err, codeFilesDialog)
}

func TestADownloadGoesWhereTheUserSaid(t *testing.T) {
	parts := &filesParts{dialogs: FakeFileDialogs{Target: "/h/log"}}
	service := parts.service()
	if err := service.DownloadFile("s", "/var/a\u202eb\n"); err != nil {
		t.Fatal(err)
	}
	if want := []string{"/var/a\u202eb\n", "/h/log"}; !slices.Equal(parts.copies.Downloads, want) || parts.dialogs.Proposed != "a_b_" {
		t.Errorf("downloads = %q as %q, want %q", parts.copies.Downloads, parts.dialogs.Proposed, want)
	}
	parts.dialogs.Target = ""
	if err := service.DownloadFile("s", "/var/log"); err != nil || len(parts.copies.Downloads) != 2 {
		t.Errorf("DownloadFile() without a choice = %v, downloads %q", err, parts.copies.Downloads)
	}
	parts.dialogs.Err = errors.New("no portal")
	expectFilesCode(t, service.DownloadFile("s", "/var/log"), codeFilesDialog)
	if service.CancelCopy("c"); !slices.Equal(parts.copies.Cancelled, []files.CopyID{"c"}) {
		t.Errorf("cancelled = %q", parts.copies.Cancelled)
	}
}

func TestGoingToAFolderTypesItQuoted(t *testing.T) {
	parts := &filesParts{}
	service := parts.service()
	if err := service.GoToFolder("s", `/it's $(rm) !x`); err != nil {
		t.Fatal(err)
	}
	const command = `cd '/it'\''s $(rm) !x'`
	if !slices.Equal(parts.prompt.Lines, []string{command}) {
		t.Errorf("typed %q, want %q", parts.prompt.Lines, command)
	}
	for _, path := range []string{"/a\nrm", "/a\x1b[A", "/a\u202eb", "-", ""} {
		expectFilesCode(t, service.GoToFolder("s", path), codeFilesNoCommand)
	}
	if len(parts.prompt.Lines) != 1 {
		t.Errorf("typed %q, want nothing for those paths", parts.prompt.Lines)
	}
	parts.prompt.Err = session.ErrNotAtPrompt
	if params := expectFilesCode(t, service.GoToFolder("s", "/a"), codeFilesNotAtPrompt); params["command"] != "cd '/a'" {
		t.Errorf("params = %v, want the command to copy", params)
	}
	parts.prompt.Err = errors.New("gone")
	expectFilesCode(t, service.GoToFolder("s", "/a"), codeFilesUnknown)
}
