//go:build integration

package integration

import (
	"context"
	"net"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// newAuditedDesk is newCommandDesk with the audit gate and a database at path.
func newAuditedDesk(t *testing.T, server *Server, path string) *commandDesk {
	t.Helper()
	database := sqlitedb.New(path, host.Migrations(), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk := &commandDesk{server: server, hosts: host.NewRepository(database), verdict: approval.Approved}
	desk.observer = sessiontest.NewFakeObserver()
	registry := session.NewRegistry(ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{}), desk.observer)
	desk.sessions = registry.Sessions().WithCommandLimits(session.CommandLimits{Run: runLimit})
	t.Cleanup(desk.sessions.CloseAll)
	secrets := vault.NewHostSecrets(host.NewSecretRefs(database), vaulttest.NewFakeSecretStore())
	passwords := session.NewHostPasswords(secrets, &typingUser{password: vault.Secret(TestPassword)})
	hostSessions := session.NewHostSessions(desk.hosts, registry, passwords).WithShellIntegration(desk.hosts)
	sessions := session.NewAgentSessions(desk.hosts, hostSessions, registry)
	desk.agent = connectAgent(t, sessions, mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewOpenSessionTool(sessions), mcp.NewRunCommandTool(sessions), mcp.NewRunCommandOutputTool(sessions),
		},
		Gates: []mcp.Gate{
			mcp.NewAuditGate(audit.NewRepository(database), registry, sessions),
			mcp.NewApprovalGate(sessions, answeringQueue(t, desk)),
		},
	})
	return desk
}

// answeringQueue answers every request with the verdict of the desk.
func answeringQueue(t *testing.T, desk *commandDesk) *approval.Queue {
	approvals := approval.NewQueue()
	approvals.OnAsked(func(pending approval.Pending) {
		if err := approvals.Answer(pending.ID, approval.Decision{Verdict: desk.verdict}); err != nil {
			t.Error(err)
		}
	})
	return approvals
}

func TestAuditKeepsWhatTheAgentRanAcrossARestart(t *testing.T) {
	server := Start(t.Context(), t)
	path := filepath.Join(t.TempDir(), "pegasus.db")
	desk := newAuditedDesk(t, server, path)
	id := desk.save(t, PasswordUser)
	desk.open(t, id)
	desk.expectRun(t, "echo output-stays-out; (exit 3)", "output-stays-out", 3)
	desk.verdict = approval.Denied
	desk.run(t, "touch denied")
	check(t, desk.hosts.Delete(context.Background(), id))

	database := sqlitedb.New(path, host.Migrations(), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	page, err := audit.NewRepository(database).List(t.Context(), audit.Query{HostID: id})
	check(t, err)
	if len(page.Entries) != 2 {
		t.Fatalf("entries = %+v, want 2", page.Entries)
	}
	slices.Reverse(page.Entries)
	ran, denied := page.Entries[0], page.Entries[1]
	if ran.Command != "echo output-stays-out; (exit 3)" || ran.HostName != "web-1" || ran.Decision != "approved" ||
		ran.Outcome != audit.OutcomeCompleted || ran.ExitCode == nil || *ran.ExitCode != 3 {
		t.Errorf("entry of the run command = %+v", ran)
	}
	if denied.Decision != "denied" || denied.Outcome != audit.OutcomeNotRun || denied.ExitCode != nil {
		t.Errorf("entry of the denied command = %+v", denied)
	}
}
