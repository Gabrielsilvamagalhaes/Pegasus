package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// secretMark is part of every password typed in these tests, so one search
// finds any of them.
const secretMark = "s3cret"

// FakeEventBus records the events as the JSON the frontend would receive, and
// publishes the questions on Asked.
type FakeEventBus struct {
	Asked chan CredentialAsked

	mutex sync.Mutex
	sent  []string
}

func newFakeEventBus() *FakeEventBus { return &FakeEventBus{Asked: make(chan CredentialAsked, 8)} }

func (f *FakeEventBus) emit(name string, data ...any) bool {
	encoded, err := json.Marshal(data)
	if err != nil {
		encoded = []byte(err.Error())
	}
	f.mutex.Lock()
	f.sent = append(f.sent, name+" "+string(encoded))
	f.mutex.Unlock()
	if asked, ok := data[0].(CredentialAsked); ok {
		f.Asked <- asked
	}
	return true
}

func (f *FakeEventBus) all() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return strings.Join(f.sent, "\n")
}

func (f *FakeEventBus) expect(t *testing.T, name string) {
	t.Helper()
	if !strings.Contains(f.all(), name+" ") {
		t.Errorf("events = %s, want %s", f.all(), name)
	}
}

// savedHostApp is the backend of a saved host, with the keyring and the server faked.
type savedHostApp struct {
	dir      string
	events   *FakeEventBus
	store    *vaulttest.FakeSecretStore
	dialer   *sshtest.FakeSSHDialer
	vault    *VaultService
	hosts    *HostService
	terminal *TerminalService
	saved    host.Host
}

func newSavedHostApp(t *testing.T, rejections int) *savedHostApp {
	t.Helper()
	app := &savedHostApp{dir: t.TempDir(), events: newFakeEventBus(), store: vaulttest.NewFakeSecretStore()}
	database := sqlitedb.New(filepath.Join(app.dir, "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	app.dialer = &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}}
	for range rejections {
		app.dialer.Failures = append(app.dialer.Failures, fmt.Errorf("log in: %w", ssh.ErrAuthRejected))
	}
	var deps dependencies
	deps.hosts = host.NewRepository(database)
	deps.hostSecrets = vault.NewHostSecrets(host.NewSecretRefs(database), app.store)
	deps.prompts = newCredentialPrompts(app.events.emit)
	deps.registry = session.NewRegistry(app.dialer, sessiontest.NewFakeObserver())
	t.Cleanup(deps.registry.Sessions().CloseAll)
	opener := session.NewHostSessions(deps.hosts, deps.registry, session.NewHostPasswords(deps.hostSecrets, deps.prompts))
	deps.agentSessions = session.NewAgentSessions(deps.hosts, opener, deps.registry)
	deps.agentsMD = agentsmd.NewStore(t.TempDir(), deps.hosts)
	app.vault = NewVaultService(deps.hostSecrets, deps.prompts)
	app.hosts = NewHostService(deps.hosts).withDeletionHooks(hostDeletionHooks(deps))
	app.terminal = NewTerminalService(deps.registry.Sessions(), nil).withRegistry(deps.registry).withSavedHosts(opener)
	app.create(t)
	return app
}

func (a *savedHostApp) create(t *testing.T) {
	t.Helper()
	saved, err := a.hosts.CreateHost(t.Context(), host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"})
	if err != nil {
		t.Fatalf("CreateHost() error = %v", err)
	}
	a.saved = saved
}

// open connects in the background, as a call from the frontend does.
func (a *savedHostApp) open(ctx context.Context) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := a.terminal.OpenSavedHost(ctx, a.saved.ID, TerminalSize{Columns: 80, Rows: 24})
		done <- err
	}()
	return done
}

func (a *savedHostApp) answer(t *testing.T, typed vault.Secret) CredentialAsked {
	t.Helper()
	asked := receive(t, a.events.Asked)
	if err := a.vault.AnswerCredential(CredentialReply{QuestionID: asked.QuestionID, Secret: typed, Save: true}); err != nil {
		t.Fatalf("AnswerCredential() error = %v", err)
	}
	return asked
}

func receive[T any](t *testing.T, from <-chan T) T {
	t.Helper()
	select {
	case received := <-from:
		return received
	case <-time.After(10 * time.Second):
		t.Fatal("nothing arrived in 10s")
		panic("unreachable")
	}
}

func assertCode(t *testing.T, err error, want ErrorCode) {
	t.Helper()
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != want {
		t.Errorf("error = %v, want code %s", err, want)
	}
}

func (a *savedHostApp) assertKeyringHolds(t *testing.T, want ...string) {
	t.Helper()
	values := a.store.Values()
	if len(values) != len(want) {
		t.Fatalf("the keyring has %d entries, want %d", len(values), len(want))
	}
	if len(want) == 1 && string(values[0]) != want[0] {
		t.Error("the keyring holds another password")
	}
}

// captureLogs sends every log of the test, at any level, to the returned buffer.
func captureLogs(t *testing.T) *bytes.Buffer {
	t.Helper()
	logged, previous := &bytes.Buffer{}, slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(logged, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return logged
}

// The central promise of issue #5: a password goes from the user to the keyring
// and the server, and shows up nowhere else.
func TestThePasswordNeverLeavesTheKeyring(t *testing.T) {
	logged := captureLogs(t)
	app := newSavedHostApp(t, 2)
	if err := app.vault.SavePassword(t.Context(), app.saved.ID, secretMark+"-stale"); err != nil {
		t.Fatalf("SavePassword() error = %v", err)
	}
	opening := app.open(t.Context())
	app.answer(t, secretMark+"-typo")
	app.answer(t, secretMark+"-fresh")
	if err := receive(t, opening); err != nil {
		t.Fatalf("OpenSavedHost() error = %v", err)
	}
	app.assertKeyringHolds(t, secretMark+"-fresh")

	app.store.FailWith(vault.ErrUnavailable)
	unsaved := app.vault.SavePassword(t.Context(), app.saved.ID, secretMark+"-unsaved")
	assertCode(t, unsaved, "credentials.keyring_unavailable")
	app.dialer.Failures = append(app.dialer.Failures, nil, ssh.ErrAuthRejected)
	opening = app.open(t.Context())
	app.answer(t, secretMark+"-refused")
	asked := receive(t, app.events.Asked)
	if err := app.vault.DismissCredential(asked.QuestionID); err != nil {
		t.Fatalf("DismissCredential() error = %v", err)
	}
	refused := receive(t, opening)
	assertCode(t, refused, codeCredentialCancelled)

	places := map[string]string{
		"log": logged.String(), "events": app.events.all(), "errors": jsonOf(t, unsaved, refused) + unsaved.Error() + refused.Error(),
		"database": readFiles(t, app.dir), "session list": jsonOf(t, app.terminal.ListSessions()),
	}
	for place, content := range places {
		if content == "" || strings.Contains(content, secretMark) {
			t.Errorf("the %s holds a password, or nothing was captured: %q", place, content)
		}
	}
}

func jsonOf(t *testing.T, values ...any) string {
	t.Helper()
	encoded, err := json.Marshal(values)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func readFiles(t *testing.T, dir string) string {
	t.Helper()
	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var content strings.Builder
	for _, file := range files {
		read, err := os.ReadFile(filepath.Join(dir, file.Name()))
		if err != nil {
			t.Fatal(err)
		}
		content.Write(read)
	}
	return content.String()
}

func TestASavedPasswordAsksNothing(t *testing.T) {
	app := newSavedHostApp(t, 0)
	if err := app.vault.SavePassword(t.Context(), app.saved.ID, "typed"); err != nil {
		t.Fatalf("SavePassword() error = %v", err)
	}
	if err := receive(t, app.open(t.Context())); err != nil {
		t.Fatalf("OpenSavedHost() error = %v", err)
	}
	if events := app.events.all(); events != "" {
		t.Errorf("events = %s, want none", events)
	}
	if saved, err := app.vault.HasPassword(t.Context(), app.saved.ID); !saved || err != nil {
		t.Errorf("HasPassword() = %t, %v, want true", saved, err)
	}
	if err := app.vault.ForgetPassword(t.Context(), app.saved.ID); err != nil {
		t.Errorf("ForgetPassword() error = %v", err)
	}
	app.assertKeyringHolds(t)
}

func TestWithoutAKeyringEachConnectionAsks(t *testing.T) {
	app := newSavedHostApp(t, 0)
	app.store.FailWith(vault.ErrUnavailable)
	for range 2 {
		opening := app.open(t.Context())
		if asked := app.answer(t, "typed"); asked.Attempt != 1 || asked.Label != "web-1" {
			t.Errorf("question = %+v, want the first attempt on web-1", asked)
		}
		if err := receive(t, opening); err != nil {
			t.Fatalf("OpenSavedHost() error = %v", err)
		}
	}
	app.events.expect(t, "credentials:not-saved")
	if saved, err := app.vault.HasPassword(t.Context(), app.saved.ID); saved || err != nil {
		t.Errorf("HasPassword() = %t, %v, want nothing saved", saved, err)
	}
}

func TestAQuestionIsAnsweredOnce(t *testing.T) {
	app := newSavedHostApp(t, 0)
	opening := app.open(t.Context())
	asked := receive(t, app.events.Asked)
	if waiting := app.vault.ListCredentialQuestions(); len(waiting) != 1 || waiting[0] != asked {
		t.Errorf("ListCredentialQuestions() = %+v, want %+v", waiting, asked)
	}
	reply := CredentialReply{QuestionID: asked.QuestionID, Secret: "typed"}
	if err := app.vault.AnswerCredential(reply); err != nil {
		t.Fatalf("AnswerCredential() error = %v", err)
	}
	assertCode(t, app.vault.AnswerCredential(reply), codeQuestionExpired)
	if err := receive(t, opening); err != nil {
		t.Errorf("OpenSavedHost() error = %v", err)
	}
	app.events.expect(t, "credentials:settled")
	app.assertKeyringHolds(t)
}

func TestAQuestionNobodyAnswersIsReleased(t *testing.T) {
	releases := map[string]struct {
		limit   time.Duration
		release func(app *savedHostApp, cancel context.CancelFunc)
		want    ErrorCode
	}{
		"limit":         {time.Millisecond, func(*savedHostApp, context.CancelFunc) {}, codeCredentialUnanswered},
		"cancelled":     {time.Hour, func(_ *savedHostApp, cancel context.CancelFunc) { cancel() }, codeTerminalFailure},
		"vault stops":   {time.Hour, func(app *savedHostApp, _ context.CancelFunc) { _ = app.vault.ServiceShutdown() }, codeTerminalFailure},
		"sessions stop": {time.Hour, func(app *savedHostApp, _ context.CancelFunc) { _ = app.terminal.ServiceShutdown() }, codeTerminalFailure},
	}
	for name, tc := range releases {
		t.Run(name, func(t *testing.T) {
			app := newSavedHostApp(t, 0)
			app.vault.prompts.limit = tc.limit
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			opening := app.open(ctx)
			receive(t, app.events.Asked)
			tc.release(app, cancel)
			assertCode(t, receive(t, opening), tc.want)
			app.events.expect(t, "credentials:settled")
			if waiting := app.vault.ListCredentialQuestions(); len(waiting) != 0 {
				t.Errorf("ListCredentialQuestions() = %+v, want none", waiting)
			}
		})
	}
}

func TestDeletingAHostRemovesItsKeyringEntries(t *testing.T) {
	app := newSavedHostApp(t, 0)
	if err := app.vault.SavePassword(t.Context(), app.saved.ID, "typed"); err != nil {
		t.Fatalf("SavePassword() error = %v", err)
	}
	app.store.FailWith(vault.ErrLocked)
	assertCode(t, app.hosts.DeleteHost(t.Context(), app.saved.ID), "credentials.not_forgotten")
	if listed, err := app.hosts.ListHosts(t.Context()); err != nil || len(listed) != 1 {
		t.Errorf("ListHosts() = %+v, %v, want the host kept while its password is", listed, err)
	}
	app.store.FailWith(nil)
	if err := app.hosts.DeleteHost(t.Context(), app.saved.ID); err != nil {
		t.Errorf("DeleteHost() error = %v", err)
	}
	app.assertKeyringHolds(t)
	assertCode(t, receive(t, app.open(t.Context())), codeHostNotFound)
}

// Regression for issue #5: the notice did not say what kind of secret it was
// about, so another kind would have been called a password.
func TestTheNoticeOfAnUnsavedSecretSaysItsKind(t *testing.T) {
	events := newFakeEventBus()
	question := session.CredentialQuestion{HostID: "h1", Label: "web-1", Kind: "passphrase"}
	newCredentialPrompts(events.emit).CredentialNotSaved(question, vault.ErrLocked)
	if sent := events.all(); !strings.Contains(sent, `"kind":"passphrase"`) {
		t.Errorf("event = %s, want the kind", sent)
	}
}
