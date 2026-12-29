package files_test

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
)

func TestAListingHasFoldersFirstAndSaysWhatLinksLeadTo(t *testing.T) {
	folder := t.TempDir()
	write(t, filepath.Join(folder, "b.txt"), "abc")
	write(t, filepath.Join(folder, "A.txt"), "")
	write(t, filepath.Join(folder, "line\nend\u202e"), "x")
	write(t, filepath.Join(folder, "not-utf8-\xff"), "x")
	must(t, os.Mkdir(filepath.Join(folder, "z"), 0o755))
	must(t, os.Symlink("z", filepath.Join(folder, "to-folder")))
	must(t, os.Symlink("b.txt", filepath.Join(folder, "to-file")))
	must(t, os.Symlink("none", filepath.Join(folder, "to-nothing")))
	listing, err := browse(t, nil).List(t.Context(), sessionID, folder)
	must(t, err)
	for index, entry := range listing.Entries {
		if entry.Kind != files.KindFile {
			listing.Entries[index].Size = 0 // whatever the disk says
		}
	}
	want := []files.Entry{
		{Name: "to-folder", Kind: files.KindFolder, IsLink: true},
		{Name: "z", Kind: files.KindFolder},
		{Name: "A.txt", Kind: files.KindFile},
		{Name: "b.txt", Kind: files.KindFile, Size: 3},
		{Name: "line\nend\u202e", Kind: files.KindFile, Size: 1},
		{Name: "to-file", Kind: files.KindFile, IsLink: true, Size: 3},
		{Name: "to-nothing", Kind: files.KindOther, IsLink: true},
	}
	if !reflect.DeepEqual(listing.Entries, want) {
		t.Errorf("List() = %+v, want %+v", listing.Entries, want)
	}
	if listing.Path != folder || listing.IsCut || listing.Unlisted != 1 {
		t.Errorf("List() = %q cut %t unlisted %d, want one unlisted name", listing.Path, listing.IsCut, listing.Unlisted)
	}
}

func TestTheHomeFolderHasNoPath(t *testing.T) {
	folder, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err)
	t.Chdir(folder)
	listing, err := browse(t, nil).List(t.Context(), sessionID, "")
	if err != nil || listing.Path != folder {
		t.Errorf("List() = %q, %v; want %q", listing.Path, err, folder)
	}
}

func TestWhatIsNoFolderIsToldApart(t *testing.T) {
	folder := t.TempDir()
	browser := browse(t, nil)
	_, err := browser.List(t.Context(), sessionID, write(t, filepath.Join(folder, "a"), ""))
	expectCode(t, err, "not_a_folder")
	_, err = browser.List(t.Context(), sessionID, filepath.Join(folder, "none"))
	expectCode(t, err, "not_found")
	_, err = browser.List(t.Context(), sessionID, "../etc")
	expectCode(t, err, "invalid_name")
}

func TestAChannelThatDoesNotOpenSaysWhy(t *testing.T) {
	for code, cause := range map[string]error{
		"no_sftp":      sftpchannel.ErrNoSFTP,
		"session_over": session.ErrUnknownSession,
		"no_channel":   errors.New("administratively prohibited"),
	} {
		browser := files.NewBrowser(&FakeChannels{test: t, err: cause})
		_, err := browser.List(t.Context(), sessionID, "")
		expectCode(t, err, code)
	}
}

func TestASessionKeepsItsChannelUntilThatEnds(t *testing.T) {
	channels := &FakeChannels{test: t}
	browser := files.NewBrowser(channels)
	t.Cleanup(browser.Close)
	folder := t.TempDir()
	list := func(id session.ID) {
		t.Helper()
		_, err := browser.List(t.Context(), id, folder)
		must(t, err)
	}
	list(sessionID)
	list(sessionID)
	if len(channels.opened) != 1 {
		t.Fatalf("%d channels opened, want 1", len(channels.opened))
	}
	channels.opened[0].Cut()
	list(sessionID)
	list("s2")
	if len(channels.opened) != 3 {
		t.Errorf("%d channels opened, want one more after the end and one for the other session", len(channels.opened))
	}
}
