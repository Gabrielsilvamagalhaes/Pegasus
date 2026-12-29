package transfer_test

import (
	"encoding/binary"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func TestARemoteSourceIsShownWhereItsLinkLeads(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	shadow, report := write(t, filepath.Join(directory, "shadow"), "hashes"), filepath.Join(directory, "report.txt")
	must(t, os.Symlink(shadow, report))
	source, err := remote.Source(t.Context(), report)
	must(t, err)
	defer func() { _ = source.Close() }()
	read, err := io.ReadAll(source)
	must(t, err)
	if source.Path() != shadow || string(read) != "hashes" {
		t.Errorf("Source() = %q holding %q, want %q", source.Path(), read, shadow)
	}
}

func TestARemoteDestinationIsShownWhereItsDirectoryLeads(t *testing.T) {
	remote, root := serveSFTP(t), temporary(t)
	hidden, notes := filepath.Join(root, ".ssh"), filepath.Join(root, "notes")
	must(t, os.Mkdir(hidden, 0o700))
	must(t, os.Symlink(hidden, notes))
	destination, err := remote.Destination(t.Context(), filepath.Join(notes, "config"))
	must(t, err)
	defer func() { _ = destination.Close() }()
	if want := filepath.Join(hidden, "config"); destination.Path() != want {
		t.Errorf("Path() = %q, want %q", destination.Path(), want)
	}
}

// Some servers answer RealPath without looking at the disk.
func TestALinkTheServerDoesNotResolveIsRefused(t *testing.T) {
	remote, visible := connect(t, &sftpchanneltest.FakeSFTPServer{FollowsNoLink: true}), temporary(t)
	link := filepath.Join(temporary(t), "notes")
	must(t, os.Symlink(visible, link))
	write(t, filepath.Join(visible, "config"), "x")
	path := filepath.Join(link, "config")
	if _, err := remote.Source(t.Context(), path); !errors.Is(err, transfer.ErrSymlink) {
		t.Errorf("Source() error = %v, want ErrSymlink", err)
	}
	if _, err := remote.Destination(t.Context(), path); !errors.Is(err, transfer.ErrSymlink) {
		t.Errorf("Destination() error = %v, want ErrSymlink", err)
	}
}

func TestARemoteLinkToADeviceOrAProcessIsRefused(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	link := filepath.Join(directory, "link")
	must(t, os.Symlink("/proc", link))
	if _, err := remote.Source(t.Context(), filepath.Join(link, "version")); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Source() error = %v, want ErrUnusable", err)
	}
	if _, err := remote.Destination(t.Context(), filepath.Join(link, "new")); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Destination() error = %v, want ErrUnusable", err)
	}
}

// OpenSSH says of a path below a file that nothing is there, as of a new file.
func TestARemoteDestinationBelowAFileIsRefused(t *testing.T) {
	path := filepath.Join(write(t, filepath.Join(temporary(t), "file"), "x"), "new")
	remote := connect(t, &sftpchanneltest.FakeSFTPServer{OnRequest: func(kind sftpchanneltest.Request, asked string) error {
		if kind == sftpchanneltest.Lstat && asked == path {
			return fs.ErrNotExist
		}
		return nil
	}})
	if _, err := remote.Destination(t.Context(), path); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Destination() error = %v, want ErrUnusable", err)
	}
}

// uploading opens an upload to notes/config and returns what replaces notes by a
// link to another directory.
func uploading(t *testing.T, remote *transfer.SFTP) (destination transfer.Destination, elsewhere string, divert func()) {
	t.Helper()
	root := temporary(t)
	notes, elsewhere := filepath.Join(root, "notes"), filepath.Join(root, ".ssh")
	must(t, os.Mkdir(notes, 0o700))
	must(t, os.Mkdir(elsewhere, 0o700))
	destination, err := remote.Destination(t.Context(), filepath.Join(notes, "config"))
	must(t, err)
	t.Cleanup(func() { _ = destination.Close() })
	return destination, elsewhere, func() {
		must(t, os.Rename(notes, notes+"-moved"))
		must(t, os.Symlink(elsewhere, notes))
	}
}

func TestAnUploadIsNotDivertedAfterTheQuestion(t *testing.T) {
	destination, elsewhere, divert := uploading(t, serveSFTP(t))
	divert()
	if err := destination.Prepare(0o644); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Prepare() = %v, want ErrChanged", err)
	}
	if written := names(t, elsewhere); len(written) != 0 {
		t.Errorf("files elsewhere = %q, want none", written)
	}
}

func TestAnUploadIsNotDivertedWhileItIsWritten(t *testing.T) {
	destination, elsewhere, divert := uploading(t, serveSFTP(t))
	fill(t, destination, "mine")
	divert()
	if err := destination.Commit(); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Commit() = %v, want ErrChanged", err)
	}
	if written := names(t, elsewhere); len(written) != 0 {
		t.Errorf("files elsewhere = %q, want none", written)
	}
	// Its path leads elsewhere now, so nothing can remove the partial file.
	if err := destination.Close(); err == nil {
		t.Error("Close() = nil, want it to say that the partial file is left")
	}
}

func TestAFileToReplaceThatIsGoneIsNotReplaced(t *testing.T) {
	remote := serveSFTP(t)
	for name, putInstead := range map[string]func(path string){
		"nothing":     func(string) {},
		"a directory": func(path string) { must(t, os.Mkdir(path, 0o700)) },
	} {
		path := write(t, filepath.Join(temporary(t), "to"), "theirs")
		destination, err := remote.Destination(t.Context(), path)
		must(t, err)
		fill(t, destination, "mine")
		must(t, os.Remove(path))
		putInstead(path)
		if err := destination.Commit(); !errors.Is(err, transfer.ErrChanged) {
			t.Errorf("%s: Commit() = %v, want ErrChanged", name, err)
		}
		must(t, destination.Close())
	}
}

// swappingServer runs swap right before the first request of a kind.
func swappingServer(kind sftpchanneltest.Request, swap func()) *sftpchanneltest.FakeSFTPServer {
	var swapped atomic.Bool
	return &sftpchanneltest.FakeSFTPServer{OnRequest: func(seen sftpchanneltest.Request, _ string) error {
		if seen == kind && !swapped.Swap(true) {
			swap()
		}
		return nil
	}}
}

func TestARemoteSourceIsLookedAtAgainOnceOpen(t *testing.T) {
	path := write(t, filepath.Join(temporary(t), "a"), "abc")
	remote := connect(t, swappingServer(sftpchanneltest.Open, func() {
		must(t, os.Remove(path))
		must(t, os.Mkdir(path, 0o700))
	}))
	if _, err := remote.Source(t.Context(), path); !errors.Is(err, transfer.ErrDirectory) {
		t.Errorf("Source() error = %v, want ErrDirectory", err)
	}
}

func TestARemoteSourceDivertedWhileOpenedIsRefused(t *testing.T) {
	directory := temporary(t)
	path, shadow := write(t, filepath.Join(directory, "a"), "abc"), write(t, filepath.Join(directory, "shadow"), "x")
	remote := connect(t, swappingServer(sftpchanneltest.Open, func() {
		must(t, os.Remove(path))
		must(t, os.Symlink(shadow, path))
	}))
	if _, err := remote.Source(t.Context(), path); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Source() error = %v, want ErrChanged", err)
	}
}

func TestARemoteSizeBelowZeroIsRefused(t *testing.T) {
	const hasSizeAndMode = 0x01 | 0x04
	belowZero := int64(-5)
	attributes := binary.BigEndian.AppendUint32(nil, hasSizeAndMode)
	attributes = binary.BigEndian.AppendUint64(attributes, uint64(belowZero))
	attributes = binary.BigEndian.AppendUint32(attributes, syscall.S_IFREG|0o644)
	remote := connect(t, &sftpchanneltest.FakeSFTPServer{Attributes: attributes})
	path := write(t, filepath.Join(temporary(t), "a"), "abc")
	if _, err := remote.Source(t.Context(), path); !errors.Is(err, transfer.ErrUnusable) {
		t.Errorf("Source() error = %v, want ErrUnusable", err)
	}
}

func TestASourceOfTheSameSizeModifiedMeanwhileIsNoticed(t *testing.T) {
	remote, path := serveSFTP(t), write(t, filepath.Join(temporary(t), "a"), "abc")
	source, err := remote.Source(t.Context(), path)
	must(t, err)
	defer func() { _ = source.Close() }()
	must(t, source.Verify())
	later := time.Now().Add(time.Hour)
	must(t, os.Chtimes(path, later, later))
	if err := source.Verify(); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("Verify() = %v, want ErrChanged", err)
	}
}

// Another user of the server could open the partial file in the instant between
// its creation and a change of its mode.
func TestThePartialFileIsBornPrivate(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	destination, err := remote.Destination(t.Context(), filepath.Join(directory, "to"))
	must(t, err)
	fill(t, destination, "mine")
	expectMode(t, filepath.Join(directory, names(t, directory)[0]), 0o600)
	must(t, destination.Commit())
	expectMode(t, filepath.Join(directory, "to"), 0o755)
}

func TestTheModeOfAnUpload(t *testing.T) {
	remote, directory := serveSFTP(t), temporary(t)
	fresh, replaced := filepath.Join(directory, "new"), write(t, filepath.Join(directory, "old"), "old")
	must(t, os.Chmod(replaced, 0o640))
	for path, mode := range map[string]fs.FileMode{fresh: 0o755, replaced: 0o640} {
		destination, err := remote.Destination(t.Context(), path)
		must(t, err)
		must(t, destination.Prepare(0o777))
		must(t, destination.Commit())
		expectMode(t, path, mode)
	}
}
