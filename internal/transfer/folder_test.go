package transfer_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer/transfertest"
)

// site fills a folder with files, given as path and content.
func site(t *testing.T, folder string, files map[string]string) string {
	t.Helper()
	must(t, os.MkdirAll(folder, 0o755))
	for name, text := range files {
		full := filepath.Join(folder, name)
		must(t, os.MkdirAll(filepath.Dir(full), 0o755))
		write(t, full, text)
	}
	return folder
}

func fileNames(files []transfer.FolderFile) []string {
	found := []string{}
	for _, file := range files {
		found = append(found, fmt.Sprintf("%s %t", file.Name, file.Exists))
	}
	return found
}

func copyAll(t *testing.T, plan *transfer.FolderPlan) {
	t.Helper()
	must(t, plan.CreateFolders(t.Context()))
	for _, file := range plan.Files {
		opened, err := plan.OpenFile(t.Context(), file)
		must(t, err)
		_, err = opened.Run(t.Context())
		must(t, errors.Join(err, opened.Close()))
	}
}

func uploadOf(from, to string) transfer.Request {
	return transfer.Request{Direction: transfer.Upload, LocalPath: from, RemotePath: to}
}

func TestAFolderIsMergedIntoTheOneOfTheServer(t *testing.T) {
	directory := temporary(t)
	from := site(t, filepath.Join(directory, "dist"), map[string]string{
		"index.html": "new", "assets/app.css": "css", "assets/fonts/a.woff": "font", ".env": "secret", "id_rsa": "key",
	})
	must(t, os.Symlink("index.html", filepath.Join(from, "latest")))
	must(t, os.Mkdir(filepath.Join(from, "empty"), 0o755))
	must(t, syscall.Mkfifo(filepath.Join(from, "pipe"), 0o600))
	must(t, os.Link(write(t, filepath.Join(from, "one"), "x"), filepath.Join(from, "two")))
	to := site(t, filepath.Join(directory, "public"), map[string]string{"index.html": "old", "theirs.txt": "stays"})

	plan, err := transfer.OpenFolder(t.Context(), uploadOf(from, to), localDisk(), serveSFTP(t))
	must(t, err)
	if got, want := fileNames(plan.Files), []string{
		"index.html true", "assets/app.css false", "assets/fonts/a.woff false",
	}; !slices.Equal(got, want) {
		t.Errorf("Files = %v, want %v", got, want)
	}
	if want := []transfer.LeftOut{
		{Name: ".env", Reason: transfer.OffLimits}, {Name: "id_rsa", Reason: transfer.OffLimits},
		{Name: "latest", Reason: transfer.IsLink}, {Name: "one", Reason: transfer.HasLinks},
		{Name: "pipe", Reason: transfer.IsSpecial}, {Name: "two", Reason: transfer.HasLinks},
	}; !slices.Equal(plan.LeftOut, want) {
		t.Errorf("LeftOut = %v, want %v", plan.LeftOut, want)
	}
	copyAll(t, plan)
	for name, want := range map[string]string{"index.html": "new", "assets/fonts/a.woff": "font", "theirs.txt": "stays"} {
		if got := content(t, filepath.Join(to, name)); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if left := names(t, to); !slices.Equal(left, []string{"assets", "empty", "index.html", "theirs.txt"}) {
		t.Errorf("the destination holds %v", left)
	}
}

func TestAFolderIsDownloadedForItsOwnerOnly(t *testing.T) {
	directory := temporary(t)
	from := site(t, filepath.Join(directory, "logs"), map[string]string{"a.log": "a", "old/b.log": "b", ".bashrc": "run me"})
	to := filepath.Join(directory, "copy")
	request := transfer.Request{Direction: transfer.Download, LocalPath: to, RemotePath: from}
	plan, err := transfer.OpenFolder(t.Context(), request, localDisk(), serveSFTP(t))
	must(t, err)
	if !plan.IsNew || len(plan.LeftOut) != 1 || plan.LeftOut[0].Reason != transfer.OffLimits {
		t.Errorf("IsNew = %t, LeftOut = %v, want a new folder without .bashrc", plan.IsNew, plan.LeftOut)
	}
	copyAll(t, plan)
	expectMode(t, filepath.Join(to, "old", "b.log"), 0o600)
	for _, folder := range []string{to, filepath.Join(to, "old")} {
		info, err := os.Stat(folder)
		must(t, err)
		if info.Mode().Perm() != 0o700 {
			t.Errorf("mode of %q = %v, want 0700", folder, info.Mode().Perm())
		}
	}
}

func TestAFolderOnAServerCanBeALink(t *testing.T) {
	directory := temporary(t)
	from := site(t, filepath.Join(directory, "dist"), map[string]string{"a": "a"})
	release := site(t, filepath.Join(directory, "release-7"), nil)
	current := filepath.Join(directory, "current")
	must(t, os.Symlink(release, current))
	remote := serveSFTP(t)
	plan, err := transfer.OpenFolder(t.Context(), uploadOf(from, current), localDisk(), remote)
	must(t, err)
	if plan.To != release || plan.IsNew {
		t.Errorf("To = %q, new = %t, want %q", plan.To, plan.IsNew, release)
	}
	must(t, errors.Join(os.Remove(current), os.Symlink(from, current)))
	if err := plan.CreateFolders(t.Context()); !errors.Is(err, transfer.ErrChanged) {
		t.Errorf("CreateFolders() error = %v, want ErrChanged for a link that leads elsewhere", err)
	}
}

func TestAFolderThatClashesIsRefusedWhole(t *testing.T) {
	cases := map[string]struct{ from, to map[string]string }{
		"a file for a folder": {map[string]string{"x/y": ""}, map[string]string{"x": ""}},
		"a folder for a file": {map[string]string{"x": ""}, map[string]string{"x/y": ""}},
	}
	for name, one := range cases {
		request := uploadOf(site(t, filepath.Join(temporary(t), "from"), one.from), site(t, filepath.Join(temporary(t), "to"), one.to))
		_, err := transfer.OpenFolder(t.Context(), request, localDisk(), serveSFTP(t))
		var clash *transfer.FolderClashError
		if !errors.As(err, &clash) || clash.Name != "x" {
			t.Errorf("%s: error = %v, want a clash of x", name, err)
		}
	}
}

func TestAFolderOverTheLimitsIsRefusedWithItsSize(t *testing.T) {
	many := map[string]string{}
	for number := range transfer.MaxFolderFiles + 1 {
		many[fmt.Sprintf("/from/%d", number)] = "x"
	}
	_, err := transfer.OpenFolder(t.Context(), uploadOf("/from", "/to"), transfertest.NewFakeFiles(many), transfertest.NewFakeFiles(nil))
	var refused *transfer.FolderTooLargeError
	if !errors.As(err, &refused) || refused.Size.Files != len(many) || !errors.Is(err, transfer.ErrTooLarge) {
		t.Errorf("error = %v, want one that counts %d files", err, len(many))
	}
	from := site(t, filepath.Join(temporary(t), "from"), nil)
	for number := range 6 {
		must(t, os.Truncate(write(t, filepath.Join(from, fmt.Sprint(number)), ""), 90<<20))
	}
	if _, err := transfer.OpenFolder(t.Context(), uploadOf(from, from+"-to"), localDisk(), serveSFTP(t)); !errors.As(err, &refused) ||
		refused.Size.Bytes != 540<<20 {
		t.Errorf("error = %v, want 540 MB refused", err)
	}
	must(t, os.Truncate(filepath.Join(from, "0"), transfer.MaxFileBytes+1))
	must(t, os.Remove(filepath.Join(from, "5")))
	if _, err := transfer.OpenFolder(t.Context(), uploadOf(from, from+"-to"), localDisk(), serveSFTP(t)); !errors.As(err, &refused) ||
		refused.Size.TooLarge != "0" {
		t.Errorf("error = %v, want the file over 100 MB named", err)
	}
}

func TestAFileOfAFolderThatChangedIsNotCopied(t *testing.T) {
	cases := map[string]func(from, to string){
		"another source":                 func(from, _ string) { write(t, filepath.Join(from, "a"), "sneaky") },
		"another file to replace":        func(_, to string) { write(t, filepath.Join(to, "a"), "somebody wrote this") },
		"a file to replace that is gone": func(_, to string) { must(t, os.Remove(filepath.Join(to, "a"))) },
		"a source that is a link by then": func(from, _ string) {
			must(t, errors.Join(os.Remove(filepath.Join(from, "a")), os.Symlink("/etc/passwd", filepath.Join(from, "a"))))
		},
	}
	for name, change := range cases {
		from := site(t, filepath.Join(temporary(t), "from"), map[string]string{"a": "secure"})
		to := site(t, filepath.Join(temporary(t), "to"), map[string]string{"a": "old"})
		plan, err := transfer.OpenFolder(t.Context(), uploadOf(from, to), localDisk(), serveSFTP(t))
		must(t, err)
		change(from, to)
		if _, err := plan.OpenFile(t.Context(), plan.Files[0]); err == nil {
			t.Errorf("%s: OpenFile() succeeded, want it refused", name)
		}
	}
}

func TestAServerCannotNameAFileOutsideOfTheFolder(t *testing.T) {
	remote := transfertest.NewFakeFiles(map[string]string{"/srv/a": "a"})
	remote.Names = []string{"..", ".", "", "../../home/u/.bashrc", "x\ny", "\xff"}
	request := transfer.Request{Direction: transfer.Download, LocalPath: "/home/u/copy", RemotePath: "/srv"}
	plan, err := transfer.OpenFolder(t.Context(), request, transfertest.NewFakeFiles(nil), remote)
	must(t, err)
	if len(plan.Files) != 1 || len(plan.LeftOut) != len(remote.Names) {
		t.Errorf("Files = %v, LeftOut = %v, want only /srv/a copied", plan.Files, plan.LeftOut)
	}
	for _, left := range plan.LeftOut {
		if left.Reason != transfer.OddName {
			t.Errorf("LeftOut %q = %s, want %s", left.Name, left.Reason, transfer.OddName)
		}
	}
}

func TestWhatTheLoginMayNotReadIsLeftOut(t *testing.T) {
	directory := temporary(t)
	from := site(t, filepath.Join(directory, "from"), map[string]string{"open": "", "closed": "", "private/x": ""})
	remote := connect(t, &sftpchanneltest.FakeSFTPServer{OnRequest: func(kind sftpchanneltest.Request, asked string) error {
		isClosed := kind == sftpchanneltest.Open && strings.HasSuffix(asked, "/closed")
		if isClosed || kind == sftpchanneltest.OpenDir && strings.HasSuffix(asked, "/private") {
			return fs.ErrPermission
		}
		return nil
	}})
	request := transfer.Request{Direction: transfer.Download, LocalPath: filepath.Join(directory, "to"), RemotePath: from}
	plan, err := transfer.OpenFolder(t.Context(), request, localDisk(), remote)
	must(t, err)
	want := []transfer.LeftOut{{Name: "closed", Reason: transfer.Unreadable}, {Name: "private", Reason: transfer.Unreadable}}
	if !slices.Equal(plan.LeftOut, want) || len(plan.Files) != 1 || len(plan.Folders) != 0 {
		t.Errorf("LeftOut = %v, Files = %v, Folders = %v", plan.LeftOut, plan.Files, plan.Folders)
	}
}

func TestAFolderNeedsAFolderToGoTo(t *testing.T) {
	directory := temporary(t)
	from := site(t, filepath.Join(directory, "from"), nil)
	file := write(t, filepath.Join(directory, "file"), "")
	for to, want := range map[string]error{
		file: transfer.ErrNotDirectory, filepath.Join(directory, "none", "deeper"): transfer.ErrUnusable, "relative": transfer.ErrInvalidPath,
	} {
		_, err := transfer.OpenFolder(t.Context(), uploadOf(from, to), localDisk(), serveSFTP(t))
		var failed *transfer.PathError
		if !errors.Is(err, want) || !errors.As(err, &failed) || failed.Local {
			t.Errorf("OpenFolder(%q) error = %v, want %v of the remote side", to, err, want)
		}
	}
	hidden := transfer.Request{Direction: transfer.Download, LocalPath: filepath.Join(directory, ".config"), RemotePath: from}
	if _, err := transfer.OpenFolder(t.Context(), hidden, localDisk(), serveSFTP(t)); !errors.Is(err, transfer.ErrProtected) {
		t.Errorf("OpenFolder() error = %v, want ErrProtected", err)
	}
}
