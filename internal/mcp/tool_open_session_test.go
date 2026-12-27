package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

const typedPassword vault.Secret = "typed-s3cret"

// FakeShellServer gives every connection a shell of its own, or fails with Err.
type FakeShellServer struct {
	Err     error
	Dialled int
}

func (f *FakeShellServer) Dial(context.Context, ssh.Target, ssh.Credential) (ssh.Connection, error) {
	f.Dialled++
	if f.Err != nil {
		return nil, f.Err
	}
	return &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}, nil
}

// FakeEmptyVault has no saved credential, so the user is always asked.
type FakeEmptyVault struct{}

func (FakeEmptyVault) Read(context.Context, host.ID, host.SecretKind) (vault.Secret, error) {
	return "", vault.ErrNotFound
}

func (FakeEmptyVault) Save(context.Context, host.ID, host.SecretKind, vault.Secret) error {
	return vault.ErrUnavailable
}

// FakeCredentialPrompter publishes every question on Asked and then waits for
// the test to send its outcome: nil types typedPassword.
type FakeCredentialPrompter struct {
	Asked    chan session.CredentialQuestion
	Outcomes chan error
}

func (f *FakeCredentialPrompter) AskCredential(
	ctx context.Context, question session.CredentialQuestion,
) (session.CredentialAnswer, error) {
	f.Asked <- question
	select {
	case err := <-f.Outcomes:
		return session.CredentialAnswer{Secret: typedPassword}, err
	case <-ctx.Done():
		return session.CredentialAnswer{}, ctx.Err()
	}
}

func (f *FakeCredentialPrompter) CredentialNotSaved(session.CredentialQuestion, error) {}

// agentDesk is the application as an agent reaches it, over fakes of the SSH
// server, the keyring and the user.
type agentDesk struct {
	runningServer
	hosts     *host.Repository
	ssh       *FakeShellServer
	user      *FakeCredentialPrompter
	registry  *session.Registry
	sessions  *session.AgentSessions
	observer  *FakeClientObserver
	closedTab []session.ID
}

func newAgentDesk(t *testing.T) *agentDesk {
	t.Helper()
	desk := &agentDesk{
		hosts: openHosts(t), ssh: &FakeShellServer{}, observer: newFakeClientObserver(),
		user: &FakeCredentialPrompter{Asked: make(chan session.CredentialQuestion, 9), Outcomes: make(chan error, 9)},
	}
	desk.registry = session.NewRegistry(desk.ssh, sessiontest.NewFakeObserver())
	t.Cleanup(desk.registry.Sessions().CloseAll)
	sources := session.NewHostPasswords(FakeEmptyVault{}, desk.user)
	desk.sessions = session.NewAgentSessions(desk.hosts, session.NewHostSessions(desk.hosts, desk.registry, sources), desk.registry)
	desk.sessions.OnClosed(func(closed session.ClosedByAgent) { desk.closedTab = append(desk.closedTab, closed.SessionID) })
	desk.runningServer = serve(t, Setup{
		Tools: []Tool{
			NewOpenSessionTool(desk.sessions), NewListSessionsTool(desk.sessions), NewCloseSessionTool(desk.sessions),
		},
		Observers: []ClientObserver{NewSessionReleaser(desk.sessions), desk.observer},
	})
	return desk
}

func (d *agentDesk) enabledHost(t *testing.T, name string) host.Host {
	t.Helper()
	saved := saveHost(t, d.hosts, name)
	setAgentAllowed(t, d.hosts, saved.ID, true)
	return saved
}

// call runs a tool and checks that its result holds nothing the agent must not
// know: the password, the address and the login user.
func call(t *testing.T, agent *mcpsdk.ClientSession, tool ToolName, input any) *mcpsdk.CallToolResult {
	t.Helper()
	result, err := agent.CallTool(context.Background(), &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
	if err != nil {
		t.Fatalf("CallTool(%s) error = %v", tool, err)
	}
	for _, private := range []string{string(typedPassword), "203.0.113.7", "deploy"} {
		if strings.Contains(received(t, result), private) {
			t.Errorf("%s told the agent something private: %s", tool, received(t, result))
		}
	}
	return result
}

// answered decodes the output of a call that has to succeed.
func answered[Out ToolOutput](t *testing.T, result *mcpsdk.CallToolResult) Out {
	t.Helper()
	var answer struct {
		IsError           bool `json:"isError"`
		StructuredContent Out  `json:"structuredContent"`
	}
	text := received(t, result)
	if err := json.Unmarshal([]byte(text), &answer); err != nil || answer.IsError {
		t.Fatalf("result = %s (%v), want a success", text, err)
	}
	return answer.StructuredContent
}

func expectRefusal(t *testing.T, result *mcpsdk.CallToolResult, want string) {
	t.Helper()
	text, ok := result.Content[0].(*mcpsdk.TextContent)
	if !result.IsError || !ok || len(result.Content) != 1 || text.Text != want {
		t.Errorf("result = %s, want only the error %q", received(t, result), want)
	}
}

// open has the user type the password that no host has saved.
func (d *agentDesk) open(t *testing.T, agent *mcpsdk.ClientSession, id host.ID) session.ID {
	t.Helper()
	d.user.Outcomes <- nil
	opened := answered[OpenSessionOutput](t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: id}))
	receive(t, d.user.Asked)
	return opened.SessionID
}

func TestOpenSessionWaitsForTheUserAndOpensAnAgentTab(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := agent.CallTool(context.Background(), &mcpsdk.CallToolParams{
			Name: string(OpenSessionName), Arguments: OpenSessionInput{HostID: enabled.ID},
		})
		results <- result
	}()
	if asked := receive(t, desk.user.Asked); asked.Opener != session.OpenerAgent || asked.HostID != enabled.ID {
		t.Errorf("the user was asked %+v, want a question of the agent about the host", asked)
	}
	if len(results) != 0 || len(desk.registry.List()) != 0 {
		t.Error("a session opened before the user answered")
	}
	desk.user.Outcomes <- nil
	result := receive(t, results)
	entries := desk.registry.List()
	if len(entries) != 1 || entries[0].Opener != session.OpenerAgent || entries[0].HostID != enabled.ID {
		t.Fatalf("registered %+v, want one session of the agent on the host", entries)
	}
	want := fmt.Sprintf(`"structuredContent":{"session_id":%q}`, entries[0].SessionID)
	if text := received(t, result); !strings.Contains(text, want) || strings.Contains(text, string(typedPassword)) {
		t.Errorf("open_session = %s, want only %s", text, want)
	}
}

func TestAHostThatIsOffAndOneThatDoesNotExistLookTheSame(t *testing.T) {
	desk := newAgentDesk(t)
	off, switched := saveHost(t, desk.hosts, "off"), desk.enabledHost(t, "switched")
	setAgentAllowed(t, desk.hosts, switched.ID, false)
	agent := desk.connect(t)
	for _, id := range []host.ID{off.ID, switched.ID, "no-such-host", ""} {
		expectRefusal(t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: id}), hostNotEnabledText)
	}
	if desk.ssh.Dialled+len(desk.user.Asked)+len(desk.registry.List()) != 0 {
		t.Error("a refused host was contacted, asked about or opened")
	}
}

func TestOpenSessionExplainsAFailureWithoutItsDetails(t *testing.T) {
	const detail = `203.0.113.7:2222 presented "SHA256:abc"`
	cases := map[string]struct {
		answer, connection error
		want               string
	}{
		"no credential":      {session.ErrCredentialNotGiven, nil, credentialNotGivenText},
		"host key declined":  {nil, ssh.ErrHostKeyDeclined, hostKeyDeclinedText},
		"host key not asked": {nil, ssh.ErrHostKeyUnanswered, hostKeyUnansweredText},
		"host key changed":   {nil, ssh.ErrHostKeyMismatch, hostNotConnectedText},
		"unreachable":        {nil, ssh.ErrUnreachable, hostNotConnectedText},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			desk := newAgentDesk(t)
			enabled := desk.enabledHost(t, "web-1")
			if tc.connection != nil {
				desk.ssh.Err = fmt.Errorf("log in: %w: %s", tc.connection, detail)
			}
			desk.user.Outcomes <- tc.answer
			result := call(t, desk.connect(t), OpenSessionName, OpenSessionInput{HostID: enabled.ID})
			expectRefusal(t, result, tc.want)
			if len(desk.registry.List()) != 0 {
				t.Error("a session was registered in spite of the failure")
			}
		})
	}
}

// FakeBrokenOpener fails for a reason that is not about the host or the user.
type FakeBrokenOpener struct{}

func (FakeBrokenOpener) Open(context.Context, session.OwnerID, host.ID) (session.ID, error) {
	return "", errors.New("open /home/someone/pegasus.db: disk full")
}

func TestOpenSessionHidesAnInternalFailure(t *testing.T) {
	agent := serve(t, Setup{Tools: []Tool{NewOpenSessionTool(FakeBrokenOpener{})}}).connect(t)
	result := call(t, agent, OpenSessionName, OpenSessionInput{HostID: "a"})
	expectRefusal(t, result, InternalErrorText)
}

func TestADisconnectedAgentLeavesItsTabsOpen(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	client := receive(t, desk.observer.Connected)
	opened := desk.open(t, agent, enabled.ID)
	_ = agent.Close()
	receive(t, desk.observer.Disconnected)
	if len(desk.registry.List()) != 1 || len(desk.closedTab) != 0 {
		t.Error("the tab did not stay open")
	}
	if _, err := desk.sessions.Find(session.OwnerID(client), opened); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() error = %v, want the ownership to be released", err)
	}
}
