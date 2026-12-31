package session_test

import (
	"context"
	"crypto/ed25519"
	"encoding/pem"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const (
	keyPath       = "~/keys/id_ed25519"
	keyPassphrase = "opens-the-key"
)

// FakeKeyFiles serves files from memory and counts the reads.
type FakeKeyFiles struct {
	Files map[string][]byte
	Err   error
	Reads []string
}

func (f *FakeKeyFiles) ReadKey(path string) ([]byte, error) {
	f.Reads = append(f.Reads, path)
	if f.Err != nil {
		return nil, f.Err
	}
	content, ok := f.Files[path]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return content, nil
}

// FakeHostAuthentications answers the same for every host.
type FakeHostAuthentications struct {
	Current host.Authentication
	Err     error
}

func (f FakeHostAuthentications) Authentication(context.Context, host.ID) (host.Authentication, error) {
	return f.Current, f.Err
}

func generatedKey(t *testing.T, passphrase string) []byte {
	t.Helper()
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	block, err := gossh.MarshalPrivateKey(private, "test")
	if passphrase != "" {
		block, err = gossh.MarshalPrivateKeyWithPassphrase(private, "test", []byte(passphrase))
	}
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(block)
}

type keyRun struct {
	methods  FakeHostAuthentications
	files    FakeKeyFiles
	held     FakeUserAgent
	secrets  FakeHostSecrets
	prompter FakeCredentialPrompter
	dialer   sshtest.FakeSSHDialer
}

func newKeyRun(t *testing.T, passphrase string) *keyRun {
	t.Helper()
	return &keyRun{
		methods: FakeHostAuthentications{Current: host.Authentication{Method: host.KeyAuth, KeyPath: keyPath}},
		files:   FakeKeyFiles{Files: map[string][]byte{keyPath: generatedKey(t, passphrase)}},
	}
}

func (r *keyRun) open(t *testing.T, rejections int) error {
	t.Helper()
	for range rejections {
		r.dialer.Failures = append(r.dialer.Failures, fmt.Errorf("log in: %w", ssh.ErrAuthRejected))
	}
	r.dialer.Connection = &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}
	registry := session.NewRegistry(&r.dialer, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	passwords := session.NewHostPasswords(&r.secrets, &r.prompter)
	sources := session.NewHostKeys(r.methods, &r.files, r.held, &r.secrets, &r.prompter, passwords)
	size := ssh.WindowSize{Columns: 80, Rows: 24}
	sessions := session.NewHostSessions(FakeSavedHosts{}, registry, sources)
	_, err := sessions.Open(t.Context(), savedHostID, session.OpenerUser, size)
	return err
}

func (r *keyRun) assertOfferedAKey(t *testing.T) {
	t.Helper()
	if len(r.dialer.Credentials) != 1 {
		t.Fatalf("the server was offered %d credentials, want 1", len(r.dialer.Credentials))
	}
	if _, ok := r.dialer.Credentials[0].(ssh.PrivateKey); !ok {
		t.Errorf("offered %T, want ssh.PrivateKey", r.dialer.Credentials[0])
	}
}

func assertKeyError(t *testing.T, err error, code string) {
	t.Helper()
	var failure *session.KeyError
	if !errors.As(err, &failure) || failure.FailureCode() != code {
		t.Fatalf("Open() error = %v, want %s", err, code)
	}
	if failure.FailureParams()["path"] != keyPath || !strings.Contains(err.Error(), keyPath) {
		t.Errorf("error %v and params %v do not name %s", err, failure.FailureParams(), keyPath)
	}
	if strings.Contains(err.Error(), "PRIVATE KEY-----") || strings.Contains(err.Error(), keyPassphrase) {
		t.Error("the error carries a secret")
	}
}

func TestAPlainKeyConnectsWithoutAPrompt(t *testing.T) {
	run := newKeyRun(t, "")
	for range 2 {
		if err := run.open(t, 0); err != nil {
			t.Fatalf("Open() error = %v", err)
		}
	}
	if len(run.files.Reads) != 2 || len(run.prompter.Questions) != 0 {
		t.Errorf("reads = %v, questions = %v; want a read per connection and no question", run.files.Reads, run.prompter.Questions)
	}
}

func TestAPasswordHostGoesToTheFallback(t *testing.T) {
	run := newKeyRun(t, "")
	run.methods.Current = host.Authentication{Method: host.PasswordAuth}
	run.prompter.Answers = []session.CredentialAnswer{{Secret: "typed", Save: true}}
	if err := run.open(t, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if len(run.files.Reads) != 0 || run.secrets.Password != "typed" {
		t.Errorf("reads = %v; want none and the password saved by the fallback", run.files.Reads)
	}
}

func TestAPassphraseIsAskedOnceAndSavedWhenAsked(t *testing.T) {
	for _, save := range []bool{true, false} {
		run := newKeyRun(t, keyPassphrase)
		run.prompter.Answers = []session.CredentialAnswer{{Secret: keyPassphrase, Save: save}}
		if err := run.open(t, 0); err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		run.assertOfferedAKey(t)
		question := run.prompter.Questions[0]
		if question.Kind != host.PassphraseSecret || question.Reason != session.ReasonMissing || question.Attempt != 1 {
			t.Errorf("question = %+v", question)
		}
		if saved := string(run.secrets.Password) == keyPassphrase; saved != save {
			t.Errorf("saved = %t, want %t", saved, save)
		}
	}
}

func TestASavedPassphraseOpensTheKeyWithoutAPrompt(t *testing.T) {
	run := newKeyRun(t, keyPassphrase)
	run.secrets.Password = keyPassphrase
	if err := run.open(t, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	run.assertOfferedAKey(t)
	if len(run.prompter.Questions) != 0 {
		t.Errorf("questions = %v, want none", run.prompter.Questions)
	}
}

func TestAStaleSavedPassphraseIsAskedForAndReplaced(t *testing.T) {
	run := newKeyRun(t, keyPassphrase)
	run.secrets.Password = "stale"
	run.prompter.Answers = []session.CredentialAnswer{{Secret: keyPassphrase, Save: true}}
	if err := run.open(t, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	question := run.prompter.Questions[0]
	if question.Reason != session.ReasonRejected || !question.Saved || string(run.secrets.Password) != keyPassphrase {
		t.Errorf("question = %+v", question)
	}
}

func TestAWrongPassphraseNeverReachesTheServer(t *testing.T) {
	for _, typed := range []vault.Secret{"typo", ""} {
		run := newKeyRun(t, keyPassphrase)
		run.prompter.Answers = []session.CredentialAnswer{{Secret: typed, Save: true}}
		assertKeyError(t, run.open(t, 0), "keyauth.passphrase")
		if len(run.dialer.Credentials) != 0 || run.secrets.Password != "" || len(run.prompter.Questions) != 1 {
			t.Errorf("dialed %d times with %d questions", len(run.dialer.Credentials), len(run.prompter.Questions))
		}
	}
}

func TestACancelledPassphraseStopsTheConnection(t *testing.T) {
	run := newKeyRun(t, keyPassphrase)
	if err := run.open(t, 0); !errors.Is(err, session.ErrCredentialNotGiven) {
		t.Errorf("Open() error = %v, want ErrCredentialNotGiven", err)
	}
}

func TestAKeyThatCannotBeUsedNamesThePathAndProblem(t *testing.T) {
	cases := map[string]func(*keyRun){
		"keyauth.missing":    func(r *keyRun) { r.files.Files = nil },
		"keyauth.unreadable": func(r *keyRun) { r.files.Err = fs.ErrPermission },
		"keyauth.format":     func(r *keyRun) { r.files.Files[keyPath] = []byte("not a key") },
	}
	for code, arrange := range cases {
		t.Run(code, func(t *testing.T) {
			run := newKeyRun(t, "")
			arrange(run)
			assertKeyError(t, run.open(t, 0), code)
			if len(run.dialer.Credentials) != 0 {
				t.Error("the server was dialed")
			}
		})
	}
}

func TestARejectedKeyIsNotOfferedAgain(t *testing.T) {
	run := newKeyRun(t, "")
	err := run.open(t, 1)
	assertKeyError(t, err, "keyauth.rejected")
	if !errors.Is(err, ssh.ErrAuthRejected) || len(run.dialer.Credentials) != 1 {
		t.Errorf("error = %v after %d dials", err, len(run.dialer.Credentials))
	}
}

func TestAPassphraseThatCannotBeSavedStillConnects(t *testing.T) {
	run := newKeyRun(t, keyPassphrase)
	run.secrets.Err = vault.ErrUnavailable
	run.prompter.Answers = []session.CredentialAnswer{{Secret: keyPassphrase, Save: true}}
	if err := run.open(t, 0); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	if len(run.prompter.NotSaved) != 1 || run.prompter.Questions[0].Reason != session.ReasonUnreadable {
		t.Errorf("not saved = %v, question = %+v", run.prompter.NotSaved, run.prompter.Questions[0])
	}
}

func TestAnUnknownMethodStopsTheConnection(t *testing.T) {
	run := newKeyRun(t, "")
	run.methods.Err = host.ErrNotFound
	if err := run.open(t, 0); !errors.Is(err, host.ErrNotFound) {
		t.Errorf("Open() error = %v, want ErrNotFound", err)
	}
}

func TestDiskKeyFilesReadsRegularFilesAndExpandsHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "id"), []byte("content"), 0o600); err != nil {
		t.Fatal(err)
	}
	files := session.NewDiskKeyFiles()
	for _, path := range []string{"~/id", filepath.Join(home, "id")} {
		if content, err := files.ReadKey(path); err != nil || string(content) != "content" {
			t.Errorf("ReadKey(%q) = %d bytes, %v", path, len(content), err)
		}
	}
	if _, err := files.ReadKey("~/gone"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("ReadKey of a missing file error = %v", err)
	}
	if _, err := files.ReadKey(home); err == nil {
		t.Error("ReadKey of a directory succeeded")
	}
}

func TestAnUnsupportedKeyHasItsOwnCodeAndAsksNothing(t *testing.T) {
	run := newKeyRun(t, "")
	run.files.Files[keyPath] = pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("noise")})
	assertKeyError(t, run.open(t, 0), "keyauth.unsupported")
	if len(run.prompter.Questions) != 0 || len(run.dialer.Credentials) != 0 {
		t.Errorf("questions = %d, dials = %d; want none", len(run.prompter.Questions), len(run.dialer.Credentials))
	}
}

func TestAKeyFileOverTheSizeLimitIsUnreadable(t *testing.T) {
	path := filepath.Join(t.TempDir(), "huge")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(path, 1<<20+1); err != nil {
		t.Fatal(err)
	}
	run := newKeyRun(t, "")
	run.methods.Current.KeyPath = path
	sources := session.NewHostKeys(run.methods, session.NewDiskKeyFiles(), run.held, &run.secrets, &run.prompter,
		session.NewHostPasswords(&run.secrets, &run.prompter))
	_, err := sources.SourceOf(host.Host{ID: savedHostID}, session.OpenerUser).
		Credential(t.Context(), session.CredentialRequest{Attempt: 1})
	var failure *session.KeyError
	if !errors.As(err, &failure) || failure.FailureCode() != "keyauth.unreadable" {
		t.Errorf("Credential() error = %v, want keyauth.unreadable", err)
	}
}
