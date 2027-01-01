//go:build integration

package integration

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const sudoPassword = vault.Secret(TestPassword)

func rootDesk(t *testing.T, user string) (*filesDesk, files.Root) {
	t.Helper()
	desk := openFilesDeskAs(t, user)
	return desk, files.NewRoot(sftpchannel.NewSessions(desk.registry))
}

func expectFailure(t *testing.T, err error, code string) map[string]string {
	t.Helper()
	var failure *files.Failure
	if !errors.As(err, &failure) || failure.FailureCode() != "files."+code {
		t.Fatalf("error = %v, want files.%s", err, code)
	}
	return failure.FailureParams()
}

func TestAFileOfRootIsSavedWithSudoAndStaysAsItWas(t *testing.T) {
	desk, root := rootDesk(t, SudoUser)
	desk.shell(t, "printf 'old text' > /etc/app.conf && chown root:adm /etc/app.conf && chmod 640 /etc/app.conf && ln /etc/app.conf /etc/hard")
	ctx, path := t.Context(), "/etc/app.conf"
	_, err := desk.browser.Open(ctx, desk.id, path)
	expectFailure(t, err, "no_permission")
	_, err = root.Open(ctx, desk.id, "", path)
	expectFailure(t, err, "sudo_password_needed")
	_, err = root.Open(ctx, desk.id, "wrong", path)
	expectFailure(t, err, "sudo_refused")
	opened, err := root.Open(ctx, desk.id, sudoPassword, path)
	check(t, err)
	if opened.Text != "old text" || opened.LockedBy != "root" {
		t.Errorf("Open() = %+v, want the text of root", opened)
	}
	_, err = root.Save(ctx, desk.id, sudoPassword, path, "new", opened.Version)
	check(t, err)
	if found := desk.shell(t, "stat -c '%U:%G %a %h' "+path+"; cat /etc/hard; ls /etc | grep -c pegasus || true"); found != "root:adm 640 2\nnew0" {
		t.Errorf("after the save: %q", found)
	}
	if left := desk.shell(t, "pgrep -a sftp-server || true; ls -A /run/sudo/ts 2>/dev/null || true"); left != "" {
		t.Errorf("left on the server: %q, want no process of root and no ticket of sudo", left)
	}
}

func TestAnOpenFileOfRootIsToldFromOneOfTheUser(t *testing.T) {
	desk, root := rootDesk(t, SudoUser)
	desk.shell(t, "cd /tmp/site && mkdir shut && chmod 700 shut && touch shut/in theirs mine && chown root: theirs shut && chown sudouser: mine && chmod 600 theirs")
	if opened := desk.open(t, "/etc/passwd"); opened.LockedBy != "root" {
		t.Errorf("LockedBy = %q, want root", opened.LockedBy)
	}
	if opened := desk.open(t, siteFolder+"/mine"); opened.LockedBy != "" {
		t.Errorf("LockedBy = %q, want nobody", opened.LockedBy)
	}
	listing, err := desk.browser.List(t.Context(), desk.id, siteFolder)
	check(t, err)
	for _, entry := range listing.Entries {
		if entry.IsClosed != (entry.Name != "mine") {
			t.Errorf("%s: IsClosed = %t", entry.Name, entry.IsClosed)
		}
	}
	inside, err := root.List(t.Context(), desk.id, sudoPassword, siteFolder+"/shut")
	if err != nil || len(inside.Entries) != 1 || inside.Entries[0].Name != "in" {
		t.Errorf("List() as root = %+v, %v; want what is in the closed folder", inside, err)
	}
}

func TestANewFileInAFolderOfRootIsOfRoot(t *testing.T) {
	desk, root := rootDesk(t, SudoUser)
	_, err := root.SaveNew(t.Context(), desk.id, sudoPassword, "/etc/nginx/conf.d/gzip.conf", "gzip on;")
	check(t, err)
	if found := desk.shell(t, "stat -c '%U %a' /etc/nginx/conf.d /etc/nginx/conf.d/gzip.conf; cat /etc/nginx/conf.d/gzip.conf"); found != "root 755\nroot 644\ngzip on;" {
		t.Errorf("after the save: %q", found)
	}
}

func TestASudoersFileWithAMistakeIsNotSaved(t *testing.T) {
	desk, root := rootDesk(t, SudoUser)
	ctx, path := t.Context(), "/etc/sudoers"
	opened, err := root.Open(ctx, desk.id, sudoPassword, path)
	check(t, err)
	lines := strings.Count(opened.Text, "\n")
	_, err = root.Save(ctx, desk.id, sudoPassword, path, opened.Text+"deploy ALL=ALL)\n", opened.Version)
	params := expectFailure(t, err, "sudoers_mistake")
	if want := "/etc/sudoers:"; params["line"] == "" || !strings.HasPrefix(params["output"], want) {
		t.Errorf("params = %q after %d good lines, want the line and the output", params, lines)
	}
	_, err = root.Save(ctx, desk.id, sudoPassword, path, opened.Text+"# ok\n", opened.Version)
	check(t, err)
	if found := desk.shell(t, "stat -c '%U:%G %a' /etc/sudoers; tail -n 1 /etc/sudoers"); found != "root:root 440\n# ok" {
		t.Errorf("after the save: %q", found)
	}
}

func TestSudoThatIsNotForTheUserSaysSo(t *testing.T) {
	desk, root := rootDesk(t, PasswordUser)
	_, err := root.Open(t.Context(), desk.id, sudoPassword, "/etc/shadow")
	expectFailure(t, err, "sudo_not_allowed")
	desk.shell(t, "echo 'pwuser ALL=(root) NOPASSWD: /usr/bin/id' > /etc/sudoers.d/pwuser && chmod 440 /etc/sudoers.d/pwuser")
	_, err = root.Open(t.Context(), desk.id, sudoPassword, "/etc/shadow")
	expectFailure(t, err, "sudo_not_allowed")
	desk.shell(t, "echo 'pwuser ALL=(root) NOPASSWD: ALL' > /etc/sudoers.d/pwuser")
	if opened, err := root.Open(t.Context(), desk.id, "", "/etc/shadow"); err != nil || opened.Text == "" {
		t.Errorf("Open() without a password = %v, want the text where sudo asks for none", err)
	}
}
