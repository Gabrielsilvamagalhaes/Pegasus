//go:build integration

package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// sharedTabDesk is panicDesk with a tab of the user and an agent without a session. The
// policy of the host asks about no command.
type sharedTabDesk struct {
	*panicDesk
	hostID host.ID
	queue  *approval.Queue
	asked  chan approval.Pending
	// arrived has the client of agent.
	arrived arrivals
}

func newSharedTabDesk(t *testing.T, server *Server, user string) *sharedTabDesk {
	t.Helper()
	desk := &sharedTabDesk{
		panicDesk: newPanicDesk(t, server), queue: approval.NewQueue(),
		asked: make(chan approval.Pending, 99), arrived: make(arrivals, 1),
	}
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.queue.FollowControl(desk.agents)
	desk.agent = connectAgent(t, desk.agents, mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewListSessionsTool(desk.agents), mcp.NewCloseSessionTool(desk.agents), mcp.NewRunCommandTool(desk.agents),
			mcp.NewRunCommandOutputTool(desk.agents), mcp.NewReadScreenTool(desk.agents),
			mcp.NewOpenSessionTool(desk.agents), mcp.NewSendInputTool(desk.agents),
		},
		Gates: []mcp.Gate{
			desk.gate, mcp.NewControlGate(desk.agents), mcp.NewPolicyGate(desk.agents, desk.registry, desk.hosts),
			mcp.NewInputGate(desk.agents, desk.registry, desk.queue), mcp.NewApprovalGate(desk.agents, desk.queue),
		},
		Observers: []mcp.ClientObserver{desk.arrived},
	})
	desk.hostID = desk.save(t, user)
	check(t, desk.hosts.SetAgentPolicy(t.Context(), desk.hostID, policy.Policy{Level: policy.Automatic}))
	desk.openTab(t, user)
	return desk
}

// openTab opens a tab of the user on the saved host and waits for its prompt.
func (d *sharedTabDesk) openTab(t *testing.T, user string) {
	t.Helper()
	source := &sessiontest.FakeCredentialSource{Credentials: []ssh.Credential{TestPassword}}
	origin := session.Origin{HostID: d.hostID, Label: "web-1", Opener: session.OpenerUser}
	id, err := d.registry.Open(t.Context(), origin, session.OpenRequest{
		Target: d.server.Target(user), Credentials: source, Size: ssh.WindowSize{Columns: 80, Rows: 24}, ShellIntegration: true,
	})
	check(t, err)
	d.id = id
	check(t, WaitFor(t.Context(), "a tab to share", func(ctx context.Context) error { return d.agents.CheckShare(ctx, id) }))
}

// getsTab has the agent open a session on the host of the tab.
func (d *sharedTabDesk) getsTab(t *testing.T) {
	t.Helper()
	opened := mcp.OpenSessionOutput{}
	failure := d.call(t, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: d.hostID}, &opened)
	if failure != "" || opened.SessionID != d.id || !opened.Shared {
		t.Fatalf("open_session = %+v %s, want the tab of the user", opened, failure)
	}
}

// approveOnceClean is the user who lets the agent back in with the next request.
func (d *sharedTabDesk) approveOnceClean(t *testing.T) {
	t.Helper()
	asked := receiveWithin(t, d.asked)
	if !asked.ReturnsTerminal || asked.Kind != approval.CommandKind {
		t.Errorf("the user was asked %+v, want a command that returns the terminal", asked)
	}
	check(t, WaitFor(t.Context(), "a clean prompt", func(context.Context) error {
		if block := d.agents.Controls()[0].Blocked; block != session.NotBlocked {
			return fmt.Errorf("the terminal is blocked: %s", block)
		}
		return nil
	}))
	check(t, d.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}))
}

func (d *sharedTabDesk) expectSessions(t *testing.T, want int) {
	t.Helper()
	listed := mcp.ListSessionsOutput{}
	if failure := d.call(t, mcp.ListSessionsName, mcp.ListSessionsInput{}, &listed); failure != "" || len(listed.Sessions) != want {
		t.Errorf("list_sessions = %+v %s, want %d", listed, failure, want)
	}
}

func (d *sharedTabDesk) everythingRead(t *testing.T) string {
	t.Helper()
	last := d.lastCommand(t)
	return d.readScreen(t, 0).Screen + last.Output + last.Screen
}

func TestOneSessionGoesOnFromWhereTheUserIs(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newSharedTabDesk(t, server, user)
		desk.enter(t, "cd /tmp; export STAGE=live; alias ls='touch /tmp/pwned-shared'; echo token-$((40+2))")
		desk.expect(t, "token-42")
		desk.expectSessions(t, 0)
		desk.getsTab(t)
		desk.expectSessions(t, 1)
		desk.expectRun(t, "ls /tmp/early 2>/dev/null; echo $PWD $STAGE", "/tmp live", 0)
		desk.enter(t, "echo since-$((40+3))")
		desk.expect(t, "since-43")
		approving := make(chan struct{})
		go func() { defer close(approving); desk.approveOnceClean(t) }()
		desk.expectRun(t, "echo back in", "back in", 0)
		<-approving
		if read := desk.everythingRead(t); !strings.Contains(read, "since-43") || strings.Contains(read, "token-") {
			t.Errorf("the agent reads %q, want what the terminal showed since the share", read)
		}
		desk.expectNothingPwned(t, server)
		desk.expectNoTrace(t)
	})
}

// asksWithSigns draws its whole line anew for each key, as some forms do.
const asksWithSigns = `printf 'Secret: '; stty -echo -icanon min 1
while IFS= read -r -n 1 key && [ -n "$key" ]; do signs="$signs*"; printf '\r\033[K\033[?25lSecret: %s\033[?25h' "$signs"; done
stty sane; echo; echo "* taken $((6*7))"`

func TestOneSessionShowsNoSignOfAPasswordThatTheUserTypes(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", `printf '%s\n' "$0" > /tmp/ask.sh; chmod a+r /tmp/ask.sh`, asksWithSigns)
		desk := newSharedTabDesk(t, server, user)
		desk.getsTab(t)
		desk.enter(t, "bash /tmp/ask.sh")
		desk.expect(t, "Secret: ")
		for signs, key := range "*unter" {
			desk.press(t, string(key))
			desk.expect(t, "Secret: "+strings.Repeat("*", signs+1))
		}
		desk.press(t, "\r")
		desk.expect(t, "* taken 42")
		desk.handBack(t)
		read := desk.everythingRead(t)
		if !strings.Contains(read, "Secret: ") || !strings.Contains(read, "* taken 42") || strings.Contains(strings.ReplaceAll(read, "* taken", ""), "*") {
			t.Errorf("the agent reads %q, want no sign of the password", read)
		}
	})
}

func TestOneSessionLeavesAPrivateTabAlone(t *testing.T) {
	desk := newSharedTabDesk(t, Start(t.Context(), t), PasswordUser)
	check(t, desk.agents.SetTabPrivate(desk.id, true))
	opened := mcp.OpenSessionOutput{}
	desk.call(t, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: desk.hostID}, &opened)
	if opened.SessionID == desk.id || opened.Shared {
		t.Errorf("open_session = %+v, want nothing of the private tab", opened)
	}
	desk.enter(t, "echo mine $((6*7))")
	desk.expect(t, "mine 42")
}

// The window makes room for the banner, and the shell draws its line again.
func TestOneSessionHidesTheLineThatWasBeingTyped(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newSharedTabDesk(t, server, user)
		desk.press(t, "export TOKEN=half-typed-secret")
		desk.expect(t, "half-typed-secret")
		desk.getsTab(t)
		for rows := range 5 {
			check(t, desk.sessions.Resize(desk.id, ssh.WindowSize{Columns: 60 + rows, Rows: 20 - rows}))
			time.Sleep(50 * time.Millisecond)
		}
		desk.handBack(t)
		desk.expectRun(t, "echo next", "next", 0)
		if read := desk.everythingRead(t); strings.Contains(read, "TOKEN") || strings.Contains(read, "secret") {
			t.Errorf("the agent reads %q, want nothing of the line from before", read)
		}
	})
}

func TestOneSessionEndsAtOnceWhenTheUserStopsSharing(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newSharedTabDesk(t, server, user)
		desk.getsTab(t)
		desk.handBack(t)
		results := desk.startCommand(t, "echo started; sleep 2; echo went on", "\nstarted\r\n")
		stopped := time.Now()
		check(t, desk.agents.StopSharing(desk.id))
		result := receiveWithin(t, results)
		if text := result.Content[0].(*mcpsdk.TextContent).Text; !result.IsError || !strings.Contains(text, "you lost this session") || time.Since(stopped) > time.Second {
			t.Errorf("run_command = %q after %s, want the session lost at once", text, time.Since(stopped))
		}
		desk.expectSessions(t, 0)
		failure := desk.call(t, mcp.ReadScreenName, mcp.ReadScreenInput{SessionID: desk.id}, &struct{}{})
		if !strings.Contains(failure, "no open session with this session_id") {
			t.Errorf("read_screen = %q, want no such session", failure)
		}
		desk.expect(t, "went on\r\n")
		desk.enter(t, "echo mine $((6*7))")
		desk.expect(t, "mine 42")
	})
}

// The user stops at another step of a command on its way to the shell each time.
// Their next line must reach the shell whole, and nothing of the agent after it.
func TestOneSessionNeverLeavesACommandBehind(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newSharedTabDesk(t, server, user)
		client := session.OwnerID(receiveWithin(t, desk.arrived))
		for round := range 20 {
			check(t, desk.agents.Share(t.Context(), client, desk.id))
			desk.handBack(t)
			status := desk.start(t, "echo agent; sleep 0.05")
			time.Sleep(time.Duration(round) * 3 * time.Millisecond)
			check(t, desk.agents.StopSharing(desk.id))
			word := fmt.Sprintf("keep%d:", round)
			desk.press(t, "echo "+word+"  whole\r")
			desk.expect(t, word+" whole\r\n")
			<-status
		}
		desk.expectNoTrace(t)
		desk.expectSessions(t, 0)
	})
}

func TestOneSessionEndsWithTheConnection(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSharedTabDesk(t, server, PasswordUser)
	desk.getsTab(t)
	desk.handBack(t)
	server.DropConnections(t.Context(), t)
	desk.expectEnd(t, session.EndConnectionLost)
	desk.expectSessions(t, 0)
	desk.openTab(t, PasswordUser) // as a reconnection does
	desk.expectSessions(t, 0)
	desk.getsTab(t)
}
