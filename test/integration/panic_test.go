//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// panicDesk is commandDesk with the panic gate in front of the approval, as in
// the application, and commands that outlast the test.
type panicDesk struct {
	commandDesk
	registry *session.Registry
	gate     *mcp.PanicGate
	// reopen reads the block as a restarted application would.
	reopen func() *mcp.PanicGate
}

// silentUser never answers the question about a host key, and tells when the
// question was taken away.
type silentUser struct{ asked, withdrawn chan struct{} }

func (s silentUser) ConfirmHostKey(ctx context.Context, _ ssh.Endpoint, _ ssh.HostKey) (bool, error) {
	s.asked <- struct{}{}
	<-ctx.Done()
	s.withdrawn <- struct{}{}
	return false, ctx.Err()
}

// newPanicDesk trusts every host key, unless confirmer is there to be asked.
func newPanicDesk(t *testing.T, server *Server, confirmer ...ssh.HostKeyConfirmer) *panicDesk {
	t.Helper()
	path := filepath.Join(t.TempDir(), "pegasus.db")
	openDatabase := func() *sqlitedb.Database {
		database := sqlitedb.New(path, host.Migrations(), ssh.Migrations(), mcp.Migrations())
		t.Cleanup(func() { _ = database.Close() })
		return database
	}
	database := openDatabase()
	desk := &panicDesk{commandDesk: commandDesk{server: server, hosts: host.NewRepository(database)}}
	desk.observer = sessiontest.NewFakeObserver()
	var verifier ssh.HostKeyVerifier = ssh.AcceptAnyHostKey{}
	if len(confirmer) > 0 {
		verifier = ssh.NewTrustOnFirstUse(ssh.NewKnownHostStore(database), confirmer[0])
	}
	desk.registry = session.NewRegistry(ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier), desk.observer)
	desk.sessions = desk.registry.Sessions().WithCommandLimits(session.CommandLimits{Run: time.Minute})
	t.Cleanup(desk.sessions.CloseAll)
	approvals := approval.NewQueue()
	approvals.OnAsked(func(pending approval.Pending) {
		_ = approvals.Answer(pending.ID, approval.Decision{Verdict: approval.Approved})
	})
	desk.gate = mcp.NewPanicGate(t.Context(), mcp.NewAgentBlockStore(database), approvals)
	t.Cleanup(desk.gate.Close)
	desk.reopen = func() *mcp.PanicGate {
		return mcp.NewPanicGate(t.Context(), mcp.NewAgentBlockStore(openDatabase()), approvals)
	}
	desk.connect(t, database, approvals)
	return desk
}

func (d *panicDesk) connect(t *testing.T, database *sqlitedb.Database, approvals *approval.Queue) {
	t.Helper()
	secrets := vault.NewHostSecrets(host.NewSecretRefs(database), vaulttest.NewFakeSecretStore())
	typist := &typingUser{password: vault.Secret(TestPassword)}
	hostSessions := session.NewHostSessions(d.hosts, d.registry, session.NewHostPasswords(secrets, typist)).
		WithShellIntegration(d.hosts)
	sessions := session.NewAgentSessions(d.hosts, hostSessions, d.registry)
	d.agents = sessions
	d.agent = connectAgent(t, sessions, mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewOpenSessionTool(sessions), mcp.NewRunCommandTool(sessions), mcp.NewRunCommandOutputTool(sessions),
		},
		Gates: []mcp.Gate{d.gate, mcp.NewControlGate(sessions), mcp.NewApprovalGate(sessions, approvals)},
	})
}

// openUserShell opens a tab of the user on the same server.
func (d *panicDesk) openUserShell(t *testing.T) session.ID {
	t.Helper()
	source := &sessiontest.FakeCredentialSource{Credentials: []ssh.Credential{TestPassword}}
	id, err := d.registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target: d.server.Target(PasswordUser), Credentials: source, Size: ssh.WindowSize{Columns: 80, Rows: 24},
	})
	check(t, err)
	return id
}

// startCommand leaves run_command in progress and returns once it printed.
func (d *panicDesk) startCommand(t *testing.T, command, printed string) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(context.WithoutCancel(t.Context()), &mcpsdk.CallToolParams{
			Name: string(mcp.RunCommandName), Arguments: mcp.RunCommandInput{SessionID: d.id, Command: command},
		})
		results <- result
	}()
	d.awaitOutput(t, printed)
	return results
}

func (d *panicDesk) awaitOutput(t *testing.T, printed string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	check(t, WaitFor(ctx, printed, func(context.Context) error {
		if !strings.Contains(d.observer.Output(), printed) {
			return errors.New("not printed yet")
		}
		return nil
	}))
}

func (d *panicDesk) expectBlocked(t *testing.T, tool mcp.ToolName, input any) {
	t.Helper()
	if failure := d.call(t, tool, input, &struct{}{}); failure != mcp.AgentBlockedText {
		t.Errorf("%s answered %q, want the agent blocked", tool, failure)
	}
}

func TestPanicStopsTheAgentUntilTheUserAllowsIt(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newPanicDesk(t, server)
		host := desk.save(t, user)
		desk.open(t, host)
		userShell := desk.openUserShell(t)
		check(t, desk.sessions.Write(userShell, []byte("sleep 4; echo user-$((40+2))\r")))
		results := desk.startCommand(t, "echo agent-$((1+1)); sleep 40; echo never-$((2+2))", "agent-2")

		check(t, desk.gate.Block(t.Context()))
		select {
		case result := <-results:
			if text := result.Content[0].(*mcpsdk.TextContent).Text; !result.IsError || text != mcp.AgentBlockedText {
				t.Errorf("the running call answered %q, want the agent blocked", text)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("the running call did not return at the press")
		}
		desk.expectBlocked(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "touch /tmp/after-panic"})
		desk.expectBlocked(t, mcp.RunCommandOutputName, mcp.ReadCommandInput{SessionID: desk.id})
		desk.expectBlocked(t, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: host})

		if sent, err := desk.registry.InterruptAgentSessions(); sent != 1 || err != nil {
			t.Fatalf("InterruptAgentSessions() = %d, %v; want the tab of the agent only", sent, err)
		}
		desk.awaitOutput(t, "user-42")
		if !desk.reopen().Status().Blocked {
			t.Error("a restart lifted the block")
		}

		check(t, desk.gate.Unblock(t.Context()))
		// The Ctrl+C was the user's, so the tab is too until they hand it back.
		if output := desk.run(t, "touch /tmp/after-panic"); output.Status != mcp.StatusUserInControl {
			t.Errorf("run_command = %+v after the Ctrl+C, want the user in control", output)
		}
		desk.handBack(t)
		desk.expectRun(t, "test -e /tmp/after-panic || echo untouched", "untouched", 0)
		if strings.Contains(desk.observer.Output(), "never-4") {
			t.Error("Ctrl+C did not stop the command of the agent")
		}
		if desk.reopen().Status().Blocked {
			t.Error("the block came back after the user lifted it")
		}
	})
}

func TestPanicTakesTheHostKeyQuestionOfTheAgentAway(t *testing.T) {
	server := Start(t.Context(), t)
	user := silentUser{asked: make(chan struct{}, 1), withdrawn: make(chan struct{}, 1)}
	desk := newPanicDesk(t, server, user)
	input := mcp.OpenSessionInput{HostID: desk.save(t, PasswordUser)}
	answered := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := desk.agent.CallTool(context.WithoutCancel(t.Context()),
			&mcpsdk.CallToolParams{Name: string(mcp.OpenSessionName), Arguments: input})
		answered <- result
	}()
	receiveWithin(t, user.asked)
	check(t, desk.gate.Block(t.Context()))
	receiveWithin(t, user.withdrawn)
	result := receiveWithin(t, answered)
	if text := result.Content[0].(*mcpsdk.TextContent).Text; text != mcp.AgentBlockedText {
		t.Errorf("open_session answered %q, want the agent blocked", text)
	}
	if open := desk.registry.List(); len(open) != 0 {
		t.Errorf("sessions = %+v, want none", open)
	}
}

func receiveWithin[T any](t *testing.T, from <-chan T) T {
	t.Helper()
	select {
	case value := <-from:
		return value
	case <-time.After(waitLimit):
		t.Fatal("nothing arrived in time")
		return *new(T)
	}
}
