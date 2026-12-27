package transfer_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// visibleAndHidden returns two real directories with a file "config" in each.
func visibleAndHidden(t *testing.T) (visible, hidden string) {
	t.Helper()
	root := temporary(t)
	visible, hidden = filepath.Join(root, "x"), filepath.Join(root, ".ssh")
	must(t, os.Mkdir(visible, 0o700))
	must(t, os.Mkdir(hidden, 0o700))
	write(t, filepath.Join(visible, "config"), "harmless")
	write(t, filepath.Join(hidden, "config"), "secret")
	return visible, hidden
}

func TestNoPartOfALocalPathMayBeALink(t *testing.T) {
	visible, hidden := visibleAndHidden(t)
	link := filepath.Join(filepath.Dir(visible), "link")
	for _, target := range []string{visible, hidden} {
		must(t, os.Symlink(target, link))
		if _, err := localDisk().Source(t.Context(), filepath.Join(link, "config")); !errors.Is(err, transfer.ErrSymlink) {
			t.Errorf("Source() through a link to %q error = %v, want ErrSymlink", target, err)
		}
		if _, err := localDisk().Destination(t.Context(), filepath.Join(link, "new")); !errors.Is(err, transfer.ErrSymlink) {
			t.Errorf("Destination() through a link to %q error = %v, want ErrSymlink", target, err)
		}
		must(t, os.Remove(link))
	}
}

// The link takes the place of the directory right after the file was opened.
func TestASourceIsWhatWasOpenedAndNotWhatThePathBecame(t *testing.T) {
	visible, hidden := visibleAndHidden(t)
	link := filepath.Join(filepath.Dir(visible), "link")
	must(t, os.Symlink(hidden, link))
	disk := localDisk().AfterOpening(func() { must(t, exchange(visible, link)) })
	source, err := disk.Source(t.Context(), filepath.Join(visible, "config"))
	must(t, err)
	defer func() { _ = source.Close() }()
	read, err := io.ReadAll(source)
	must(t, err)
	if want := filepath.Join(link, "config"); string(read) != "harmless" || source.Path() != want {
		t.Errorf("Source() = %q holding %q, want %q holding what was opened", source.Path(), read, want)
	}
}

func TestADestinationIsInTheDirectoryThatWasOpened(t *testing.T) {
	visible, hidden := visibleAndHidden(t)
	link := filepath.Join(filepath.Dir(visible), "link")
	must(t, os.Symlink(hidden, link))
	disk := localDisk().AfterOpening(func() { must(t, exchange(visible, link)) })
	destination, err := disk.Destination(t.Context(), filepath.Join(visible, "new"))
	must(t, err)
	defer func() { _ = destination.Close() }()
	fill(t, destination, "downloaded")
	must(t, destination.Commit())
	if want := filepath.Join(link, "new"); destination.Path() != want || content(t, want) != "downloaded" {
		t.Errorf("Path() = %q, want %q and the file there", destination.Path(), want)
	}
	if found := names(t, hidden); len(found) != 1 {
		t.Errorf("files in the hidden directory = %q, want its own alone", found)
	}
}

// A hidden directory that goes by another name for the moment of the opening.
func TestTheRulesApplyToWhereTheOpenFileIs(t *testing.T) {
	visible, hidden := visibleAndHidden(t)
	swap := func() { must(t, exchange(visible, hidden)) }
	disk := localDisk().AfterOpening(swap)
	swap()
	if _, err := disk.Source(t.Context(), filepath.Join(visible, "config")); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Source() error = %v, want ErrUnusable", err)
	}
	swap()
	if _, err := disk.Destination(t.Context(), filepath.Join(visible, "new")); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Destination() error = %v, want ErrUnusable", err)
	}
}

func TestASourceThatMovedSinceTheQuestionGivesNothingAway(t *testing.T) {
	visible, _ := visibleAndHidden(t)
	source, err := localDisk().Source(t.Context(), filepath.Join(visible, "config"))
	must(t, err)
	defer func() { _ = source.Close() }()
	must(t, os.Rename(visible, visible+"-moved"))
	if read, err := io.ReadAll(source); !errors.Is(err, transfer.ErrChanged) || len(read) != 0 {
		t.Errorf("ReadAll() = %q, %v; want nothing and ErrChanged", read, err)
	}
}

func TestADirectoryThatMovedTakesNoFile(t *testing.T) {
	cases := map[string]func(transfer.Destination) error{
		"before writing":    func(d transfer.Destination) error { return d.Prepare(0o600) },
		"before committing": func(d transfer.Destination) error { return d.Commit() },
	}
	for name, step := range cases {
		visible, _ := visibleAndHidden(t)
		destination := destinationFor(t, filepath.Join(visible, "new"))
		if name == "before committing" {
			fill(t, destination, "downloaded")
		}
		moved := visible + "-moved"
		must(t, os.Rename(visible, moved))
		if err := step(destination); !errors.Is(err, transfer.ErrChanged) {
			t.Errorf("%s: error = %v, want ErrChanged", name, err)
		}
		must(t, destination.Close())
		if left := names(t, moved); len(left) != 1 {
			t.Errorf("%s: files = %q, want no new one", name, left)
		}
	}
}

func TestANewFileIsLinkedInPlaceWithoutReplacingOne(t *testing.T) {
	path := filepath.Join(temporary(t), "out")
	destination := destinationFor(t, path)
	fill(t, destination, "mine")
	write(t, path, "theirs")
	if err := transfer.LinkNew(destination); !errors.Is(err, fs.ErrExist) || content(t, path) != "theirs" {
		t.Errorf("LinkNew() = %v, content %q; want it refused", err, content(t, path))
	}
	must(t, os.Remove(path))
	must(t, transfer.LinkNew(destination))
	if left := names(t, filepath.Dir(path)); len(left) != 1 || content(t, path) != "mine" {
		t.Errorf("files = %q, content %q; want the new file alone", left, content(t, path))
	}
}
