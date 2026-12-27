//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// ownershipDesk is the application with every relay that a test starts, and a user
// who sees each request in asked.
type ownershipDesk struct {
	*panicDesk
	bridge     *mcp.Server
	runtimeDir string
	relay      string
	queue      *approval.Queue
	asked      chan approval.Pending
	journal    *audit.Repository
	hostID     host.ID
}

// relayAgent is a commandDesk for one agent, which reaches the application through a
// relay process of its own, as Claude Code does.
type relayAgent struct {
	commandDesk
	process *os.Process
}

func newOwnershipDesk(t *testing.T) *ownershipDesk {
	t.Helper()
	desk := &ownershipDesk{
		panicDesk: newPanicDesk(t, Start(t.Context(), t)), runtimeDir: t.TempDir(),
		relay: filepath.Join(t.TempDir(), "pegasus-mcp"), queue: approval.NewQueue(), asked: make(chan approval.Pending, 9),
	}
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.queue.FollowControl(desk.agents)
	database := sqlitedb.New(filepath.Join(t.TempDir(), "audit.db"), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk.journal = audit.NewRepository(database)
	build := exec.CommandContext(t.Context(), "go", "build", "-o", desk.relay, "../../cmd/pegasus-mcp")
	output, err := build.CombinedOutput()
	if err != nil {
		t.Fatalf("build the relay: %v\n%s", err, output)
	}
	desk.serve(t)
	desk.hostID = desk.save(t, PasswordUser)
	return desk
}

func (d *ownershipDesk) serve(t *testing.T) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	listener, err := agentsocket.Listen(ctx, filepath.Join(d.runtimeDir, "pegasus", "mcp.sock"))
	if err != nil {
		stop()
		t.Fatal(err)
	}
	d.bridge = mcp.NewServer(mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewOpenSessionTool(d.agents), mcp.NewListSessionsTool(d.agents), mcp.NewCloseSessionTool(d.agents),
			mcp.NewRunCommandTool(d.agents), mcp.NewRunCommandOutputTool(d.agents), mcp.NewReadScreenTool(d.agents),
		},
		Gates: []mcp.Gate{
			mcp.NewAuditGate(d.journal, d.registry, d.agents), mcp.NewControlGate(d.agents),
			mcp.NewPolicyGate(d.agents, d.registry, d.hosts), mcp.NewApprovalGate(d.agents, d.queue),
		},
		Observers: []mcp.ClientObserver{mcp.NewSessionReleaser(d.agents)},
	})
	served := make(chan error, 1)
	go func() { served <- d.bridge.Serve(ctx, listener) }()
	t.Cleanup(func() {
		stop()
		if err := <-served; err != nil {
			t.Errorf("Serve() error = %v", err)
		}
	})
}

func (d *ownershipDesk) startRelay(t *testing.T) *relayAgent {
	t.Helper()
	command := exec.Command(d.relay) //nolint:noctx // the transport or the test ends it
	command.Env = append(os.Environ(), "XDG_RUNTIME_DIR="+d.runtimeDir)
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	connected, err := client.Connect(context.Background(), &mcpsdk.CommandTransport{Command: command}, nil)
	check(t, err)
	t.Cleanup(func() { _ = connected.Close() })
	agent := &relayAgent{commandDesk: d.commandDesk, process: command.Process}
	agent.agent = connected
	return agent
}

// openAtOnce has all agents open a session on the same host at the same time. One
// that is told to wait for another opening tries again, as the answer says.
func (d *ownershipDesk) openAtOnce(t *testing.T, agents ...*relayAgent) {
	t.Helper()
	failures := make(chan error, len(agents))
	for _, agent := range agents {
		go func() {
			failures <- WaitFor(t.Context(), "a session of the agent", func(ctx context.Context) error {
				result, err := agent.agent.CallTool(ctx, &mcpsdk.CallToolParams{
					Name: string(mcp.OpenSessionName), Arguments: mcp.OpenSessionInput{HostID: d.hostID},
				})
				if err != nil || result.IsError {
					return fmt.Errorf("open_session = %+v, %w", result, err)
				}
				agent.id = session.ID(result.StructuredContent.(map[string]any)["session_id"].(string))
				return nil
			})
		}()
	}
	for range agents {
		check(t, receiveWithin(t, failures))
	}
}

// start leaves a command in progress that the user has to be asked about.
func (d *ownershipDesk) start(t *testing.T, agent *relayAgent, command string) approval.Pending {
	t.Helper()
	go func() {
		_, _ = agent.agent.CallTool(context.WithoutCancel(t.Context()), &mcpsdk.CallToolParams{
			Name: string(mcp.RunCommandName), Arguments: mcp.RunCommandInput{SessionID: agent.id, Command: command},
		})
	}()
	return receiveWithin(t, d.asked)
}

func (d *ownershipDesk) approve(t *testing.T, id approval.ID) {
	t.Helper()
	check(t, d.queue.Answer(id, approval.Decision{Verdict: approval.Approved}))
}

func (d *ownershipDesk) expectApproved(t *testing.T, agent *relayAgent, command, want string) {
	t.Helper()
	d.approve(t, d.start(t, agent, command).ID)
	check(t, WaitFor(t.Context(), fmt.Sprintf("the end of %q", command), func(context.Context) error {
		if entry := d.entryOf(t, command); entry.Outcome != audit.OutcomeCompleted {
			return fmt.Errorf("entry = %+v", entry)
		}
		return nil
	}))
	if output := agent.lastCommand(t); output.Output != want {
		t.Errorf("output of %q = %q, want %q", command, output.Output, want)
	}
}

func (d *ownershipDesk) entryOf(t *testing.T, command string) audit.Entry {
	t.Helper()
	page, err := d.journal.List(t.Context(), audit.Query{})
	check(t, err)
	at := slices.IndexFunc(page.Entries, func(entry audit.Entry) bool { return entry.Command == command })
	if at < 0 {
		t.Fatalf("entries = %+v, want one of %q", page.Entries, command)
	}
	return page.Entries[at]
}

func (a *relayAgent) expectListed(t *testing.T, want ...session.ID) {
	t.Helper()
	output := mcp.ListSessionsOutput{}
	if failure := a.call(t, mcp.ListSessionsName, mcp.ListSessionsInput{}, &output); failure != "" {
		t.Fatalf("list_sessions failed: %s", failure)
	}
	listed := []session.ID{}
	for _, each := range output.Sessions {
		listed = append(listed, each.SessionID)
	}
	if !slices.Equal(listed, want) {
		t.Errorf("list_sessions = %q, want %q", listed, want)
	}
}

// expectNoAccess expects the same answer for a session and for an ID nobody has.
func (a *relayAgent) expectNoAccess(t *testing.T, id session.ID) {
	t.Helper()
	inputs := func(id session.ID) map[mcp.ToolName]any {
		return map[mcp.ToolName]any{
			mcp.RunCommandName:       mcp.RunCommandInput{SessionID: id, Command: "whoami"},
			mcp.RunCommandOutputName: mcp.ReadCommandInput{SessionID: id},
			mcp.ReadScreenName:       mcp.ReadScreenInput{SessionID: id},
			mcp.CloseSessionName:     mcp.CloseSessionInput{SessionID: id},
		}
	}
	for tool, input := range inputs(id) {
		output := map[string]any{}
		got, invented := a.call(t, tool, input, &output), a.call(t, tool, inputs("no-such-session")[tool], &output)
		if got != invented || !strings.Contains(got, "belongs to the connection that opened it") {
			t.Errorf("%s = %q and %q for an invented ID, want the same refusal", tool, got, invented)
		}
	}
}

func TestOwnershipKeepsTwoAgentsOnOneHostApart(t *testing.T) {
	desk := newOwnershipDesk(t)
	one, two := desk.startRelay(t), desk.startRelay(t)
	if count := desk.bridge.ClientCount(); count != 2 {
		t.Errorf("ClientCount() = %d, want 2", count)
	}
	desk.openAtOnce(t, one, two)
	desk.expectApproved(t, one, "mark=of-one; echo set $mark", "set of-one")
	desk.expectApproved(t, two, "mark=of-two; echo set $mark", "set of-two")
	first, second := desk.entryOf(t, "mark=of-one; echo set $mark"), desk.entryOf(t, "mark=of-two; echo set $mark")
	if first.ClientID == second.ClientID || first.SessionID != one.id || second.SessionID != two.id {
		t.Errorf("entries = %+v and %+v, want each with its own client and session", first, second)
	}
	desk.expectApproved(t, one, "echo $mark", "of-one")
	desk.expectApproved(t, two, "echo $mark", "of-two")
	one.expectListed(t, one.id)
	two.expectListed(t, two.id)
	two.expectNoAccess(t, one.id)
	if output := one.lastCommand(t); output.Output != "of-one" || len(desk.asked) != 0 {
		t.Errorf("run_command_output = %+v with %d questions, want nothing changed", output, len(desk.asked))
	}
}

func TestOwnershipEndsWithTheRelayAndTheTabStays(t *testing.T) {
	desk := newOwnershipDesk(t)
	gone, other := desk.startRelay(t), desk.startRelay(t)
	desk.openAtOnce(t, gone)
	const command = "echo sta''rted; sleep 3; echo fini''shed; (exit 5)"
	desk.approve(t, desk.start(t, gone, command).ID)
	gone.expect(t, "started")
	client := desk.entryOf(t, command).ClientID
	check(t, gone.process.Kill())
	check(t, WaitFor(t.Context(), "the client to be gone", func(context.Context) error {
		if clients, owned := desk.bridge.ClientCount(), desk.agents.OwnedCounts(); clients != 1 || len(owned) != 0 {
			return fmt.Errorf("%d clients own %v", clients, owned)
		}
		return nil
	}))
	again := desk.startRelay(t)
	other.expectNoAccess(t, gone.id)
	again.expectNoAccess(t, gone.id)
	again.expectListed(t)
	gone.expect(t, "finished")
	check(t, WaitFor(t.Context(), "the end in the audit log", func(context.Context) error {
		entry := desk.entryOf(t, command)
		if entry.Outcome != audit.OutcomeCompleted || *entry.ExitCode != 5 || entry.ClientID != client {
			return fmt.Errorf("entry = %+v", entry)
		}
		return nil
	}))
	gone.enter(t, "echo by-the-$((40+2))-user")
	gone.expect(t, "by-the-42-user")
}

func TestOwnershipTakesTheRequestOfAnAgentThatLeftAway(t *testing.T) {
	desk := newOwnershipDesk(t)
	gone, other := desk.startRelay(t), desk.startRelay(t)
	desk.openAtOnce(t, gone, other)
	left := desk.start(t, gone, "touch of-the-one-that-left")
	kept := desk.start(t, other, "touch of-the-other")
	check(t, gone.process.Kill())
	check(t, WaitFor(t.Context(), "the request to be withdrawn", func(context.Context) error {
		if pending := desk.queue.Pending(); len(pending) != 1 || pending[0].ID != kept.ID {
			return fmt.Errorf("pending = %+v", pending)
		}
		return nil
	}))
	if err := desk.queue.Answer(left.ID, approval.Decision{Verdict: approval.Approved}); err == nil {
		t.Error("the request of an agent that left could still be approved")
	}
	desk.approve(t, kept.ID)
	check(t, WaitFor(t.Context(), "the file of the other agent", func(ctx context.Context) error {
		if files := desk.server.Exec(ctx, t, "ls", "/home/"+PasswordUser); files != "of-the-other" {
			return fmt.Errorf("files = %q", files)
		}
		return nil
	}))
}
