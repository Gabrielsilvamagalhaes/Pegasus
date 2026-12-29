package session_test

import (
	"errors"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func publicHalf(t *testing.T, private []byte) []byte {
	t.Helper()
	signer, err := gossh.ParsePrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return gossh.MarshalAuthorizedKey(signer.PublicKey())
}

func TestCheckKeyFileReadsTheFacts(t *testing.T) {
	files := &FakeKeyFiles{Files: map[string][]byte{keyPath: generatedKey(t, keyPassphrase)}}
	facts, err := session.CheckKeyFile(files, " "+keyPath+" ")
	if err != nil || !facts.HasPassphrase || facts.Algorithm != gossh.KeyAlgoED25519 {
		t.Errorf("CheckKeyFile() = %+v, %v; want an encrypted ed25519 key", facts, err)
	}
}

func TestCheckKeyFileExplainsWhatCannotBeUsed(t *testing.T) {
	private := generatedKey(t, "")
	files := &FakeKeyFiles{Files: map[string][]byte{
		"/keys/id": private, "/keys/id.pub": publicHalf(t, private),
		"/keys/alone.pub": publicHalf(t, private), "/keys/text": []byte("hello"),
	}}
	cases := map[string]struct{ code, private string }{
		"/keys/id.pub":    {"keyauth.public_half", "/keys/id"},
		"/keys/alone.pub": {"keyauth.public_alone", ""},
		"/keys/text":      {"keyauth.format", ""},
		"/keys/none":      {"keyauth.missing", ""},
		"id":              {"keyauth.path_relative", ""},
		"":                {"keyauth.path_required", ""},
	}
	for path, want := range cases {
		_, err := session.CheckKeyFile(files, path)
		var failure interface {
			error
			FailureCode() string
			FailureParams() map[string]string
		}
		if !errors.As(err, &failure) || failure.FailureCode() != want.code || failure.FailureParams()["private"] != want.private {
			t.Errorf("CheckKeyFile(%q) error = %v, want %+v", path, err, want)
		}
	}
}
