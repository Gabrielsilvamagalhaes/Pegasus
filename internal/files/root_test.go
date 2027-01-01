package files_test

import (
	"context"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeRootChannels takes one password, and is root of the files of this computer that the
// test may write.
type FakeRootChannels struct {
	FakeChannels
	Password vault.Secret
	Answer   sftpchannel.RootAnswer
	// Checked are the inputs of RunAsRoot.
	Checked []string
}

func (f *FakeRootChannels) OpenAsRoot(ctx context.Context, id session.ID, password vault.Secret) (*sftpchannel.Client, error) {
	switch password {
	case f.Password:
		return f.Open(ctx, id)
	case "":
		return nil, sftpchannel.ErrSudoPasswordNeeded
	default:
		return nil, sftpchannel.ErrSudoRefused
	}
}

func (f *FakeRootChannels) RunAsRoot(
	_ context.Context, _ session.ID, _ vault.Secret, _ string, input []byte,
) (sftpchannel.RootAnswer, error) {
	f.Checked = append(f.Checked, string(input))
	return f.Answer, nil
}

func inodeOf(t *testing.T, path string) uint64 {
	t.Helper()
	info, err := os.Stat(path)
	must(t, err)
	return info.Sys().(*syscall.Stat_t).Ino
}

func TestRootOpensAFileAndWritesInsideIt(t *testing.T) {
	folder := t.TempDir()
	path := write(t, filepath.Join(folder, "nginx.conf"), "a longer old text")
	channels := &FakeRootChannels{FakeChannels: FakeChannels{test: t}, Password: "pw"}
	root, inode := files.NewRoot(channels), inodeOf(t, path)
	opened, err := root.Open(t.Context(), sessionID, "pw", path)
	must(t, err)
	me, err := user.Current()
	must(t, err)
	if opened.Text != "a longer old text" || opened.LockedBy != me.Username {
		t.Errorf("Open() = %+v, want the text and the owner %q", opened, me.Username)
	}
	version, err := root.Save(t.Context(), sessionID, "pw", path, "new", opened.Version)
	must(t, err)
	expectContent(t, path, "new")
	expectNames(t, folder, "nginx.conf")
	if inodeOf(t, path) != inode {
		t.Error("the file was replaced by another one, want it written")
	}
	_, err = root.Save(t.Context(), sessionID, "pw", path, "mine", opened.Version)
	if params := expectCode(t, err, "changed"); params["version"] != string(version) {
		t.Errorf("params = %v, want the version that is there", params)
	}
	for index, client := range channels.opened {
		if !client.IsOver() {
			t.Errorf("channel %d of root is still open after its call", index)
		}
	}
}

func TestANewFileOfRootGetsTheFoldersItNeeds(t *testing.T) {
	folder := t.TempDir()
	root := files.NewRoot(&FakeRootChannels{FakeChannels: FakeChannels{test: t}})
	path := filepath.Join(folder, "conf.d", "gzip.conf")
	_, err := root.SaveNew(t.Context(), sessionID, "", path, "gzip on;")
	must(t, err)
	expectContent(t, path, "gzip on;")
	_, err = root.SaveNew(t.Context(), sessionID, "", path, "again")
	expectCode(t, err, "exists")
	expectContent(t, path, "gzip on;")
	listing, err := root.List(t.Context(), sessionID, "", folder)
	must(t, err)
	if want := []files.Entry{{Name: "conf.d", Kind: files.KindFolder, IsClosed: true}}; len(listing.Entries) != 1 ||
		listing.Entries[0].Name != want[0].Name || !listing.Entries[0].IsClosed {
		t.Errorf("List() = %+v, want %+v", listing.Entries, want)
	}
}

func TestSudoThatSaysNoHasItsCode(t *testing.T) {
	path := write(t, filepath.Join(t.TempDir(), "a"), "old")
	root := files.NewRoot(&FakeRootChannels{FakeChannels: FakeChannels{test: t}, Password: "pw"})
	_, err := root.Open(t.Context(), sessionID, "", path)
	expectCode(t, err, "sudo_password_needed")
	_, err = root.Save(t.Context(), sessionID, "nope", path, "new", files.VersionOf([]byte("old")))
	expectCode(t, err, "sudo_refused")
	for code, failure := range map[string]error{
		"sudo_not_allowed": sftpchannel.ErrSudoNotAllowed,
		"sudo_unavailable": &sftpchannel.SudoFailure{Reason: "sh: sudo: not found"},
	} {
		root := files.NewRoot(&FakeRootChannels{FakeChannels: FakeChannels{test: t, err: failure}})
		_, err := root.Open(t.Context(), sessionID, "", path)
		if params := expectCode(t, err, code); code == "sudo_unavailable" && params["reason"] != "sh: sudo: not found" {
			t.Errorf("params = %v, want the words of the server", params)
		}
	}
	expectContent(t, path, "old")
}

func TestASudoersFileIsCheckedAndThenReplaced(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "etc", "sudoers.d")
	must(t, os.MkdirAll(folder, 0o755))
	path := write(t, filepath.Join(folder, "deploy"), "old")
	link := filepath.Join(filepath.Dir(folder), "link")
	must(t, os.Symlink(path, link))
	channels := &FakeRootChannels{FakeChannels: FakeChannels{test: t}}
	root, inode := files.NewRoot(channels), inodeOf(t, path)

	channels.Answer = sftpchannel.RootAnswer{Status: 1, Output: "/dev/stdin:9:5: syntax error\nfoo\n"}
	_, err := root.Save(t.Context(), sessionID, "", link, "bad", files.VersionOf([]byte("old")))
	params := expectCode(t, err, "sudoers_mistake")
	if params["line"] != "9" || params["output"] != link+":9:5: syntax error\nfoo" {
		t.Errorf("params = %v, want the line and the words of visudo", params)
	}
	expectContent(t, path, "old")

	channels.Answer = sftpchannel.RootAnswer{Status: 127, Output: "sh: visudo: not found"}
	_, err = root.Save(t.Context(), sessionID, "", path, "unchecked", files.VersionOf([]byte("old")))
	expectCode(t, err, "sudo_unavailable")
	expectContent(t, path, "old")

	channels.Answer = sftpchannel.RootAnswer{}
	_, err = root.Save(t.Context(), sessionID, "", path, "good", files.VersionOf([]byte("old")))
	must(t, err)
	expectContent(t, path, "good")
	expectNames(t, folder, "deploy")
	if inodeOf(t, path) == inode {
		t.Error("the file was written inside, want it replaced in one step")
	}
	if want := []string{"bad", "unchecked", "good"}; !slices.Equal(channels.Checked, want) {
		t.Errorf("visudo read %q, want %q", channels.Checked, want)
	}
}

func TestTheLineOfAMistakeIsFoundInBothWordingsOfVisudo(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "etc")
	must(t, os.MkdirAll(folder, 0o755))
	for output, want := range map[string]string{
		">>> /dev/stdin: syntax error near line 12 <<<":                     "12",
		"/etc/sudoers.d/other:3:1: syntax error\n/dev/stdin: parsed OK":     "",
		"/etc/sudoers.d/other:3:1: syntax error\n/dev/stdin:7:1: bad value": "7",
	} {
		sudoers := write(t, filepath.Join(folder, "sudoers"), "old")
		channels := &FakeRootChannels{FakeChannels: FakeChannels{test: t}, Answer: sftpchannel.RootAnswer{Status: 1, Output: output}}
		_, err := files.NewRoot(channels).Save(t.Context(), sessionID, "", sudoers, "x", files.VersionOf([]byte("old")))
		if params := expectCode(t, err, "sudoers_mistake"); params["line"] != want {
			t.Errorf("the line of %q = %q, want %q", output, params["line"], want)
		}
	}
}

// An immutable file or a disk that is read-only closes a file to root too.
func TestAFileThatNotEvenRootMayWriteHasNoOfferOfSudo(t *testing.T) {
	path := write(t, filepath.Join(t.TempDir(), "a"), "old")
	opens := 0
	channels := &FakeRootChannels{FakeChannels: FakeChannels{test: t}}
	channels.onRequest = func(kind sftpchanneltest.Request, asked string) error {
		if kind != sftpchanneltest.Open || asked != path {
			return nil
		}
		if opens++; opens > 1 { // the first one reads the version
			return fs.ErrPermission
		}
		return nil
	}
	_, err := files.NewRoot(channels).Save(t.Context(), sessionID, "", path, "x", files.VersionOf([]byte("old")))
	expectCode(t, err, "no_permission")
}
