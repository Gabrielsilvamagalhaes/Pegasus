package session_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeKeyFolder keeps the files in memory. Err fails every write.
type FakeKeyFolder struct {
	Private, Public map[string][]byte
	Err             error
}

func (f *FakeKeyFolder) WriteNew(name string, private, public []byte) error {
	if f.Err != nil {
		return f.Err
	}
	f.Private, f.Public = map[string][]byte{name: private}, map[string][]byte{name: public}
	return nil
}

func wishedKey() session.KeyWish {
	return session.KeyWish{
		Name: "id_web", Kind: ssh.ED25519Key, Comment: "ana@laptop", Passphrase: keyPassphrase, KeepPassphrase: true,
	}
}

func TestAKeyIsMadeWithBothHalves(t *testing.T) {
	folder := FakeKeyFolder{}
	made, err := session.NewKeyMaker(&folder, &FakeHostSecrets{}).Make(wishedKey())
	if err != nil {
		t.Fatalf("Make() error = %v", err)
	}
	if made.Path != "~/.ssh/id_web" || string(folder.Public["id_web"]) != made.Line+"\n" {
		t.Errorf("made %+v with the public file %q", made, folder.Public["id_web"])
	}
	if !strings.HasPrefix(made.Line, "ssh-ed25519 ") || !strings.HasSuffix(made.Line, " ana@laptop") {
		t.Errorf("public line = %q", made.Line)
	}
	if _, err := ssh.ParsePrivateKey(folder.Private["id_web"], []byte(keyPassphrase)); err != nil {
		t.Errorf("the passphrase does not open the file: %v", err)
	}
}

func assertNewKeyError(t *testing.T, err error, code, value string) {
	t.Helper()
	var failure *session.NewKeyError
	if !errors.As(err, &failure) || failure.FailureCode() != code || failure.FailureParams()["value"] != value {
		t.Errorf("error = %v, want %s about %q", err, code, value)
	}
	if err != nil && strings.Contains(err.Error(), keyPassphrase) {
		t.Error("the error carries the passphrase")
	}
}

func TestAKeyNeedsTheNameOfANewFile(t *testing.T) {
	names := []string{"", ".", "..", ".hidden", "-f", "../id", "a/b", `a\b`, "a\nb", "id.pub", "config", "known_hosts", "authorized_keys"}
	for _, name := range names {
		wish := wishedKey()
		wish.Name = name
		_, err := session.NewKeyMaker(&FakeKeyFolder{}, &FakeHostSecrets{}).Make(wish)
		assertNewKeyError(t, err, "keyauth.name_invalid", name)
	}
}

// The comment goes to the server inside a command.
func TestAKeyCommentCannotLeaveItsQuotes(t *testing.T) {
	for _, comment := range []string{"ana's", "a\nb", `a"b`, `a\b`, "a!b"} {
		wish := wishedKey()
		wish.Comment = comment
		_, err := session.NewKeyMaker(&FakeKeyFolder{}, &FakeHostSecrets{}).Make(wish)
		assertNewKeyError(t, err, "keyauth.comment_invalid", comment)
	}
}

func TestAKeyThatCannotBeWrittenSaysWhy(t *testing.T) {
	for code, cause := range map[string]error{"keyauth.file_taken": fs.ErrExist, "keyauth.not_made": fs.ErrPermission} {
		_, err := session.NewKeyMaker(&FakeKeyFolder{Err: cause}, &FakeHostSecrets{}).Make(wishedKey())
		assertNewKeyError(t, err, code, "id_web")
	}
}

func TestThePassphraseOfANewKeyIsKeptOnlyWhenAskedTo(t *testing.T) {
	for _, keep := range []bool{true, false} {
		secrets, wish := FakeHostSecrets{}, wishedKey()
		wish.KeepPassphrase = keep
		maker := session.NewKeyMaker(&FakeKeyFolder{}, &secrets)
		made, err := maker.Make(wish)
		if err != nil {
			t.Fatal(err)
		}
		for path, want := range map[string]bool{"~/.ssh/other": false, made.Path: keep} {
			secrets.Password = ""
			login := host.Authentication{Method: host.KeyAuth, KeyPath: path}
			if err := maker.HostSaved(t.Context(), savedHostID, login); err != nil || (secrets.Password != "") != want {
				t.Errorf("keep %t, %s: saved = %t, %v; want %t", keep, path, secrets.Password != "", err, want)
			}
		}
	}
}

func TestAPassphraseTheKeyringRefusesIsReported(t *testing.T) {
	maker := session.NewKeyMaker(&FakeKeyFolder{}, &FakeHostSecrets{Err: vault.ErrUnavailable})
	made, err := maker.Make(wishedKey())
	if err != nil {
		t.Fatal(err)
	}
	err = maker.HostSaved(t.Context(), savedHostID, host.Authentication{Method: host.KeyAuth, KeyPath: made.Path})
	if !errors.Is(err, vault.ErrUnavailable) {
		t.Errorf("HostSaved() error = %v, want ErrUnavailable", err)
	}
}

func TestDiskKeyFolderNeverReplacesAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".ssh")
	folder := session.NewDiskKeyFolder(path)
	if err := folder.WriteNew("id", []byte("private"), []byte("public")); err != nil {
		t.Fatalf("WriteNew() error = %v", err)
	}
	for name, want := range map[string]fs.FileMode{"": 0o700, "id": 0o600, "id.pub": 0o644} {
		if info, err := os.Stat(filepath.Join(path, name)); err != nil || info.Mode().Perm() != want {
			t.Errorf("mode of %q = %v, %v; want %v", name, info, err, want)
		}
	}
	if err := os.WriteFile(filepath.Join(path, "alone.pub"), []byte("kept"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"id", "alone"} {
		if err := folder.WriteNew(name, []byte("new"), []byte("new")); !errors.Is(err, fs.ErrExist) {
			t.Errorf("WriteNew(%q) error = %v, want ErrExist", name, err)
		}
	}
	for name, want := range map[string]string{"id": "private", "id.pub": "public", "alone.pub": "kept", "alone": ""} {
		if content, _ := os.ReadFile(filepath.Join(path, name)); string(content) != want {
			t.Errorf("%s = %q, want %q", name, content, want)
		}
	}
}
