//go:build integration

package integration

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// approvalDesk is panicDesk, which knows its registry, with a user who decides
// each request by hand.
type approvalDesk struct {
	*panicDesk
	queue   *approval.Queue
	hostID  host.ID
	asked   chan approval.Pending
	settled chan approval.ID
}

func newApprovalDesk(t *testing.T, server *Server, user string) *approvalDesk {
	t.Helper()
	desk := &approvalDesk{
		panicDesk: newPanicDesk(t, server), queue: approval.NewQueue(),
		asked: make(chan approval.Pending, 99), settled: make(chan approval.ID, 99),
	}
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.queue.OnSettled(func(id approval.ID) { desk.settled <- id })
	desk.queue.FollowControl(desk.agents)
	desk.queue.KeepAnswers(approval.CommandKind, mcp.NewAllowlistAnswers(desk.registry, desk.hosts))
	desk.agent = connectAgent(t, desk.agents, mcp.Setup{
		Tools: []mcp.Tool{mcp.NewOpenSessionTool(desk.agents), mcp.NewRunCommandTool(desk.agents)},
		Gates: []mcp.Gate{
			mcp.NewControlGate(desk.agents), mcp.NewPolicyGate(desk.agents, desk.registry, desk.hosts),
			mcp.NewApprovalGate(desk.agents, desk.queue),
		},
	})
	desk.hostID = desk.save(t, user)
	desk.open(t, desk.hostID)
	return desk
}

// decide runs a command that the user has to be asked about, and answers.
func (d *approvalDesk) decide(t *testing.T, command string, answer func(approval.ID) error) map[string]any {
	t.Helper()
	results := make(chan map[string]any, 1)
	go func() {
		result, err := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(mcp.RunCommandName), Arguments: mcp.RunCommandInput{SessionID: d.id, Command: command},
		})
		if err != nil {
			t.Error(err)
		}
		fields, _ := result.StructuredContent.(map[string]any)
		results <- fields
	}()
	asked := receiveWithin(t, d.asked)
	if asked.Text != command {
		t.Errorf("asked about %q, want %q", asked.Text, command)
	}
	check(t, answer(asked.ID))
	return receiveWithin(t, results)
}

func (d *approvalDesk) always(t *testing.T) func(approval.ID) error {
	return func(id approval.ID) error { return d.queue.AnswerAlways(t.Context(), id) }
}

func (d *approvalDesk) expectList(t *testing.T, added ...policy.Entry) {
	t.Helper()
	shown, err := d.hosts.AgentPolicy(t.Context(), d.hostID)
	check(t, err)
	if want := append(policy.DefaultAllowlist(), added...); !slices.Equal(shown.Allowlist, want) {
		t.Errorf("allowlist = %q, want the default one and %q", shown.Allowlist, added)
	}
}

func (d *approvalDesk) once(id approval.ID) error {
	return d.queue.Answer(id, approval.Decision{Verdict: approval.Approved})
}

func TestApprovalAlwaysAllowsExactlyThatLineOnThatHost(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newApprovalDesk(t, server, user)
		if fields := desk.decide(t, "touch kept", desk.always(t)); fields["status"] != string(mcp.StatusCompleted) {
			t.Errorf("run_command = %v, want it completed", fields)
		}
		server.Exec(t.Context(), t, "rm", "/home/"+user+"/kept")
		desk.expectRun(t, "touch kept", "", 0)
		desk.expectRun(t, "ls", "kept", 0)
		if len(desk.asked) != 0 {
			t.Errorf("the user was asked about %q again", receiveWithin(t, desk.asked).Text)
		}
		desk.expectList(t, "touch kept")
		for _, other := range []string{"touch  kept", "touch kept | wc -l", "touch kept; true", "touch 'kept'", "touch kept\n"} {
			desk.decide(t, other, desk.once)
		}
		desk.open(t, desk.save(t, user))
		desk.decide(t, "touch kept", desk.once)
	})
}

func TestApprovalAlwaysAllowsAnyCommand(t *testing.T) {
	desk := newApprovalDesk(t, Start(t.Context(), t), PasswordUser)
	long := "touch five; echo " + strings.Repeat("x", 900) + " | wc -c"
	for _, command := range []string{"touch one\ntouch two", `x=three; touch "$x" 'four'`, long} {
		if fields := desk.decide(t, command, desk.always(t)); fields["status"] != string(mcp.StatusCompleted) {
			t.Errorf("run_command = %v, want it completed", fields)
		}
	}
	desk.expectList(t, `"touch one\ntouch two"`, `x=three; touch "$x" 'four'`, policy.Entry(long))
	desk.expectRun(t, "touch one\ntouch two", "", 0)
	desk.expectRun(t, long, "901", 0)
	if len(desk.asked) != 0 {
		t.Errorf("the user was asked about %q again", receiveWithin(t, desk.asked).Text)
	}
	desk.expectRun(t, "ls | sort | uniq -c | wc -l", "5", 0)
}

func TestApprovalDeniedWithAMessage(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newApprovalDesk(t, server, PasswordUser)
	fields := desk.decide(t, "touch denied", func(id approval.ID) error {
		return desk.queue.Answer(id, approval.Decision{Verdict: approval.Denied, Message: "use /tmp\ninstead"})
	})
	if fields["status"] != string(mcp.StatusDenied) || fields["user_message"] != "use /tmp instead" {
		t.Errorf("run_command = %v, want it denied with the message", fields)
	}
	if notice, _ := json.Marshal(fields["notice"]); strings.Contains(string(notice), "/tmp") {
		t.Errorf("notice = %s, want the message in its own field only", notice)
	}
	if files := server.Exec(t.Context(), t, "ls", "/home/"+PasswordUser); files != "" {
		t.Errorf("files on the server = %q, want none", files)
	}
}

func TestApprovalLeavesTheScreenWhenTheUserTakesTheTerminal(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newApprovalDesk(t, server, PasswordUser)
	desk.expectRun(t, "whoami", PasswordUser, 0)
	fields := desk.decide(t, "touch late", func(id approval.ID) error {
		desk.press(t, "k")
		if settled := receiveWithin(t, desk.settled); settled != id || len(desk.queue.Pending()) != 0 {
			t.Errorf("settled %q, want %q and nothing waiting", settled, id)
		}
		if err := desk.once(id); !errors.Is(err, approval.ErrNotPending) {
			t.Errorf("Answer() error = %v, want ErrNotPending", err)
		}
		return nil
	})
	if fields["status"] != string(mcp.StatusUserInControl) {
		t.Errorf("run_command = %v, want the user in control", fields)
	}
	desk.press(t, "\x15")
	desk.handBack(t)
	desk.expectRun(t, "ls", "", 0)
}

func TestApprovalOnAHostSwitchedOffMeanwhileRunsNothing(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newApprovalDesk(t, server, PasswordUser)
	fields := desk.decide(t, "touch late", func(id approval.ID) error {
		check(t, desk.hosts.SetAgentAllowed(t.Context(), desk.hostID, false))
		if err := desk.queue.AnswerAlways(t.Context(), id); !errors.Is(err, approval.ErrNotRun) {
			t.Errorf("AnswerAlways() error = %v, want ErrNotRun", err)
		}
		return nil
	})
	desk.expectList(t)
	if fields != nil {
		t.Errorf("run_command = %v, want it refused", fields)
	}
	if files := server.Exec(t.Context(), t, "ls", "/home/"+PasswordUser); files != "" {
		t.Errorf("files on the server = %q, want none", files)
	}
}

func TestApprovalTimeoutOfTheUserIsKeptWithTheHosts(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	for _, want := range []int{5, 9} {
		database := sqlitedb.New(path, host.Migrations(), approval.Migrations())
		setting := approval.NewTimeoutSetting(t.Context(), database, approval.NewQueue())
		if setting.Minutes() != want {
			t.Errorf("Minutes() = %d, want %d", setting.Minutes(), want)
		}
		check(t, setting.SetMinutes(t.Context(), 9))
		check(t, database.Close())
	}
}

// safeBuiltins only print or, as kill, act on something other than the shell. The
// list is written out again here: a builtin that joins it has to be judged twice.
var safeBuiltins = []string{"echo", "false", "help", "kill", "true", "type", "whence", "where", "which"}

// harmlessWords come before a command, which is judged as one, or do nothing.
var harmlessWords = strings.Fields("! { do elif else if then until while } ]] : -")

// allShellWords asks both shells for their words. zsh first loads every module it
// has, among them zsh/zselect, which the shell integration of Pegasus loads.
const allShellWords = `bash -c 'compgen -b; compgen -k'
zsh -c 'for file in $^module_path/**/*.so; do
zmodload ${${file#*/zsh/*/}%.so} >/dev/null 2>&1; done; print -l ${(k)builtins} ${(k)reswords}'`

// The words come from the shells themselves, so one that nobody thought of shows.
func TestApprovalWarnsAboutEveryWordOfTheShell(t *testing.T) {
	server := Start(t.Context(), t)
	words := strings.Fields(server.Exec(t.Context(), t, "sh", "-c", allShellWords))
	for _, known := range []string{"compgen", "wait", "vared", "zselect", "sysopen", "zf_rm", "ztcp"} {
		if !slices.Contains(words, known) {
			t.Errorf("the shells do not list %q, want the words of bash, of zsh and of its modules", known)
		}
	}
	for _, word := range words {
		if slices.Contains(harmlessWords, word) {
			continue
		}
		isSafe := slices.Contains(safeBuiltins, word)
		for _, line := range []string{word + " x", strings.ToUpper(word), strings.ToUpper(word) + " x"} {
			if policy.MayVary(line) == isSafe {
				t.Errorf("MayVary(%q) = %t, want %t", line, isSafe, !isSafe)
			}
		}
	}
}

// fc -s runs an earlier command again, whatever that was, so the user is warned.
func TestApprovalOfTheHistoryRunsIt(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newApprovalDesk(t, server, user)
		if !policy.MayVary("fc -s touch") {
			t.Error("the user is not told that fc -s touch can run something else")
		}
		desk.decide(t, "touch danger", desk.once)
		desk.decide(t, "fc -s touch", desk.once)
		desk.decide(t, "rm danger", desk.once)
		desk.decide(t, "fc -s touch", desk.once)
	})
}
