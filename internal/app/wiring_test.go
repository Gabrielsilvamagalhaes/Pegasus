package app

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// FakeHostSources logs in everywhere with one password.
type FakeHostSources struct{}

func (FakeHostSources) SourceOf(host.Host, session.Opener) session.HostSource {
	return FakeHostSource{}
}

// FakeHostSource is what FakeHostSources logs in with.
type FakeHostSource struct{}

func (FakeHostSource) Credential(context.Context, session.CredentialRequest) (ssh.Credential, error) {
	return ssh.Password("x"), nil
}

func (FakeHostSource) Accepted(context.Context) {}

// composedBridge is the bridge as the application composes it, over a server
// that is not there, and a session of an agent on it.
func composedBridge(t *testing.T, emit func(string, ...any) bool) (dependencies, approval.Request) {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"),
		host.Migrations(), audit.Migrations(), mcp.Migrations(), approval.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	deps := dependencies{
		hosts: host.NewRepository(database), journal: audit.NewRepository(database),
		registry: session.NewRegistry(&sessiontest.FakeIntegratedServer{}, sessiontest.NewFakeObserver()),
		notifier: NewDesktopNotifier(&FakeNotificationSender{}),
	}
	t.Cleanup(deps.registry.Sessions().CloseAll)
	deps.hostSessions = session.NewHostSessions(deps.hosts, deps.registry, FakeHostSources{}).WithShellIntegration(deps.hosts)
	deps.agentSessions = session.NewAgentSessions(deps.hosts, deps.hostSessions, deps.registry)
	deps.agentsMD = agentsmd.NewStore(t.TempDir(), deps.hosts)
	composeAgentBridge(&deps, database, emit, &windowFocus{})
	t.Cleanup(func() {
		_ = NewApprovalService(deps.approvals, deps.approvalTimeout, deps.approvalNotices).ServiceShutdown()
	})
	saved, err := deps.hosts.Create(t.Context(), host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"})
	if err != nil || deps.hosts.SetAgentAllowed(t.Context(), saved.ID, true) != nil {
		t.Fatalf("the host was not saved: %v", err)
	}
	deps.agentSessions.Connect("agent")
	id, err := deps.agentSessions.Open(t.Context(), "agent", saved.ID)
	if err != nil {
		t.Fatal(err)
	}
	return deps, approval.Request{Kind: approval.CommandKind, SessionID: id, HostID: saved.ID, Text: "make"}
}

func TestTheApplicationKeepsAnswersAndFollowsTakeovers(t *testing.T) {
	events := newFakeApprovalScreen()
	deps, request := composedBridge(t, events.emit)
	decisions := make(chan approval.Decision, 1)
	go func() {
		decision, _ := deps.approvals.Ask(t.Context(), request)
		decisions <- decision
	}()
	if asked := <-events.Asked; asked.NoAlways != nil {
		t.Errorf("always allow is not offered for a command: %v", asked.NoAlways)
	}
	if err := deps.registry.Sessions().Write(request.SessionID, []byte("k")); err != nil {
		t.Fatal(err)
	}
	select {
	case decision := <-decisions:
		if decision.Verdict != approval.Withdrawn {
			t.Errorf("verdict = %q, want %q", decision.Verdict, approval.Withdrawn)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request outlived a takeover")
	}
	if deps.approvalTimeout.Minutes() != 5 || deps.approvalNotices == nil {
		t.Error("the timeout or the notifications are not composed")
	}
}

func TestBoundServicesHaveDistinctInstances(t *testing.T) {
	seen := map[any]bool{}
	for _, service := range boundServices(dependencies{}) {
		if service.Instance() == nil || seen[service.Instance()] {
			t.Errorf("service %T is nil or bound twice", service.Instance())
		}
		seen[service.Instance()] = true
	}
	if len(seen) == 0 {
		t.Error("boundServices() is empty, want at least the terminal service")
	}
}

// Wails stops the last one first. The others wait for their notification on its way,
// and the one of a desktop that hangs ends with the notifier alone (issue #20).
func TestTheNotifierIsStoppedBeforeWhoeverWaitsForIt(t *testing.T) {
	services := boundServices(dependencies{})
	if last := services[len(services)-1].Instance(); reflect.TypeOf(last) != reflect.TypeFor[*DesktopNotifier]() {
		t.Errorf("the last service is %T, want the notifier", last)
	}
}

func TestTerminalServiceIsStoppedByWails(t *testing.T) {
	var service any = NewTerminalService(nil, nil)
	if _, ok := service.(application.ServiceShutdown); !ok {
		t.Error("TerminalService does not implement application.ServiceShutdown")
	}
}
