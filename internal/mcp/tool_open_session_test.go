package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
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
	Err error
	// DuringDial runs while the connection is made, as the user acts while the
	// question about a host key is open.
	DuringDial func()
	Dialled    int
	Shells     []*sshtest.FakeShell
}

func (f *FakeShellServer) Dial(context.Context, ssh.Target, ssh.Credential) (ssh.Connection, error) {
	f.Dialled++
	if f.DuringDial != nil {
		f.DuringDial()
	}
	if f.Err != nil {
		return nil, f.Err
	}
	shell := sshtest.NewFakeShell()
	f.Shells = append(f.Shells, shell)
	return &sshtest.FakeConnection{Shell: shell}, nil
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
	select {
	case f.Asked <- question:
	case <-ctx.Done():
		return session.CredentialAnswer{}, ctx.Err()
	}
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
	// tabs counts the sessions the screen was told of.
	tabs atomic.Int64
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
	desk.registry.OnOpened(func(session.Entry) { desk.tabs.Add(1) })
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

// startOpening leaves a call of open_session in progress, until the test ends.
func startOpening(t *testing.T, agent *mcpsdk.ClientSession, id host.ID) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := agent.CallTool(ctx, &mcpsdk.CallToolParams{
			Name: string(OpenSessionName), Arguments: OpenSessionInput{HostID: id},
		})
		results <- result
	}()
	return results
}

func TestOpenSessionWaitsForTheUserAndOpensAnAgentTab(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	results := startOpening(t, agent, enabled.ID)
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

func (FakeBrokenOpener) Find(context.Context, session.OwnerID, session.ID) (session.AgentSession, error) {
	return session.AgentSession{}, session.ErrUnknownSession
}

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
	if _, err := desk.sessions.Find(context.Background(), session.OwnerID(client), opened); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() error = %v, want the ownership to be released", err)
	}
}

// waysToDisable are what the user can do to a host while a question is open.
var waysToDisable = map[string]func(*testing.T, *agentDesk, host.ID){
	"switched off": func(t *testing.T, desk *agentDesk, id host.ID) { setAgentAllowed(t, desk.hosts, id, false) },
	"deleted": func(t *testing.T, desk *agentDesk, id host.ID) {
		if err := desk.hosts.Delete(context.Background(), id); err != nil {
			t.Error(err)
		}
	},
}

func (d *agentDesk) expectNothingOpened(t *testing.T) {
	t.Helper()
	if d.tabs.Load() != 0 || len(d.registry.List()) != 0 {
		t.Errorf("%d tabs were shown and %d sessions live, want none", d.tabs.Load(), len(d.registry.List()))
	}
}

func TestAHostDisabledDuringTheCredentialQuestionIsNotLoggedInTo(t *testing.T) {
	for name, disable := range waysToDisable {
		t.Run(name, func(t *testing.T) {
			desk := newAgentDesk(t)
			enabled := desk.enabledHost(t, "web-1")
			results := startOpening(t, desk.connect(t), enabled.ID)
			receive(t, desk.user.Asked)
			disable(t, desk, enabled.ID)
			desk.user.Outcomes <- nil
			expectRefusal(t, receive(t, results), hostNotEnabledText)
			desk.expectNothingOpened(t)
			if desk.ssh.Dialled != 0 {
				t.Error("the credential was sent to a host that is not enabled anymore")
			}
		})
	}
}

func TestAHostDisabledDuringTheHostKeyQuestionShowsNoTab(t *testing.T) {
	for name, disable := range waysToDisable {
		t.Run(name, func(t *testing.T) {
			desk := newAgentDesk(t)
			enabled := desk.enabledHost(t, "web-1")
			desk.ssh.DuringDial = func() { disable(t, desk, enabled.ID) }
			desk.user.Outcomes <- nil
			result := call(t, desk.connect(t), OpenSessionName, OpenSessionInput{HostID: enabled.ID})
			expectRefusal(t, result, hostNotEnabledText)
			desk.expectNothingOpened(t)
			if _, err := desk.ssh.Shells[0].Write(nil); err == nil {
				t.Error("the connection to a disabled host stayed open")
			}
		})
	}
}

func TestSwitchingAHostOffTakesItsSessionsFromTheAgentOnly(t *testing.T) {
	desk := newAgentDesk(t)
	off, on := desk.enabledHost(t, "off"), desk.enabledHost(t, "on")
	agent := desk.connect(t)
	lost, kept := desk.open(t, agent, off.ID), desk.open(t, agent, on.ID)
	setAgentAllowed(t, desk.hosts, off.ID, false)
	listed := answered[ListSessionsOutput](t, call(t, agent, ListSessionsName, ListSessionsInput{}))
	if len(listed.Sessions) != 1 || listed.Sessions[0].SessionID != kept {
		t.Errorf("list_sessions = %+v, want only %q", listed.Sessions, kept)
	}
	expectRefusal(t, call(t, agent, CloseSessionName, CloseSessionInput{SessionID: lost}), unknownSessionText)
	if len(desk.registry.List()) != 2 || len(desk.closedTab) != 0 {
		t.Error("the session of the user's tab ended with the access of the agent")
	}
}

func expectLimit(t *testing.T, result *mcpsdk.CallToolResult, about string) {
	t.Helper()
	if text := received(t, result); !result.IsError || !strings.Contains(text, about) {
		t.Errorf("result = %s, want a refusal about %q", text, about)
	}
}

func TestABurstOfCallsAsksTheUserOncePerHost(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	first := startOpening(t, agent, enabled.ID)
	receive(t, desk.user.Asked)
	burst := []<-chan *mcpsdk.CallToolResult{}
	for range 50 {
		burst = append(burst, startOpening(t, agent, enabled.ID))
	}
	for _, results := range burst {
		expectLimit(t, receive(t, results), "still being opened")
	}
	if len(desk.user.Asked) != 0 {
		t.Errorf("the user was asked %d times more, want none", len(desk.user.Asked))
	}
	desk.user.Outcomes <- nil
	answered[OpenSessionOutput](t, receive(t, first))
}

func TestOnlyThreeOpeningsWaitAtTheSameTime(t *testing.T) {
	desk := newAgentDesk(t)
	busy, other := []*mcpsdk.ClientSession{desk.connect(t), desk.connect(t)}, desk.connect(t)
	pending := []<-chan *mcpsdk.CallToolResult{}
	for number := range 3 {
		pending = append(pending, startOpening(t, busy[number%2], desk.enabledHost(t, fmt.Sprint("web-", number)).ID))
		receive(t, desk.user.Asked)
	}
	last := desk.enabledHost(t, "one-too-many")
	expectLimit(t, receive(t, startOpening(t, other, last.ID)), "3 sessions are being opened")
	for range pending {
		desk.user.Outcomes <- nil
	}
	for _, results := range pending {
		answered[OpenSessionOutput](t, receive(t, results))
	}
	desk.open(t, other, last.ID)
}

func TestEightSessionsAreTheLimitEvenAfterReconnecting(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agents, opened := []*mcpsdk.ClientSession{desk.connect(t), desk.connect(t)}, session.ID("")
	for number := range 8 {
		opened = desk.open(t, agents[number%2], enabled.ID)
	}
	for _, agent := range agents {
		_ = agent.Close()
		receive(t, desk.observer.Disconnected)
	}
	again := desk.connect(t)
	expectLimit(t, receive(t, startOpening(t, again, enabled.ID)), "8 sessions")
	if desk.ssh.Dialled != 8 || len(desk.user.Asked) != 0 {
		t.Error("the refused call connected or asked the user")
	}
	if err := desk.registry.Sessions().Close(opened); err != nil {
		t.Fatal(err)
	}
	desk.open(t, again, enabled.ID)
}

func TestOpeningsInProgressCountAsSessions(t *testing.T) {
	desk := newAgentDesk(t)
	agent, other := desk.connect(t), desk.connect(t)
	for number := range session.MaxAgentSessions - 1 {
		desk.open(t, []*mcpsdk.ClientSession{agent, other}[number%2], desk.enabledHost(t, fmt.Sprint("live-", number)).ID)
	}
	last := startOpening(t, agent, desk.enabledHost(t, "last").ID)
	receive(t, desk.user.Asked)
	expectLimit(t, receive(t, startOpening(t, agent, desk.enabledHost(t, "one-too-many").ID)), "8 sessions")
	desk.user.Outcomes <- nil
	answered[OpenSessionOutput](t, receive(t, last))
	if len(desk.user.Asked) != 0 {
		t.Error("the user was asked about a session past the limit")
	}
}

func TestAfterARefusalByTheUserTheHostIsLeftAlone(t *testing.T) {
	desk := newAgentDesk(t)
	refused, other := desk.enabledHost(t, "web-1"), desk.enabledHost(t, "web-2")
	agent := desk.connect(t)
	desk.user.Outcomes <- session.ErrCredentialNotGiven
	expectRefusal(t, call(t, agent, OpenSessionName, OpenSessionInput{HostID: refused.ID}), credentialNotGivenText)
	receive(t, desk.user.Asked)
	expectLimit(t, receive(t, startOpening(t, agent, refused.ID)), "60 seconds")
	if len(desk.user.Asked) != 0 {
		t.Error("the user was asked again right after refusing")
	}
	desk.open(t, agent, other.ID)
}
