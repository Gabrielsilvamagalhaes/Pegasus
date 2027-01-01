package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

const sudoAgent session.OwnerID = "agent"

// sudoDesk is the application over a server whose sudo wants "s3cret-sudo", with
// one saved host.
type sudoDesk struct {
	*SudoService
	deps    dependencies
	events  *FakeEventBus
	store   *vaulttest.FakeSecretStore
	desktop *FakeNotificationSender
	server  *sessiontest.FakeIntegratedServer
	hosts   *HostService
	saved   host.Host
}

func newSudoDesk(t *testing.T) *sudoDesk {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk := &sudoDesk{
		events: newFakeEventBus(), store: vaulttest.NewFakeSecretStore(), desktop: &FakeNotificationSender{},
		server: &sessiontest.FakeIntegratedServer{},
	}
	desk.server.RunsSudo("s3cret-sudo")
	deps := dependencies{hosts: host.NewRepository(database), notifier: NewDesktopNotifier(desk.desktop)}
	deps.hostSecrets = vault.NewHostSecrets(host.NewSecretRefs(database), desk.store)
	deps.registry = session.NewRegistry(desk.server, sessiontest.NewFakeObserver())
	t.Cleanup(deps.registry.Sessions().CloseAll)
	deps.hostSessions = session.NewHostSessions(deps.hosts, deps.registry, FakeHostSources{}).WithShellIntegration(deps.hosts)
	deps.agentSessions = session.NewAgentSessions(deps.hosts, deps.hostSessions, deps.registry)
	deps.agentSessions.Connect(sudoAgent)
	deps.agentsMD = agentsmd.NewStore(t.TempDir(), deps.hosts)
	desk.SudoService = newSudoService(deps, desk.events.emit)
	desk.hosts = NewHostService(hostsWithSecrets{deps.hosts, deps.hostSecrets}).withDeletionHooks(hostDeletionHooks(deps))
	desk.deps = deps
	desk.create(t)
	return desk
}

func (d *sudoDesk) create(t *testing.T) {
	t.Helper()
	saved, err := d.hosts.CreateHost(t.Context(), host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"})
	if err != nil || d.deps.hosts.SetAgentAllowed(t.Context(), saved.ID, true) != nil {
		t.Fatalf("the host was not saved: %v", err)
	}
	d.saved = saved
}

func (d *sudoDesk) save(t *testing.T, password vault.Secret) {
	t.Helper()
	if err := d.SaveSudoPassword(t.Context(), d.saved.ID, password); err != nil {
		t.Fatalf("SaveSudoPassword() error = %v", err)
	}
}

func (d *sudoDesk) open(t *testing.T) session.ID {
	t.Helper()
	id, err := d.deps.agentSessions.Open(t.Context(), sudoAgent, d.saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// approved runs a command as after the approval of the user.
func (d *sudoDesk) approved(t *testing.T, id session.ID) session.CommandReport {
	t.Helper()
	report, err := d.deps.agentSessions.RunCommand(session.WithApprovedSudo(t.Context(), "sudo id"), sudoAgent, id, "sudo id")
	if err != nil {
		t.Errorf("RunCommand() error = %v", err)
	}
	return report
}

func (d *sudoDesk) awaitEvent(t *testing.T, state session.SudoPromptState) {
	t.Helper()
	for range 5000 {
		if strings.Contains(d.events.all(), fmt.Sprintf(`"state":%q`, state)) {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("events = %s, want the state %q", d.events.all(), state)
}

func TestTheSavedSudoPasswordIsUsedAndNeverShown(t *testing.T) {
	desk := newSudoDesk(t)
	if saved, err := desk.HasSudoPassword(t.Context(), desk.saved.ID); saved || err != nil {
		t.Errorf("HasSudoPassword() = %t, %v; want none", saved, err)
	}
	desk.save(t, "s3cret-sudo")
	if saved, err := desk.HasSudoPassword(t.Context(), desk.saved.ID); !saved || err != nil {
		t.Errorf("HasSudoPassword() = %t, %v; want one", saved, err)
	}
	if report := desk.approved(t, desk.open(t)); report.ExitCode != 0 || !strings.HasSuffix(report.Output.Text, "root") {
		t.Errorf("report = %+v, want it to run as root", report)
	}
	if everything := desk.events.all(); strings.Contains(everything, secretMark) || len(desk.desktop.Sent) != 0 {
		t.Errorf("events = %s and %d notifications, want nothing to tell", everything, len(desk.desktop.Sent))
	}
}

func TestWithoutASavedPasswordTheUserIsTold(t *testing.T) {
	desk := newSudoDesk(t)
	id := desk.open(t)
	reports := make(chan session.CommandReport, 1)
	go func() { reports <- desk.approved(t, id) }()
	desk.awaitEvent(t, session.SudoPasswordMissing)
	if prompts := desk.ListSudoPrompts(); len(prompts) != 1 || prompts[0].SessionID != id {
		t.Errorf("ListSudoPrompts() = %+v, want the terminal", prompts)
	}
	if err := desk.deps.registry.Sessions().Write(id, []byte("s3cret-sudo\r")); err != nil {
		t.Fatal(err)
	}
	if report := <-reports; report.State != session.CommandCompleted || strings.Contains(report.Output.Text, secretMark) {
		t.Errorf("report = %+v, want a completed command", report)
	}
	desk.awaitEvent(t, session.SudoNotAsking)
	if err := desk.ServiceShutdown(); err != nil {
		t.Fatal(err)
	}
	if len(desk.desktop.Sent) != 1 || desk.desktop.Sent[0].Body != "sudo is waiting for you to type the password on web-1." {
		t.Errorf("sent %+v, want the name of the host alone", desk.desktop.Sent)
	}
}

// Issue #21: this one asks for no password, and says what may have happened to it.
func TestAMisdirectedPasswordHasANoticeOfItsOwn(t *testing.T) {
	desk := newSudoDesk(t)
	id := desk.open(t)
	for _, prompt := range []session.SudoPrompt{
		{SessionID: id, State: session.SudoPasswordMisdirected, Notify: true}, {SessionID: "gone", State: session.SudoPasswordMisdirected, Notify: true},
	} {
		desk.notices.tell(prompt)
		desk.notices.wait()
	}
	sent := desk.desktop.Sent
	if len(sent) != 2 || sent[0].Body != "The sudo password may have gone to the shell on web-1. Look at the terminal." || sent[1].Body != misdirectedNoticeText {
		t.Errorf("sent %+v, want what happened, with the name of a saved host", sent)
	}
}

func TestARefusedPasswordWaitsForACorrection(t *testing.T) {
	desk := newSudoDesk(t)
	desk.save(t, "s3cret-old")
	id := desk.open(t)
	if report := desk.approved(t, id); report.ExitCode != 1 {
		t.Errorf("report = %+v, want sudo to refuse it", report)
	}
	login := ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: "deploy"}
	for limit := 0; !desk.passwords.wasRefused(desk.saved.ID) && limit < 5000; limit++ {
		time.Sleep(time.Millisecond)
	}
	if _, err := desk.passwords.SudoPassword(t.Context(), desk.saved.ID, login); !errors.Is(err, session.ErrSudoPasswordRefused) {
		t.Errorf("SudoPassword() error = %v, want ErrSudoPasswordRefused", err)
	}
	desk.save(t, "s3cret-sudo")
	if report := desk.approved(t, id); report.State != session.CommandCompleted || report.ExitCode != 0 {
		t.Errorf("report = %+v, want the corrected password to work", report)
	}
}

func TestTheSudoPasswordIsForTheLoginItWasSavedFor(t *testing.T) {
	desk := newSudoDesk(t)
	desk.save(t, "s3cret-old")
	details := desk.saved.Details
	details.User = "someone"
	if _, err := desk.hosts.UpdateHost(t.Context(), desk.saved.ID, details); err != nil {
		t.Fatal(err)
	}
	if left := desk.store.Values(); len(left) != 0 {
		t.Errorf("%d passwords are left in the keyring, want none", len(left))
	}
	// One for the new login, while a session of the old one is open.
	desk.save(t, "s3cret-new")
	old := ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: "deploy"}
	if password, err := desk.passwords.SudoPassword(t.Context(), desk.saved.ID, old); !errors.Is(err, host.ErrLoginChanged) || password != "" {
		t.Errorf("SudoPassword() error = %v, want ErrLoginChanged and no password", err)
	}
	if err := desk.hosts.DeleteHost(t.Context(), desk.saved.ID); err != nil || len(desk.store.Values()) != 0 {
		t.Errorf("DeleteHost() = %v with %d passwords left, want none", err, len(desk.store.Values()))
	}
}

func TestALockedKeyringIsReported(t *testing.T) {
	desk := newSudoDesk(t)
	desk.save(t, "s3cret-old")
	desk.store.FailWith(vault.ErrLocked)
	details := desk.saved.Details
	details.Port = 2222
	_, updating := desk.hosts.UpdateHost(t.Context(), desk.saved.ID, details)
	expectCode(t, updating, "credentials.not_forgotten")
	expectCode(t, desk.SaveSudoPassword(t.Context(), desk.saved.ID, "s3cret"), "credentials.keyring_locked")
	if saved, err := desk.HasSudoPassword(t.Context(), desk.saved.ID); saved || err != nil {
		t.Errorf("HasSudoPassword() = %t, %v; want the old one out of use", saved, err)
	}
	desk.store.FailWith(nil)
	if _, err := desk.hosts.UpdateHost(t.Context(), desk.saved.ID, details); err != nil || len(desk.store.Values()) != 0 {
		t.Errorf("UpdateHost() = %v with %d passwords left, want none", err, len(desk.store.Values()))
	}
}

func TestForgettingTheSudoPassword(t *testing.T) {
	desk := newSudoDesk(t)
	desk.save(t, "s3cret")
	for range 2 {
		if err := desk.ForgetSudoPassword(t.Context(), desk.saved.ID); err != nil {
			t.Errorf("ForgetSudoPassword() error = %v", err)
		}
	}
	if len(desk.store.Values()) != 0 {
		t.Error("the password is still in the keyring")
	}
}

// Anything after a line end would be typed as a command.
func TestAPasswordThatIsNotOneLineIsRefused(t *testing.T) {
	desk := newSudoDesk(t)
	for _, password := range []vault.Secret{"", "s3cret\n", "s3cret\rrm x", "s3cret\x03", "s3cret\x00", "s3cret\xff", "s3cret\u0085", vault.Secret(strings.Repeat("s3cret", 50))} {
		err := desk.SaveSudoPassword(t.Context(), desk.saved.ID, password)
		expectCode(t, err, "sudo.invalid_password")
		if err != nil && strings.Contains(err.Error(), secretMark) {
			t.Error("the error repeats the password")
		}
	}
	desk.save(t, "s3cret with spaces, 'quotes' and ã")
}

// FakeBrokenSecrets fails as a full disk does.
type FakeBrokenSecrets struct{}

var errDiskFull = errors.New("disk full")

func (FakeBrokenSecrets) Has(context.Context, host.ID, host.SecretKind) (bool, error) {
	return false, errDiskFull
}

func (FakeBrokenSecrets) Save(context.Context, host.ID, host.SecretKind, vault.Secret) error {
	return errDiskFull
}

func (FakeBrokenSecrets) Forget(context.Context, host.ID, host.SecretKind) error { return errDiskFull }

func (FakeBrokenSecrets) Read(context.Context, host.ID, host.SecretKind) (vault.Secret, error) {
	return "", errDiskFull
}

func TestAStorageFailureHasACode(t *testing.T) {
	broken := &SudoService{passwords: newSavedSudoPasswords(FakeBrokenSecrets{}, nil)}
	_, reading := broken.HasSudoPassword(context.Background(), "a")
	for _, err := range []error{reading, broken.SaveSudoPassword(context.Background(), "a", "x"), broken.ForgetSudoPassword(context.Background(), "a")} {
		expectCode(t, err, "sudo.storage")
	}
}

// The frontend can call every exported method of a bound service.
func TestNoMethodOfTheSudoServiceReturnsASecret(t *testing.T) {
	bound := reflect.TypeFor[*SudoService]()
	for index := range bound.NumMethod() {
		method := bound.Method(index)
		for result := range method.Type.NumOut() {
			if out := method.Type.Out(result); out == reflect.TypeFor[vault.Secret]() || out == reflect.TypeFor[string]() {
				t.Errorf("%s returns %s", method.Name, out)
			}
		}
	}
}

// agentGates is where a missing gate would go unnoticed. The sudo gate takes the
// decision of the policy back, so nothing may act on that decision in between.
func TestTheSudoGateComesRightAfterThePolicy(t *testing.T) {
	names := []string{}
	for _, gate := range agentGates(dependencies{}) {
		names = append(names, fmt.Sprintf("%T", gate))
	}
	if got := strings.Join(names[len(names)-6:], " "); got != "mcp.policyGate mcp.sudoGate *mcp.transferGate mcp.inputGate mcp.databaseGate mcp.approvalGate" {
		t.Errorf("the last gates are %s", got)
	}
}
