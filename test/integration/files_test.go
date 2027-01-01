//go:build integration

package integration

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

const siteFolder = "/tmp/site"

// filesDesk is a user with a session and a folder of files on a real OpenSSH server.
type filesDesk struct {
	server   *Server
	registry *session.Registry
	id       session.ID
	browser  *files.Browser
	copies   *files.Copies
	ended    chan files.CopyStatus
}

func openFilesDesk(t *testing.T) *filesDesk {
	t.Helper()
	return openFilesDeskAs(t, PasswordUser)
}

func openFilesDeskAs(t *testing.T, user string) *filesDesk {
	t.Helper()
	server := Start(t.Context(), t)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	registry := session.NewRegistry(dialer, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	id, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      server.Target(user),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	check(t, err)
	desk := &filesDesk{server: server, registry: registry, id: id, ended: make(chan files.CopyStatus, 4)}
	channels := sftpchannel.NewSessions(registry)
	desk.browser = files.NewBrowser(channels)
	t.Cleanup(desk.browser.Close)
	desk.copies = files.NewCopies(channels, func(status files.CopyStatus) {
		if status.State != files.CopyRunning {
			desk.ended <- status
		}
	})
	t.Cleanup(desk.copies.Close)
	desk.shell(t, "mkdir "+siteFolder+" && chown "+user+": "+siteFolder)
	return desk
}

// shell runs a script as root in the container.
func (d *filesDesk) shell(t *testing.T, script string) string {
	t.Helper()
	return strings.TrimSpace(d.server.Exec(t.Context(), t, "sh", "-c", script))
}

func (d *filesDesk) open(t *testing.T, path string) files.OpenedFile {
	t.Helper()
	opened, err := d.browser.Open(t.Context(), d.id, path)
	check(t, err)
	return opened
}

func (d *filesDesk) waitForCopy(t *testing.T) files.CopyStatus {
	t.Helper()
	select {
	case end := <-d.ended:
		return end
	case <-time.After(waitLimit):
		t.Fatal("the copy did not end")
		return files.CopyStatus{}
	}
}

func TestFilesAreListedAndOpened(t *testing.T) {
	desk := openFilesDesk(t)
	desk.shell(t, "cd "+siteFolder+" && mkdir conf .git && printf 'a\\r\\nb' > app.conf && ln -s conf current && ln -s /none gone")
	listing, err := desk.browser.List(t.Context(), desk.id, siteFolder)
	check(t, err)
	names := []string{}
	for _, entry := range listing.Entries {
		names = append(names, entry.Name+":"+string(entry.Kind))
	}
	if want := []string{".git:folder", "conf:folder", "current:folder", "app.conf:file", "gone:other"}; !slices.Equal(names, want) {
		t.Errorf("List() = %q, want %q", names, want)
	}
	if opened := desk.open(t, siteFolder+"/app.conf"); opened.Text != "a\r\nb" {
		t.Errorf("Open() = %q, want the text as it is", opened.Text)
	}
	home, err := desk.browser.List(t.Context(), desk.id, "")
	if err != nil || home.Path != "/home/pwuser" {
		t.Errorf("List() of the home folder = %q, %v", home.Path, err)
	}
}

func TestASaveKeepsModeAndLinkOnARealServer(t *testing.T) {
	desk := openFilesDesk(t)
	target, link := siteFolder+"/run.sh", siteFolder+"/link"
	desk.shell(t, "cd "+siteFolder+" && printf old > run.sh && chmod 750 run.sh && chown pwuser: run.sh && ln -s run.sh link")
	opened := desk.open(t, link)
	version, err := desk.browser.Save(t.Context(), desk.id, link, "new", opened.Version)
	check(t, err)
	if found := desk.shell(t, "stat -c '%a %U' "+target+"; cat "+target+"; readlink "+link+"; ls -A "+siteFolder); found != "750 pwuser\nnewrun.sh\nlink\nrun.sh" {
		t.Errorf("after the save: %q", found)
	}
	desk.shell(t, "printf theirs > "+target)
	if _, err := desk.browser.Save(t.Context(), desk.id, link, "mine", version); !errors.Is(err, files.ErrChanged) {
		t.Errorf("Save() over a change: error = %v, want ErrChanged", err)
	}
	if found := desk.shell(t, "cat "+target); found != "theirs" {
		t.Errorf("the file = %q, want the change of the server", found)
	}
}

func TestAFileOfRootIsOnlyWrittenWhereItAllowsThat(t *testing.T) {
	desk := openFilesDesk(t)
	desk.shell(t, "cd "+siteFolder+" && printf old > closed && printf 'old text' > shared && chmod 644 closed && chmod 666 shared")
	closed, shared := desk.open(t, siteFolder+"/closed"), desk.open(t, siteFolder+"/shared")
	_, err := desk.browser.Save(t.Context(), desk.id, closed.Path, "new", closed.Version)
	var failure *files.Failure
	if !errors.As(err, &failure) || !errors.Is(err, files.ErrNotWritable) || failure.FailureParams()["owner"] != "root" {
		t.Errorf("Save() error = %v, want ErrNotWritable and the owner", err)
	}
	// The owner cannot be given to a new file without root, so this one is written in place.
	_, err = desk.browser.Save(t.Context(), desk.id, shared.Path, "new", shared.Version)
	check(t, err)
	want := "root 644 old\nroot 666 new\nclosed\nshared"
	if found := desk.shell(t, "cd "+siteFolder+" && for f in closed shared; do stat -c '%U %a ' $f | tr -d '\\n'; cat $f; echo; done; ls -A"); found != want {
		t.Errorf("after the saves: %q, want %q", found, want)
	}
}

func TestEntriesAreCreatedRenamedAndDeletedOnARealServer(t *testing.T) {
	desk := openFilesDesk(t)
	ctx := t.Context()
	created, err := desk.browser.CreateFile(ctx, desk.id, siteFolder, "it's new")
	check(t, err)
	if mode := desk.shell(t, "stat -c %a \"$(find "+siteFolder+" -type f)\""); !strings.HasSuffix(mode, "4") {
		t.Errorf("the mode = %q, want one that others can read with, as the server gives to new files", mode)
	}
	folder, err := desk.browser.CreateFolder(ctx, desk.id, siteFolder, "sub")
	check(t, err)
	_, err = desk.browser.CreateFile(ctx, desk.id, folder, "inner")
	check(t, err)
	var failure *files.Failure
	if _, err := desk.browser.Rename(ctx, desk.id, created, "sub"); !errors.As(err, &failure) || failure.FailureCode() != "files.exists" {
		t.Errorf("Rename() over a folder: error = %v, want files.exists", err)
	}
	if err := desk.browser.Delete(ctx, desk.id, folder, false); !errors.Is(err, files.ErrNotEmpty) {
		t.Errorf("Delete() error = %v, want ErrNotEmpty", err)
	}
	deep, err := desk.browser.CreateFile(ctx, desk.id, siteFolder, "sub/conf.d/gzip.conf")
	check(t, err)
	desk.shell(t, "test -f "+deep)
	check(t, desk.browser.Delete(ctx, desk.id, folder, true))
	check(t, desk.browser.Delete(ctx, desk.id, created, false))
	if left := desk.shell(t, "ls -A "+siteFolder); left != "" {
		t.Errorf("left %q, want nothing", left)
	}
}

func TestFilesAreCopiedBothWays(t *testing.T) {
	desk := openFilesDesk(t)
	local := t.TempDir()
	content := strings.Repeat("0123456789abcdef", 200_000)
	source, back := filepath.Join(local, "up.bin"), filepath.Join(local, "back.bin")
	check(t, os.WriteFile(source, []byte(content), 0o600))
	_, err := desk.copies.Upload(desk.id, siteFolder, []files.Pick{{Path: source}})
	check(t, err)
	if end := desk.waitForCopy(t); end.State != files.CopyDone {
		t.Fatalf("the upload = %+v, %v", end, end.Failure)
	}
	_, err = desk.copies.Download(desk.id, siteFolder+"/up.bin", back)
	check(t, err)
	if end := desk.waitForCopy(t); end.State != files.CopyDone || end.Bytes != int64(len(content)) {
		t.Fatalf("the download = %+v, %v", end, end.Failure)
	}
	if copied, err := os.ReadFile(back); err != nil || string(copied) != content {
		t.Errorf("the copy has %d bytes, %v; want the %d of the source", len(copied), err, len(content))
	}
	_, err = desk.copies.Upload(desk.id, siteFolder, []files.Pick{{Path: source}})
	check(t, err)
	if end := desk.waitForCopy(t); end.State != files.CopyFailed {
		t.Errorf("an upload over a file = %+v, want it refused", end)
	}
}

func codeOfList(t *testing.T, desk *filesDesk) string {
	t.Helper()
	_, err := desk.browser.List(t.Context(), desk.id, siteFolder)
	var failure *files.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("List() error = %v, want a failure with a code", err)
	}
	return failure.FailureCode()
}

func TestFilesEndWithTheirSession(t *testing.T) {
	desk := openFilesDesk(t)
	_, err := desk.browser.List(t.Context(), desk.id, siteFolder)
	check(t, err)
	check(t, desk.registry.Sessions().Close(desk.id))
	code := codeOfList(t, desk)
	// The end of the channel arrives on its own, so the first call may still use it.
	if code == "files.connection_lost" {
		code = codeOfList(t, desk)
	}
	if code != "files.session_over" {
		t.Errorf("List() failed with %q, want files.session_over", code)
	}
}
