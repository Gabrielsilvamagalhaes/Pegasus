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

func TestCredentialsAreKnownByTheirNames(t *testing.T) {
	rules := transfer.NewPathRules("")
	refused := []string{
		"id_rsa", "id_rsa.pub", "id_dsa", "id_ecdsa", "id_ed25519", "deploy_rsa", "deploy_ecdsa", "deploy_ed25519",
		"server.pem", "server.pem.bak", "server.key", "AuthKey.p8", "putty.ppk", "store.p12", "store.pfx", "store.jks",
		"debug.keystore", "vault.kdbx", "office.ovpn", "backup.gpg", "secret.asc", "authorized_keys", "credentials",
		"credentials.json", "kubeconfig", "token", "secrets.yaml", "secrets.yml", "terraform.tfstate",
		"service-account.json", "service-account-prod.json", "KUBECONFIG", "Token",
	}
	for _, name := range refused {
		if err := rules.Check("/srv/" + name); !errors.Is(err, transfer.ErrProtected) {
			t.Errorf("Check(%q) = %v, want ErrProtected", name, err)
		}
	}
	for _, name := range []string{
		"app.sqlite", "app.db", "tokens.csv", "tokenizer.go", "secrets.md", "main.tf", "monkey.txt", "service.json",
	} {
		if err := rules.Check("/srv/" + name); err != nil {
			t.Errorf("Check(%q) = %v, want it allowed", name, err)
		}
	}
}

func TestASecondNameOfAProtectedFileIsProtected(t *testing.T) {
	directory := temporary(t)
	kept, other := write(t, filepath.Join(directory, "kept"), "x"), filepath.Join(directory, "other")
	must(t, os.Link(kept, other))
	if err := transfer.NewPathRules("", kept).Check(other); !errors.Is(err, transfer.ErrProtected) {
		t.Errorf("Check() = %v, want ErrProtected", err)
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

func TestWhatTheUserPickedOnlyHasToBeAPlainPath(t *testing.T) {
	rules := transfer.ChosenByUser()
	if err := rules.Check("/home/u/.config/id_rsa"); err != nil {
		t.Errorf("Check() error = %v, want a hidden path allowed", err)
	}
	if err := rules.Check("/home/u/../a"); !errors.Is(err, transfer.ErrInvalidPath) {
		t.Errorf("Check() error = %v, want ErrInvalidPath", err)
	}
}
