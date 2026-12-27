package transfer_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func TestPathRules(t *testing.T) {
	rules := transfer.NewPathRules("/home/u", "/var/lib/pegasus-data")
	cases := []struct {
		path string
		want error
	}{
		{"/home/u/notes.txt", nil},
		{"/tmp/report.pdf", nil},
		{"/var/lib/pegasus-data-other/a", nil},
		{"notes.txt", transfer.ErrInvalidPath},
		{"~/notes.txt", transfer.ErrInvalidPath},
		{"/home/u/a/../.ssh/x", transfer.ErrInvalidPath},
		{"/home/u/./a", transfer.ErrInvalidPath},
		{"/tmp/a\nb", transfer.ErrInvalidPath},
		{"/tmp/a\x00b", transfer.ErrInvalidPath},
		{"/home/u/.ssh/id_ed25519", transfer.ErrProtected},
		{"/home/u/.ssh/authorized_keys", transfer.ErrProtected},
		{"/home/u/.bashrc", transfer.ErrProtected},
		{"/home/u/.zshrc", transfer.ErrProtected},
		{"/home/u/.profile", transfer.ErrProtected},
		{"/home/u/.config/autostart/x.desktop", transfer.ErrProtected},
		{"/home/u/.claude/settings.json", transfer.ErrProtected},
		{"/home/u/.claude.json", transfer.ErrProtected},
		{"/home/u/.local/share/pegasus/pegasus.db", transfer.ErrProtected},
		{"/srv/project/.env", transfer.ErrProtected},
		{"/srv/project/.git/hooks/pre-commit", transfer.ErrProtected},
		{"/tmp/id_rsa", transfer.ErrProtected},
		{"/tmp/server.PEM", transfer.ErrProtected},
		{"/var/lib/pegasus-data/pegasus.db", transfer.ErrProtected},
		{"/proc/self/environ", transfer.ErrProtected},
		{"/dev/sda", transfer.ErrProtected},
		{"/run/user/1000/pegasus/mcp.sock", transfer.ErrProtected},
	}
	for _, tc := range cases {
		if err := rules.Check(tc.path); !errors.Is(err, tc.want) || (tc.want == nil) != (err == nil) {
			t.Errorf("Check(%q) = %v, want %v", tc.path, err, tc.want)
		}
	}
}

// A protected place stays protected when it is a link to one that does not look it.
func TestPathRulesFollowTheLinksOfWhatTheyKeep(t *testing.T) {
	home := t.TempDir()
	dotfiles := filepath.Join(home, "dotfiles")
	must(t, os.MkdirAll(filepath.Join(dotfiles, "ssh"), 0o700))
	must(t, os.WriteFile(filepath.Join(dotfiles, "bashrc"), []byte("x"), 0o600))
	must(t, os.Symlink(filepath.Join(dotfiles, "ssh"), filepath.Join(home, ".ssh")))
	must(t, os.Symlink(filepath.Join(dotfiles, "bashrc"), filepath.Join(home, ".bashrc")))
	rules := transfer.NewPathRules(home)
	for _, path := range []string{filepath.Join(dotfiles, "ssh", "config"), filepath.Join(dotfiles, "bashrc")} {
		if err := rules.Check(path); !errors.Is(err, transfer.ErrProtected) {
			t.Errorf("Check(%q) = %v, want ErrProtected", path, err)
		}
	}
}
