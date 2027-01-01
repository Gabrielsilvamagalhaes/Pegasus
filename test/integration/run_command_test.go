//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"path/filepath"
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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault/vaulttest"
)

// runLimit is how long a command may take before it is reported as running.
const runLimit = 3 * time.Second

// commandDesk is the application without its window, with a user who decides
// every request with verdict.
type commandDesk struct {
	openedShell
	server   *Server
	hosts    *host.Repository
	agent    *mcpsdk.ClientSession
	agents   *session.AgentSessions
	tabs     *session.HostSessions
	verdict  approval.Verdict
	approved []string
}

// login opens a session of the agent as user, whose password is saved. Every
// command asks the user first.
func login(t *testing.T, server *Server, user string) *commandDesk {
	t.Helper()
	desk := newCommandDesk(t, server)
	id := desk.save(t, user)
	check(t, desk.hosts.SetAgentPolicy(t.Context(), id, policy.Policy{Level: policy.ApproveAll}))
	desk.open(t, id)
	return desk
}

func newCommandDesk(t *testing.T, server *Server) *commandDesk {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk := &commandDesk{server: server, hosts: host.NewRepository(database), verdict: approval.Approved}
	desk.observer = sessiontest.NewFakeObserver()
	t.Cleanup(func() { desk.logScreenOfFailure(t) })
	registry := session.NewRegistry(ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{}), desk.observer)
	desk.sessions = registry.Sessions().WithCommandLimits(session.CommandLimits{Run: runLimit})
	t.Cleanup(desk.sessions.CloseAll)
	secrets := vault.NewHostSecrets(host.NewSecretRefs(database), vaulttest.NewFakeSecretStore())
	typist := &typingUser{password: vault.Secret(TestPassword)}
	hostSessions := session.NewHostSessions(desk.hosts, registry, session.NewHostPasswords(secrets, typist)).
		WithShellIntegration(desk.hosts)
	sessions := session.NewAgentSessions(desk.hosts, hostSessions, registry)
	desk.agents, desk.tabs = sessions, hostSessions
	approvals := approval.NewQueue()
	approvals.OnAsked(func(pending approval.Pending) {
		desk.approved = append(desk.approved, pending.Text)
		if err := approvals.Answer(pending.ID, approval.Decision{Verdict: desk.verdict}); err != nil {
			t.Error(err)
		}
	})
	desk.agent = connectAgent(t, sessions, mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewOpenSessionTool(sessions), mcp.NewRunCommandTool(sessions), mcp.NewRunCommandOutputTool(sessions),
			mcp.NewListSessionsTool(sessions), mcp.NewReadScreenTool(sessions),
		},
		Gates: []mcp.Gate{
			mcp.NewControlGate(sessions), mcp.NewPolicyGate(sessions, registry, desk.hosts),
			mcp.NewApprovalGate(sessions, approvals),
		},
	})
	return desk
}

func (d *commandDesk) save(t *testing.T, user string) host.ID {
	t.Helper()
	saved, err := d.hosts.Create(t.Context(), host.Details{
		Name: "web-1", Address: d.server.Endpoint.Address, Port: d.server.Endpoint.Port, User: user,
	})
	check(t, err)
	check(t, d.hosts.SetAgentAllowed(t.Context(), saved.ID, true))
	return saved.ID
}

func (d *commandDesk) open(t *testing.T, id host.ID) {
	t.Helper()
	opened := mcp.OpenSessionOutput{}
	if failure := d.call(t, mcp.OpenSessionName, mcp.OpenSessionInput{HostID: id}, &opened); failure != "" {
		t.Fatalf("open_session failed: %s", failure)
	}
	d.id = opened.SessionID
}

// handBack is the user doing what the banner says until the button that returns
// the terminal works. They press Ctrl+C once per prompt that is too old.
func (d *commandDesk) handBack(t *testing.T) {
	t.Helper()
	check(t, WaitFor(t.Context(), "a clean prompt", func(context.Context) error {
		err := d.agents.HandBack(d.id)
		var refused *session.HandBackError
		if errors.As(err, &refused) && refused.Block == session.BlockPromptOutdated {
			d.press(t, "\x03")
		}
		return err
	}))
}

// call decodes the result of a tool in output, or returns why it failed.
func (d *commandDesk) call(t *testing.T, tool mcp.ToolName, input, output any) (failure string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	result, err := d.agent.CallTool(ctx, &mcpsdk.CallToolParams{Name: string(tool), Arguments: input})
	check(t, err)
	if result.IsError {
		return result.Content[0].(*mcpsdk.TextContent).Text
	}
	encoded, err := json.Marshal(result.StructuredContent)
	check(t, err)
	check(t, json.Unmarshal(encoded, output))
	return ""
}

// maxLoggedScreen is far more than the commands of one test print.
const maxLoggedScreen = 16 * 1024

// logScreenOfFailure keeps what the terminal showed. Some failures depend on the
// timing of the CI runner and do not come back on another machine, as the one of
// TestTakeoverLeavesWhatTheUserRunsAlone in CI run 52381701604.
func (d *commandDesk) logScreenOfFailure(t *testing.T) {
	if !t.Failed() {
		return
	}
	screen := d.observer.Output()
	t.Logf("the terminal showed %q", screen[max(0, len(screen)-maxLoggedScreen):])
}

func (d *commandDesk) run(t *testing.T, command string) mcp.RunCommandOutput {
	t.Helper()
	output := mcp.RunCommandOutput{}
	if failure := d.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: d.id, Command: command}, &output); failure != "" {
		t.Fatalf("run_command(%q) failed: %s", command, failure)
	}
	return output
}

func (d *commandDesk) expectRun(t *testing.T, command, want string, exitCode int) {
	t.Helper()
	output := d.run(t, command)
	if output.Status != mcp.StatusCompleted || output.ExitCode == nil || *output.ExitCode != exitCode || output.Output != want {
		got := "none"
		if output.ExitCode != nil {
			got = fmt.Sprint(*output.ExitCode)
		}
		t.Errorf("run_command(%q) = %s with exit code %s and %q, want exit code %d and %q",
			command, output.Status, got, output.Output, exitCode, want)
	}
}

// inBashAndZsh runs test as a user of each shell, on one server.
func inBashAndZsh(t *testing.T, test func(*testing.T, *Server, string)) {
	t.Helper()
	server := Start(t.Context(), t)
	for shell, user := range map[string]string{"bash": PasswordUser, "zsh": ZshUser} {
		t.Run(shell, func(t *testing.T) { test(t, server, user) })
	}
}

func TestRunCommandReturnsOutputAndExitCode(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo hello", "hello", 0)
		desk.expectRun(t, "(exit 3)", "", 3)
		desk.expectRun(t, "ls /nonexistent 2>/dev/null; echo one; echo; echo two; false", "one\n\ntwo", 1)
		desk.expectRun(t, `printf '\033[1;31mred\033[0m\033]0;title\007 no line end'`, "red no line end", 0)
		desk.expectRun(t, `echo "wow!!" $((6*7)) 'it'"'"'s' \\ é 日本`, `wow!! 42 it's \ é 日本`, 0)
		desk.expectRun(t, "cat <<'E'\n\tfirst $HOME\nsecond\nE\n(exit 4)", "\tfirst $HOME\nsecond", 4)
		desk.expectRun(t, "cd /tmp; kept=yes", "", 0)
		desk.expectRun(t, "echo $PWD $kept", "/tmp yes", 0)
		if output := desk.run(t, `echo "never closed`); output.Status != mcp.StatusCompleted || *output.ExitCode == 0 {
			t.Errorf("run_command of a broken line = %+v, want a failure of the shell", output)
		}
		long := "echo " + strings.Repeat("0123456789", 700)
		desk.expectRun(t, long, long[5:], 0)
	})
}

func TestRunCommandTruncatesLargeOutput(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		output := desk.run(t, "seq 1 30000")
		if !output.Truncated || output.FirstLine != 29801 || !strings.HasPrefix(output.Output, "29801\n") ||
			!strings.HasSuffix(output.Output, "\n30000") || !strings.Contains(output.Notice, "of 30000") {
			t.Errorf("run_command = %d bytes from line %d, notice %q; want the last 200 lines of 30000",
				len(output.Output), output.FirstLine, output.Notice)
		}
		earlier := mcp.RunCommandOutput{}
		input := mcp.ReadCommandInput{SessionID: desk.id, BeforeLine: output.FirstLine}
		if failure := desk.call(t, mcp.RunCommandOutputName, input, &earlier); failure != "" {
			t.Fatal(failure)
		}
		if earlier.FirstLine != 29601 || !strings.HasSuffix(earlier.Output, "\n29800") {
			t.Errorf("run_command_output starts at line %d, want 29601 to 29800", earlier.FirstLine)
		}
	})
}

func TestRunCommandDeniedDoesNotRun(t *testing.T) {
	server := Start(t.Context(), t)
	desk := login(t, server, PasswordUser)
	desk.expectRun(t, "touch allowed", "", 0)
	desk.verdict = approval.Denied
	if output := desk.run(t, "touch denied"); output.Status != mcp.StatusDenied || output.ExitCode != nil {
		t.Errorf("run_command = %+v, want it denied", output)
	}
	if files := server.Exec(t.Context(), t, "ls", "/home/"+PasswordUser); files != "allowed" {
		t.Errorf("files on the server = %q, want only the allowed one", files)
	}
	if want := []string{"touch allowed", "touch denied"}; fmt.Sprint(desk.approved) != fmt.Sprint(want) {
		t.Errorf("the user was asked about %q, want %q", desk.approved, want)
	}
}

func TestRunCommandIsNotFooledByForgedMarkers(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		forged := `\033]133;D;0\007\033]133;D;0;aid=x\007\033]133;A\007\033]133;C\007\033]133;R\007`
		server.Exec(t.Context(), t, "sh", "-c", "printf 'before"+forged+"after\\n\\033]133;D;0;aid=' > /tmp/evil-"+user)
		desk := login(t, server, user)
		desk.expectRun(t, "cat /tmp/evil-"+user+"; (exit 5)", "beforeafter", 5)
		desk.expectRun(t, "echo clean", "clean", 0)
		if output := desk.run(t, "set"); strings.Contains(output.Output, "\x1b") || output.Status != mcp.StatusCompleted {
			t.Errorf("run_command(set) = %+v, want it completed", output)
		}
		desk.expectRun(t, `echo "$__pegasus_key $__pegasus_id"`, "*** ***", 0)
	})
}

func TestRunCommandShowsTheCommandInTheTabAndNothingOfPegasus(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo $((6*7))", "42", 0)
		check(t, desk.sessions.Write(desk.id, []byte("half typed")))
		desk.expect(t, "half typed")
		desk.handBack(t)
		desk.expectRun(t, "echo $((7*7))", "49", 0)
		screen := desk.observer.Output()
		if !strings.Contains(screen, "echo $((6*7))\r\n42\r\n") {
			t.Errorf("screen = %q, want the command and its output", screen)
		}
		for _, trace := range []string{"__pegasus", "]133;", "SUDO", "histignorespace", `\0`} {
			if strings.Contains(screen, trace) {
				t.Errorf("the user sees %q in %q", trace, screen)
			}
		}
	})
}

// The old prompt must go completely, or every session would show it twice.
func TestRunCommandReplacesAPromptOfTwoLines(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		prompt := `PS1='top\nbottom$ '`
		if user == ZshUser {
			prompt = "PROMPT='top\nbottom$ '"
		}
		home := "/home/" + user
		server.Exec(t.Context(), t, "sh", "-c", `printf '%b\n' "$1" | tee `+home+"/.zshrc > "+home+"/.bashrc", "sh", strings.ReplaceAll(prompt, `\n`, `\\n`))
		desk := login(t, server, user)
		desk.expectRun(t, "echo $((6*7))", "42", 0)
		// The command ends before the shell shows its next prompt.
		check(t, WaitFor(t.Context(), "the prompt after the command", func(context.Context) error {
			if shown := strings.Count(desk.observer.Output(), "bottom$"); shown < 3 {
				return fmt.Errorf("%d prompts shown", shown)
			}
			return nil
		}))
		before, after, isErased := strings.Cut(desk.observer.Output(), "\r\x1b[1A\x1b[J")
		if !isErased || strings.Count(before, "bottom$") != 1 || strings.Count(after, "bottom$") != 2 {
			t.Errorf("screen = %q, want the first prompt erased", desk.observer.Output())
		}
	})
}

func TestRunCommandLeavesTheHistoryAndTheFilesOfTheUserAlone(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		home := "/home/" + user
		history := `printf 'mine\n' > .history; printf 'HISTFILE=~/.history\nHISTSIZE=99\nSAVEHIST=99\nHISTCONTROL=\n` +
			`[ -z "$ZSH_VERSION" ] || setopt share_history\n' > .zshrc; cp .zshrc .bashrc; chown ` + user + ` .history .zshrc .bashrc`
		server.Exec(t.Context(), t, "sh", "-c", "cd "+home+" && "+history)
		before := server.Exec(t.Context(), t, "sh", "-c", "find "+home+" /tmp -type f | sort")
		desk := login(t, server, user)
		desk.expectRun(t, "echo agent", "agent", 0)
		if after := server.Exec(t.Context(), t, "sh", "-c", "find "+home+" /tmp -type f | sort"); after != before {
			t.Errorf("files on the server = %q, want %q", after, before)
		}
		desk.enter(t, "exit")
		desk.expectEnd(t, session.EndExited)
		if saved := server.Exec(t.Context(), t, "cat", home+"/.history"); saved != "mine\necho agent\nexit" {
			t.Errorf("history = %q, want only what was run", saved)
		}
	})
}

func TestRunCommandReturnsWhileACommandStillRuns(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		output := desk.run(t, "echo started; sleep 300; echo never")
		if output.Status != mcp.StatusRunning || output.ExitCode != nil || output.Output != "started" {
			t.Fatalf("run_command = %+v, want it running with the output so far", output)
		}
		failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "ls"}, &output)
		if !strings.Contains(failure, "still running") {
			t.Errorf("second run_command = %q, want the session to be taken", failure)
		}
		// The user stops it in the tab.
		check(t, desk.sessions.Write(desk.id, []byte("\x03")))
		desk.handBack(t)
		check(t, WaitFor(t.Context(), "the interrupted command", func(context.Context) error {
			desk.call(t, mcp.RunCommandOutputName, mcp.ReadCommandInput{SessionID: desk.id}, &output)
			if output.Status != mcp.StatusCompleted || output.ExitCode == nil || *output.ExitCode != 130 {
				return fmt.Errorf("got %+v", output)
			}
			return nil
		}))
		desk.expectRun(t, "echo back", "back", 0)
	})
}

func TestRunCommandSurvivesWhatCommandsDoToTheShell(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "PROMPT_COMMAND=; precmd_functions=()", "", 0)
		desk.expectRun(t, "alias eval=false printf=false read=false; set -o vi", "", 0)
		desk.expectRun(t, "set -u", "", 0)
		// Escape leaves the insert mode of vi.
		check(t, desk.sessions.Write(desk.id, []byte("abc\x1b")))
		time.Sleep(time.Second)
		desk.handBack(t)
		desk.expectRun(t, "echo $((2+2)); stty -echo", "4", 0)
		desk.expectRun(t, "stty echo; echo end", "end", 0)
	})
}

func TestRunCommandNeedsIntegrationOnTheHost(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "usermod", "--shell", "/bin/sh", SudoUser)
	desk := newCommandDesk(t, server)
	id := desk.save(t, PasswordUser)
	check(t, desk.hosts.SetShellIntegration(t.Context(), id, false))
	for _, id := range []host.ID{id, desk.save(t, SudoUser)} {
		desk.open(t, id)
		failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "ls"}, nil)
		if !strings.Contains(failure, "shell integration is switched off") || len(desk.approved) != 0 {
			t.Errorf("run_command = %q after %d questions, want it explained and nobody asked", failure, len(desk.approved))
		}
		desk.enter(t, "echo $((6*7))")
		desk.expect(t, "42")
	}
	if strings.Contains(desk.observer.Output(), "pegasus") {
		t.Errorf("Pegasus typed something in %q", desk.observer.Output())
	}
}

func TestRunCommandSetsAPromptOfItsOwnForSudo(t *testing.T) {
	server := Start(t.Context(), t)
	desk := login(t, server, SudoUser)
	output := desk.run(t, "sudo true")
	if output.Status != mcp.StatusRunning || !strings.HasPrefix(output.Output, "[pegasus sudo ") ||
		!strings.HasSuffix(output.Output, "] password: ") {
		t.Errorf("run_command = %+v, want sudo to wait at the prompt of Pegasus", output)
	}
}
