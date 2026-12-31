package ssh_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestGeneratedKeysOpenWithTheirPassphrase(t *testing.T) {
	cases := []struct {
		kind       ssh.KeyKind
		passphrase string
		algorithm  string
	}{
		{ssh.ED25519Key, "", "ssh-ed25519"},
		{ssh.ED25519Key, "opens-it", "ssh-ed25519"},
		{ssh.RSAKey, "opens-it", "ssh-rsa"},
	}
	for _, tc := range cases {
		made, err := ssh.GenerateKey(tc.kind, "ana@laptop", []byte(tc.passphrase))
		if err != nil {
			t.Fatalf("GenerateKey(%s) error = %v", tc.kind, err)
		}
		if _, err := ssh.ParsePrivateKey(made.File, []byte(tc.passphrase)); err != nil {
			t.Errorf("%s: the file does not open: %v", tc.kind, err)
		}
		facts, err := ssh.ReadKeyFacts(made.File)
		if want := (ssh.KeyFacts{Algorithm: tc.algorithm, HasPassphrase: tc.passphrase != ""}); err != nil || facts != want {
			t.Errorf("ReadKeyFacts() = %+v, %v; want %+v", facts, err, want)
		}
		public, comment, _, _, err := gossh.ParseAuthorizedKey([]byte(made.Public.Line))
		if err != nil || comment != "ana@laptop" || gossh.FingerprintSHA256(public) != made.Public.Fingerprint {
			t.Errorf("public line = %+v, %v", made.Public, err)
		}
	}
}

func TestAPassphraseIsAskedForAndChecked(t *testing.T) {
	made, err := ssh.GenerateKey(ssh.ED25519Key, "", []byte("opens-it"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ssh.ParsePrivateKey(made.File, nil); !errors.Is(err, ssh.ErrPassphraseRequired) {
		t.Errorf("without a passphrase: %v", err)
	}
	if strings.HasSuffix(made.Public.Line, " ") {
		t.Error("the line of a key without a comment ends in a space")
	}
}

func TestGenerateKeyNamesAnUnknownKind(t *testing.T) {
	if _, err := ssh.GenerateKey("dsa", "", nil); err == nil || !strings.Contains(err.Error(), `"dsa"`) {
		t.Errorf("GenerateKey(dsa) error = %v, want one that names it", err)
	}
}

func TestANewKeyFileIsNeverPrinted(t *testing.T) {
	made, err := ssh.GenerateKey(ssh.ED25519Key, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(made)
	printed := fmt.Sprintf("%v %+v %#v %s", made, made, made, encoded)
	if err != nil || strings.Contains(printed, "PRIVATE KEY") || !strings.Contains(string(encoded), "[redacted]") {
		t.Errorf("the key was printed: %v", err)
	}
}
