//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// typingUser is a CredentialPrompter that always types password, or gives up
// when it is empty.
type typingUser struct {
	password vault.Secret
	asked    []session.CredentialQuestion
}

func (u *typingUser) AskCredential(
	_ context.Context, question session.CredentialQuestion,
) (session.CredentialAnswer, error) {
	u.asked = append(u.asked, question)
	if u.password == "" {
		return session.CredentialAnswer{}, session.ErrCredentialNotGiven
	}
	return session.CredentialAnswer{Secret: u.password}, nil
}

func (u *typingUser) CredentialNotSaved(session.CredentialQuestion, error) {}

// interruptingUser is a scriptedUser during whose answer something else happens.
type interruptingUser struct {
	scriptedUser
	whenAsked func()
}

func (u *interruptingUser) ConfirmHostKey(ctx context.Context, endpoint ssh.Endpoint, key ssh.HostKey) (bool, error) {
	if u.whenAsked != nil {
		u.whenAsked()
	}
	return u.scriptedUser.ConfirmHostKey(ctx, endpoint, key)
}

// agentDesk is the application without its window, as an agent reaches it.
type agentDesk struct {
	openedShell
	hosts    *host.Repository
	secrets  *vault.HostSecrets
	keys     *interruptingUser
	typist   *typingUser
	registry *session.Registry
	agent    *mcpsdk.ClientSession
	agents   *session.AgentSessions
}

func newAgentDesk(t *testing.T) *agentDesk {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations(), ssh.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk := &agentDesk{
		hosts:   host.NewRepository(database),
		secrets: vault.NewHostSecrets(host.NewSecretRefs(database), vaulttest.NewFakeSecretStore()),
		keys:    &interruptingUser{scriptedUser: scriptedUser{trusts: true}},
		typist:  &typingUser{},
	}
	desk.observer = sessiontest.NewFakeObserver()
	verifier := ssh.NewTrustOnFirstUse(ssh.NewKnownHostStore(database), desk.keys)
	desk.registry = session.NewRegistry(ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, verifier), desk.observer)
	desk.sessions = desk.registry.Sessions()
	t.Cleanup(desk.sessions.CloseAll)
	hostSessions := session.NewHostSessions(desk.hosts, desk.registry, session.NewHostPasswords(desk.secrets, desk.typist))
	agentSessions := session.NewAgentSessions(desk.hosts, hostSessions, desk.registry)
	desk.agents = agentSessions
	desk.agent = connectAgent(t, agentSessions, mcp.Setup{Tools: []mcp.Tool{
		mcp.NewOpenSessionTool(agentSessions), mcp.NewListSessionsTool(agentSessions), mcp.NewCloseSessionTool(agentSessions),
	}})
	return desk
}

// arrivals has the ID of every client that connected, as the user chooses it.
type arrivals chan mcp.ClientID

func (a arrivals) ClientConnected(client mcp.ClientID) { a <- client }

func (arrivals) ClientDisconnected(mcp.ClientID) {}

// connectAgent serves setup on a socket of its own and connects one MCP client, which
// can own sessions.
func connectAgent(t *testing.T, sessions *session.AgentSessions, setup mcp.Setup) *mcpsdk.ClientSession {
	t.Helper()
	setup.Observers = append([]mcp.ClientObserver{mcp.NewSessionReleaser(sessions)}, setup.Observers...)
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	ctx, stop := context.WithCancel(context.Background())
	listener, err := agentsocket.Listen(ctx, socket)
	if err != nil {
		stop()
		t.Fatal(err)
	}
	served := make(chan error, 1)
	go func() { served <- mcp.NewServer(setup).Serve(ctx, listener) }()
	t.Cleanup(func() {
		stop()
		if err := <-served; err != nil {
			t.Errorf("Serve() error = %v", err)
		}
	})
	connection, err := agentsocket.Dial(ctx, socket)
	check(t, err)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	agent, err := client.Connect(ctx, &mcpsdk.IOTransport{Reader: connection, Writer: connection}, nil)
	check(t, err)
	t.Cleanup(func() { _ = agent.Close() })
	return agent
}

func (d *agentDesk) saveHost(t *testing.T, server *Server, allowed bool, password vault.Secret) host.ID {
	t.Helper()
	target := server.Target(PasswordUser)
	saved, err := d.hosts.Create(t.Context(), host.Details{
		Name: "web-1", Address: target.Endpoint.Address, Port: target.Endpoint.Port, User: target.User,
	})
	check(t, err)
	check(t, d.hosts.SetAgentAllowed(t.Context(), saved.ID, allowed))
	if password != "" {
		check(t, d.secrets.Save(t.Context(), saved.ID, host.PasswordSecret, password))
	}
	return saved.ID
}

// call returns the whole result as text, after checking that no credential,
// login user or fingerprint is in it.
func (d *agentDesk) call(t *testing.T, server *Server, tool mcp.ToolName, input any) (text string, failed bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	result, err := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
	check(t, err)
	encoded, err := json.Marshal(result)
	check(t, err)
	for _, private := range []string{string(TestPassword), PasswordUser, server.HostKey.Fingerprint} {
		if strings.Contains(string(encoded), private) {
			t.Errorf("%s told the agent %q", tool, private)
		}
	}
	return string(encoded), result.IsError
}

// open expects open_session to succeed and to have opened the only session.
func (d *agentDesk) open(t *testing.T, server *Server, id host.ID) {
	t.Helper()
	text, failed := d.call(t, server, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: id})
	entries := d.registry.List()
	if failed || len(entries) != 1 || !strings.Contains(text, string(entries[0].SessionID)) {
		t.Fatalf("open_session = %s with %d sessions, want the ID of the only one", text, len(entries))
	}
	if entries[0].Opener != session.OpenerAgent {
		t.Errorf("opener = %q, want the agent", entries[0].Opener)
	}
	d.id = entries[0].SessionID
}

func (d *agentDesk) expectListed(t *testing.T, server *Server, control session.Controller) {
	t.Helper()
	listed, _ := d.call(t, server, mcp.ListSessionsName, mcp.ListSessionsInput{})
	if !strings.Contains(listed, string(d.id)) || !strings.Contains(listed, fmt.Sprintf(`"control":%q`, control)) {
		t.Errorf("list_sessions = %s, want the session under control of the %s", listed, control)
	}
}

func TestAgentSessionOpensWithTheSavedPasswordAndCloses(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newAgentDesk(t)
	desk.open(t, server, desk.saveHost(t, server, true, vault.Secret(TestPassword)))
	if len(desk.keys.asked) != 1 || !strings.HasSuffix(desk.keys.asked[0], server.HostKey.Fingerprint) {
		t.Errorf("asked about the host keys %q, want only %s", desk.keys.asked, server.HostKey.Fingerprint)
	}
	if len(desk.typist.asked) != 0 {
		t.Error("the user was asked for a password that is saved")
	}
	desk.expectListed(t, server, session.ControllerAgent)
	desk.enter(t, "echo $((6*7))-$(whoami)")
	desk.expect(t, "42-"+PasswordUser)
	desk.expectListed(t, server, session.ControllerUser)
	text, failed := desk.call(t, server, mcp.CloseSessionName, mcp.CloseSessionInput{SessionID: desk.id})
	if !failed || !strings.Contains(text, "the user is in control") || len(desk.registry.List()) != 1 {
		t.Errorf("close_session under the user = %s, want it refused", text)
	}
	check(t, desk.agents.HandBack(desk.id))
	if text, failed := desk.call(t, server, mcp.CloseSessionName, mcp.CloseSessionInput{SessionID: desk.id}); failed {
		t.Errorf("close_session = %s", text)
	}
	desk.expectEnd(t, session.EndClosed)
}

func TestAgentSessionAsksTheUserForAMissingPassword(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newAgentDesk(t)
	desk.typist.password = vault.Secret(TestPassword)
	desk.open(t, server, desk.saveHost(t, server, true, ""))
	if len(desk.typist.asked) != 1 || desk.typist.asked[0].Opener != session.OpenerAgent {
		t.Errorf("questions = %+v, want one marked as the agent's", desk.typist.asked)
	}
}

func TestAgentSessionLeavesAHostAloneAfterARefusedLogin(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newAgentDesk(t)
	id := desk.saveHost(t, server, true, "stale")
	for range 3 {
		if text, failed := desk.call(t, server, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: id}); !failed {
			t.Errorf("open_session with a stale password = %s, want an error", text)
		}
	}
	if len(desk.typist.asked) != 1 {
		t.Errorf("%d logins were refused and asked about, want only the first", len(desk.typist.asked))
	}
}

func TestAgentSessionDisabledDuringTheHostKeyQuestionShowsNothing(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newAgentDesk(t)
	id := desk.saveHost(t, server, true, vault.Secret(TestPassword))
	shown := 0
	desk.registry.OnOpened(func(session.Entry) { shown++ })
	desk.keys.whenAsked = func() {
		if err := desk.hosts.SetAgentAllowed(context.Background(), id, false); err != nil {
			t.Error(err)
		}
	}
	text, failed := desk.call(t, server, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: id})
	if !failed || !strings.Contains(text, "not enabled for the agent") {
		t.Errorf("open_session = %s, want the host to be refused", text)
	}
	if shown != 0 || len(desk.registry.List()) != 0 {
		t.Errorf("%d tabs were shown and %d sessions live, want none", shown, len(desk.registry.List()))
	}
}

func TestAgentSessionNeedsAnEnabledHostAndATrustedKey(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newAgentDesk(t)
	id := desk.saveHost(t, server, false, vault.Secret(TestPassword))
	open := func(want string) {
		t.Helper()
		text, failed := desk.call(t, server, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: id})
		if !failed || !strings.Contains(text, want) || len(desk.observer.Opened()) != 0 {
			t.Errorf("open_session = %s with %d sessions, want %q and none", text, len(desk.observer.Opened()), want)
		}
	}
	open("not enabled for the agent")
	if len(desk.keys.asked)+len(desk.typist.asked) != 0 {
		t.Error("the user was asked about a host that is not enabled")
	}
	check(t, desk.hosts.SetAgentAllowed(t.Context(), id, true))
	desk.keys.trusts = false
	open("did not trust the host key")
}
