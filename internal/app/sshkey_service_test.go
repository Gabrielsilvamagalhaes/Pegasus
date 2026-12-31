package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// FakeKeyFolder keeps nothing.
type FakeKeyFolder struct{}

func (FakeKeyFolder) WriteNew(string, []byte, []byte) error { return nil }

// FakeKeyInstalls records the last path and answers Err.
type FakeKeyInstalls struct {
	Path string
	Err  error
}

func (f *FakeKeyInstalls) Install(_ context.Context, path string, _ session.HostCandidate) error {
	f.Path = path
	return f.Err
}

// FakePassphrases keeps the last secret, or fails with Err.
type FakePassphrases struct {
	Kept vault.Secret
	Err  error
}

func (f *FakePassphrases) Read(context.Context, host.ID, host.SecretKind) (vault.Secret, error) {
	return "", vault.ErrNotFound
}

func (f *FakePassphrases) Save(_ context.Context, _ host.ID, _ host.SecretKind, secret vault.Secret) error {
	f.Kept = secret
	return f.Err
}

func TestSSHKeyServiceMakesAKeyAndKeepsItsPassphraseWithTheHost(t *testing.T) {
	var wish session.KeyWish
	asked := `{"name":"id_web","kind":"ed25519","comment":"ana@laptop","passphrase":"opens","keepPassphrase":true}`
	if err := json.Unmarshal([]byte(asked), &wish); err != nil {
		t.Fatal(err)
	}
	passphrases := &FakePassphrases{}
	maker := session.NewKeyMaker(FakeKeyFolder{}, passphrases)
	made, err := NewSSHKeyService(maker, &FakeKeyInstalls{}).GenerateKey(wish)
	if err != nil || made.Path != "~/.ssh/id_web" {
		t.Fatalf("GenerateKey() = %+v, %v", made, err)
	}
	hosts := hostsWithNewKeys{&FakeAuthenticationRepository{}, maker}
	login := host.Authentication{Method: host.KeyAuth, KeyPath: made.Path}
	if err := hosts.SetAuthentication(t.Context(), "h1", login); err != nil || passphrases.Kept != "opens" {
		t.Errorf("SetAuthentication() error = %v, kept = %t", err, passphrases.Kept != "")
	}
	passphrases.Err = vault.ErrUnavailable
	var coded *CodedError
	if err := hosts.SetAuthentication(t.Context(), "h1", login); !errors.As(err, &coded) || coded.Code != codePassphraseNotKept {
		t.Errorf("SetAuthentication() error = %v, want %s", err, codePassphraseNotKept)
	}
}

func TestSSHKeyServiceCodesItsFailures(t *testing.T) {
	service := NewSSHKeyService(session.NewKeyMaker(FakeKeyFolder{}, &FakePassphrases{}), &FakeKeyInstalls{})
	var coded *CodedError
	if _, err := service.GenerateKey(session.KeyWish{Name: "a/b"}); !errors.As(err, &coded) || coded.Code != "keyauth.name_invalid" {
		t.Errorf("GenerateKey() error = %v, want keyauth.name_invalid", err)
	}
	cases := map[ErrorCode]error{
		codeKeyInstallPassword: session.ErrNoTrialPassword,
		codeUnreachable:        ssh.ErrUnreachable,
		codeHeldKeyUnsigned:    ssh.ErrNotSigned,
		codeKeyInstallUnknown:  errors.New("boom"),
	}
	for code, cause := range cases {
		service.installs = &FakeKeyInstalls{Err: fmt.Errorf("install: %w", cause)}
		if err := service.PutKeyOnHost(t.Context(), "~/.ssh/id", session.HostCandidate{}); !errors.As(err, &coded) || coded.Code != code {
			t.Errorf("PutKeyOnHost() error = %v, want %s", err, code)
		}
	}
}

func TestTheDefaultCommentNamesUserAndComputer(t *testing.T) {
	if comment := (&SSHKeyService{}).DefaultComment(); !strings.Contains(comment, "@") {
		t.Errorf("DefaultComment() = %q, want user@computer", comment)
	}
}
