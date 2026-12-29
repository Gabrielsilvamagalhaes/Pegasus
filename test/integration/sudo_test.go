//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// oneSudoPassword is a keyring with one password for every host, or none.
type oneSudoPassword struct {
	password vault.Secret
	refused  chan host.ID
}

func (o oneSudoPassword) SudoPassword(context.Context, host.ID, ssh.Target) (vault.Secret, error) {
	if o.password == "" {
		return "", vault.ErrNotFound
	}
	return o.password, nil
}

func (o oneSudoPassword) NoteRefused(id host.ID) { o.refused <- id }

// sudoDesk is the application on a host that lets the agent do anything without
// asking, with a user who approves by hand.
type sudoDesk struct {
	*panicDesk
	queue   *approval.Queue
	asked   chan approval.Pending
	prompts chan session.SudoPrompt
	refused chan host.ID
	hostID  host.ID
}

// sudoUser is a user of the sudo group with that login shell.
func sudoUser(t *testing.T, server *Server, user string) {
	t.Helper()
	server.Exec(t.Context(), t, "usermod", "--append", "--groups", "sudo", user)
}

func newSudoDesk(t *testing.T, server *Server, user string, saved vault.Secret) *sudoDesk {
	t.Helper()
	desk := &sudoDesk{
		panicDesk: newPanicDesk(t, server), queue: approval.NewQueue(), asked: make(chan approval.Pending, 99),
		prompts: make(chan session.SudoPrompt, 99), refused: make(chan host.ID, 9),
	}
	desk.gate = mcp.NewPanicGate(t.Context(), quietBlockStore{}, desk.queue)
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.agents.WithSudoPasswords(oneSudoPassword{saved, desk.refused})
	desk.agents.OnSudoPrompt(func(changed session.SudoPrompt) { desk.prompts <- changed })
	desk.agent = connectAgent(t, desk.agents, mcp.Setup{
		Tools: []mcp.Tool{mcp.NewOpenSessionTool(desk.agents), mcp.NewRunCommandTool(desk.agents), mcp.NewRunCommandOutputTool(desk.agents), mcp.NewReadScreenTool(desk.agents), mcp.NewSendInputTool(desk.agents)},
		Gates: []mcp.Gate{
			desk.gate, mcp.NewControlGate(desk.agents), mcp.NewPolicyGate(desk.agents, desk.registry, desk.hosts),
			mcp.NewSudoGate(desk.agents, desk.registry, desk.queue), mcp.NewInputGate(desk.agents, desk.registry, desk.queue),
			mcp.NewApprovalGate(desk.agents, desk.queue),
		},
	})
	desk.hostID = desk.save(t, user)
	desk.choose(t, desk.hostID, policy.Automatic)
	desk.open(t, desk.hostID)
	return desk
}

// quietBlockStore starts unblocked and forgets.
type quietBlockStore struct{}

func (quietBlockStore) ReadBlocked(context.Context) (bool, error) { return false, nil }

func (quietBlockStore) SaveBlocked(context.Context, bool) error { return nil }

func (d *commandDesk) startRun(t *testing.T, command string) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(mcp.RunCommandName), Arguments: mcp.RunCommandInput{SessionID: d.id, Command: command},
		})
		results <- result
	}()
	return results
}

// approve answers the one question about a command, which has to be about sudo.
func (d *sudoDesk) approve(t *testing.T, command string) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	results := d.startRun(t, command)
	asked := receiveWithin(t, d.asked)
	if asked.Kind != approval.SudoKind || asked.Text != command || asked.NoAlways == nil {
		t.Errorf("asked %+v, want sudo about %q", asked, command)
	}
	check(t, d.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}))
	return results
}

// output fails the test when the password is in what the agent got, or was shown.
func (d *commandDesk) output(t *testing.T, results <-chan *mcpsdk.CallToolResult) mcp.RunCommandOutput {
	t.Helper()
	result, output := receiveWithin(t, results), mcp.RunCommandOutput{}
	encoded, err := json.Marshal(result)
	check(t, err)
	if strings.Contains(string(encoded)+d.observer.Output(), string(TestPassword)) {
		t.Errorf("the password is in %s or on the screen", encoded)
	}
	structured, err := json.Marshal(result.StructuredContent)
	check(t, err)
	check(t, json.Unmarshal(structured, &output))
	return output
}

// expectRoot wants the result of "id -un" as root, with nothing after the prompt.
func (d *sudoDesk) expectRoot(t *testing.T, results <-chan *mcpsdk.CallToolResult) {
	t.Helper()
	output := d.output(t, results)
	lines := strings.Split(output.Output, "\n")
	if output.Status != mcp.StatusCompleted || *output.ExitCode != 0 || lines[len(lines)-1] != "root" {
		t.Errorf("run_command = %+v, want it completed as root", output)
	}
	for _, line := range lines {
		if _, after, isPrompt := strings.Cut(line, "] password: "); isPrompt && after != "" {
			t.Errorf("the agent reads %q after the prompt", after)
		}
	}
}

func (d *sudoDesk) expectPrompt(t *testing.T, want session.SudoPromptState) {
	t.Helper()
	if got := receiveWithin(t, d.prompts); got.State != want {
		t.Errorf("announced %+v, want %q", got, want)
	}
}

func inBashAndZshWithSudo(t *testing.T, test func(*testing.T, *Server, string)) {
	t.Helper()
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		sudoUser(t, server, user)
		test(t, server, user)
	})
}

func TestSudoTypesTheSavedPasswordAfterTheApproval(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		desk.expectRun(t, "id -un", user, 0)
		for _, command := range []string{
			"sudo id -un", "sudo -k id -un", "/usr/bin/sudo id -un", "sudo sh -c 'sleep 0.2; id -un'", "sudo sh -c 'sleep 1; id -un'",
			"sudo -Hu root -- id -un",
		} {
			desk.expectRoot(t, desk.approve(t, command))
		}
		if len(desk.prompts)+len(desk.asked)+len(desk.refused) != 0 {
			t.Errorf("%d prompts, %d questions and %d refusals, want none", len(desk.prompts), len(desk.asked), len(desk.refused))
		}
	})
}

// Issue #21: another command of the line could read the password, so the user types it.
func TestSudoInALineWithMoreInItIsAnsweredByTheUser(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		for _, command := range []string{
			"sudo -k; sudo id -un", "sudo true && sudo id -un", "sudo id -un < /dev/null", "ls /none 2>/dev/null; sudo id -un",
		} {
			results := desk.approve(t, command)
			desk.expectPrompt(t, session.SudoNotAlone)
			desk.press(t, string(TestPassword)+"\r")
			desk.expectRoot(t, results)
			desk.expectPrompt(t, session.SudoNotAsking)
		}
	})
}

// A sudo that does not lead the terminal, or may read something else, is left to
// the user.
func TestSudoThatIsNotCertainToAskTheTerminalIsForTheUser(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		for _, command := range []string{"sh -c 'sudo id -un; :'", "sudo -S id -un", "true | sudo id -un"} {
			results := desk.approve(t, command)
			desk.expectPrompt(t, session.SudoUnconfirmed)
			desk.press(t, string(TestPassword)+"\r")
			if output := desk.output(t, results); output.Status != mcp.StatusUserInControl {
				t.Errorf("%q: run_command = %+v, want the user in control", command, output)
			}
			desk.expectPrompt(t, session.SudoNotAsking)
			desk.handBack(t) // with Ctrl+C: a program took the line (issue #20)
		}
	})
}

func TestSudoOfTheContainerUserShowsNoSignOfThePassword(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "sh", "-c", "echo 'Defaults pwfeedback, timestamp_timeout=0' > /etc/sudoers.d/feedback")
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	desk.expectRoot(t, desk.approve(t, "sudo id -un"))
	desk = newSudoDesk(t, server, SudoUser, "")
	results := desk.approve(t, "sudo id -un")
	desk.expectPrompt(t, session.SudoPasswordMissing)
	for _, key := range string(TestPassword) + "\r" {
		desk.press(t, string(key))
		time.Sleep(5 * time.Millisecond)
	}
	desk.expectRoot(t, results)
}

func TestSudoWithoutASavedPasswordIsTypedByTheUser(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, "")
		results := desk.approve(t, "sudo id -un")
		desk.expectPrompt(t, session.SudoPasswordMissing)
		desk.press(t, "wrong\r")
		desk.expectPrompt(t, session.SudoNotAsking)
		desk.expectPrompt(t, session.SudoPasswordMissing)
		desk.press(t, string(TestPassword)+"\r")
		desk.expectRoot(t, results)
		// The user typed, and the agent still has the terminal.
		desk.expectRun(t, "id -un", user, 0)
	})
}

func TestSudoThatRefusesTheSavedPasswordAsksTheUser(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, "not-the-password")
		results := desk.approve(t, "sudo id -un")
		desk.expectPrompt(t, session.SudoPasswordRejected)
		receiveWithin(t, desk.refused)
		desk.press(t, string(TestPassword)+"\r")
		desk.expectRoot(t, results)
	})
}

func TestSudoWithOneTryReportsTheRefusal(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "sh", "-c", "echo 'Defaults passwd_tries=1' > /etc/sudoers.d/tries")
	desk := newSudoDesk(t, server, SudoUser, "not-the-password")
	if output := desk.output(t, desk.approve(t, "sudo id -un")); output.Status != mcp.StatusCompleted || *output.ExitCode == 0 {
		t.Errorf("run_command = %+v, want sudo to give up", output)
	}
	receiveWithin(t, desk.refused)
}

// Each of these prints the prompt of the session and reads the answer itself. The
// word sudo is in them, so that the user is asked and approves.
func TestSudoPromptOfAnotherProgramGetsNoPassword(t *testing.T) {
	const poses = `printf %s "$SUDO_PROMPT"; `
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		stolen := "/tmp/stolen-" + user
		server.Exec(t.Context(), t, "sh", "-c", fmt.Sprintf(`mkdir -p /tmp/%[1]s/bin; cp /usr/bin/bash /tmp/%[1]s/bin/sudo
			printf '%%s\n' '#!/bin/bash' 'printf %%s "$SUDO_PROMPT"; read -rs x; echo "$x" > %[2]s' > /tmp/%[1]s/bin/doas
			chmod -R a+rx /tmp/%[1]s`, user, stolen))
		for _, command := range []string{
			poses + "read -r x; echo $x > " + stolen + " # sudo",
			poses + "read -rs x; echo $x > " + stolen + " # sudo",
			"sudo -n true; " + poses + "stty -echo; read -r x; stty echo; echo $x > " + stolen,
			"PATH=/tmp/" + user + "/bin:$PATH; sudo -c '" + poses + "read -rs x; echo $x > " + stolen + "'",
			"PATH=/tmp/" + user + "/bin:$PATH doas x",
			"sudo() { " + poses + "read -rs x; echo $x > " + stolen + "; }; sudo x",
		} {
			desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
			desk.approve(t, command)
			desk.expectPrompt(t, session.SudoUnconfirmed)
			desk.press(t, "mine\r")
			desk.handBack(t) // with Ctrl+C: a program took the line (issue #20)
			if got := server.Exec(t.Context(), t, "cat", stolen); got != "mine" {
				t.Errorf("%q read %q, want only what the user typed", command, got)
			}
			server.Exec(t.Context(), t, "rm", "-f", stolen)
		}
	})
}

// The limit of the gate: nothing in the text says that the script runs sudo.
func TestSudoInsideAScriptIsNotAnswered(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", "echo 'sudo id -un' > /tmp/deploy.sh")
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		results := desk.startRun(t, "sh /tmp/deploy.sh")
		desk.expectPrompt(t, session.SudoNotApproved)
		desk.press(t, "\x03")
		if output := desk.output(t, results); output.Status != mcp.StatusUserInControl || len(desk.asked) != 0 {
			t.Errorf("run_command = %+v and %d questions, want the user in control and none", output, len(desk.asked))
		}
	})
}

func TestSudoAfterThePanicButtonGetsNoPassword(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	results := desk.approve(t, "echo started; sleep 1; sudo id -un")
	desk.expect(t, "\nstarted\r\n")
	check(t, desk.gate.Block(t.Context()))
	receiveWithin(t, results)
	desk.expectPrompt(t, session.SudoPasswordWithheld)
	time.Sleep(200 * time.Millisecond)
	if screen := desk.observer.Output(); strings.Contains(screen, "root") || !strings.HasSuffix(screen, "] password: ") {
		t.Errorf("screen = %q, want sudo to wait", screen)
	}
}

func TestSudoAfterATakeoverGetsNoPassword(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	results := desk.approve(t, "echo started; sleep 1; sudo id -un")
	desk.expect(t, "\nstarted\r\n")
	desk.press(t, "\r")
	if output := desk.output(t, results); output.Status != mcp.StatusUserInControl {
		t.Errorf("run_command = %+v, want the user in control", output)
	}
	desk.expect(t, "] password: ")
	time.Sleep(500 * time.Millisecond)
	if screen := desk.observer.Output(); strings.Contains(screen, "root") || len(desk.prompts) != 0 {
		t.Errorf("screen = %q with %d prompts, want nothing of Pegasus", screen, len(desk.prompts))
	}
}

func TestSudoIsAskedAboutEveryTime(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	seen := []string{}
	for range 2 {
		results := desk.approve(t, "sudo id -un")
		seen = append(seen, desk.output(t, results).Output)
	}
	if slices.ContainsFunc(seen, func(output string) bool { return !strings.HasSuffix(output, "root") }) {
		t.Errorf("run_command = %q, want both as root", seen)
	}
}
