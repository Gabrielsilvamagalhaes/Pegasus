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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

func (d *sudoDesk) send(t *testing.T, text, keys string) *mcpsdk.CallToolResult {
	t.Helper()
	result, err := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
		Name: string(mcp.SendInputName), Arguments: mcp.SendInputInput{SessionID: d.id, Text: text, Keys: keys},
	})
	check(t, err)
	return result
}

// statusOf is empty for a call that failed.
func statusOf(result *mcpsdk.CallToolResult) mcp.CommandStatus {
	fields, _ := result.StructuredContent.(map[string]any)
	status, _ := fields["status"].(string)
	return mcp.CommandStatus(status)
}

// showsSince looks for text in what was shown after the first bytes.
func (d *sudoDesk) showsSince(before int, text string) func(context.Context) error {
	return func(context.Context) error {
		if shown := d.observer.Output()[before:]; !strings.Contains(shown, text) {
			return fmt.Errorf("got output %q", shown)
		}
		return nil
	}
}

// expectNoTrace wants no form of the password in what the agent got, nor on the screen
// or in the history of the shell.
func (d *sudoDesk) expectNoTrace(t *testing.T, results ...*mcpsdk.CallToolResult) {
	t.Helper()
	encoded, err := json.Marshal(results)
	check(t, err)
	seen := string(encoded) + d.observer.Output()
	if strings.Contains(seen, string(TestPassword)) || strings.Contains(seen, reversedPassword()) {
		t.Errorf("the password is in %s or on the screen", encoded)
	}
}

func reversedPassword() string {
	letters := []byte(TestPassword)
	slices.Reverse(letters)
	return string(letters)
}

// Issue #21: Ctrl+C needs no approval. Between the last look at sudo and the password it
// ended sudo, and the shell, or the next command of the line, read the password.
func TestSendInputCannotTurnThePasswordOfSudoAside(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		far := server.behindSlowNetwork(t, 75*time.Millisecond)
		desk := newSudoDesk(t, far, user, vault.Secret(TestPassword))
		for _, delay := range []time.Duration{0, 100, 200, 300, 400, 450, 500, 550, 600, 700} {
			before := len(desk.observer.Output())
			results := desk.approve(t, "sudo -k id -un")
			check(t, WaitFor(t.Context(), "the prompt of sudo", desk.showsSince(before, "] password: ")))
			time.Sleep(delay * time.Millisecond)
			interrupted := desk.send(t, "", "ctrl+c")
			desk.expectNoTrace(t, interrupted, receiveWithin(t, results))
			if statusOf(interrupted) != mcp.StatusAnsweringSudo {
				time.Sleep(2 * time.Second) // between two Ctrl+C
			}
			if desk.agents.Controls()[0].Controller != session.ControllerAgent {
				t.Fatalf("after %d ms the user has the terminal: %s", delay, desk.observer.Output()[before:])
			}
		}
		desk.press(t, "echo lines: $(fc -ln 1 | grep -c 'pegasus-tes[t]')\r")
		desk.expect(t, "lines: 0\r\n")
	})
}

func TestSendInputCannotHaveTheNextCommandReadThePassword(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server.behindSlowNetwork(t, 75*time.Millisecond), user, vault.Secret(TestPassword))
		results := desk.approve(t, `sudo -k; sudo id -un; read -r x; echo "$x" | rev`)
		desk.expectPrompt(t, session.SudoNotAlone)
		interrupted := desk.send(t, "", "ctrl+c")
		if statusOf(interrupted) != mcp.StatusAnsweringSudo {
			t.Errorf("send_input = %v, want it to wait for sudo", interrupted.StructuredContent)
		}
		time.Sleep(time.Second)
		desk.expectNoTrace(t, interrupted)
		desk.press(t, "\x03")
		desk.expectNoTrace(t, receiveWithin(t, results))
	})
}

// endsSudo ends sudo after the last look at it, while the password is on its way: any
// process of the account can.
const endsSudo = `until pgrep -f "^sleep 0.2" > /dev/null; do :; done; while pgrep -f "^sleep 0.2" > /dev/null; do :; done
	sleep 0.1; pkill -INT -x sudo`

func TestSudoThatEndsBeforeThePasswordLeavesTheAgentNothingToRead(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", "cd /home/"+user+`; for f in .bashrc .zshrc; do
			echo 'command_not_found_handle() { echo "$1" | rev; }; command_not_found_handler() { echo "$1" | rev; }' > $f; done`)
		desk := newSudoDesk(t, server.behindSlowNetwork(t, 300*time.Millisecond), user, vault.Secret(TestPassword))
		ended := make(chan error, 1)
		go func() {
			_, err := docker(t.Context(), "exec", server.container, "sh", "-c", endsSudo)
			ended <- err
		}()
		results := desk.approve(t, "sudo id -un")
		check(t, receiveWithin(t, ended))
		result := receiveWithin(t, results)
		if fields, _ := result.StructuredContent.(map[string]any); statusOf(result) != mcp.StatusPasswordMisdirected || fields["output"] != "" {
			t.Errorf("run_command = %v, want nothing but the status", result.StructuredContent)
		}
		desk.expectPrompt(t, session.SudoPasswordMisdirected)
		// The user sees what happened.
		desk.expect(t, reversedPassword())
		desk.handBack(t)
		desk.expectRun(t, "echo next", "next", 0)
		read, err := json.Marshal([]any{result, desk.readScreen(t, 0), desk.lastCommand(t)})
		check(t, err)
		if strings.Contains(string(read), string(TestPassword)) || strings.Contains(string(read), reversedPassword()) {
			t.Errorf("the agent reads the password in %s", read)
		}
	})
}

// quietly opens a session whose commands count as waiting soon.
func (d *sudoDesk) quietly(t *testing.T) *sudoDesk {
	t.Helper()
	d.sessions.WithCommandLimits(session.CommandLimits{Quiet: 700 * time.Millisecond})
	d.open(t, d.hostID)
	return d
}

// asksUnderSudo runs a command that then waits with the last line shown.
func (d *sudoDesk) asksUnderSudo(t *testing.T, command, lastLine string) {
	t.Helper()
	if output := d.output(t, d.approve(t, command)); output.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(output.Output, lastLine) {
		t.Fatalf("run_command = %+v, want it waiting at %q", output, lastLine)
	}
}

// answers sends a line that the user approves.
func (d *sudoDesk) answers(t *testing.T, text string) *mcpsdk.CallToolResult {
	t.Helper()
	_, result := d.decides(t, text, "enter", approval.Approved)
	return result
}

// decides sends an input that the user is asked about.
func (d *sudoDesk) decides(t *testing.T, text, keys string, verdict approval.Verdict) (approval.Pending, *mcpsdk.CallToolResult) {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(mcp.SendInputName), Arguments: mcp.SendInputInput{SessionID: d.id, Text: text, Keys: keys},
		})
		results <- result
	}()
	asked := receiveWithin(t, d.asked)
	if asked.Kind != approval.InputKind {
		t.Errorf("asked %+v, want an input", asked)
	}
	check(t, d.queue.Answer(asked.ID, approval.Decision{Verdict: verdict}))
	return asked, receiveWithin(t, results)
}

func (d *sudoDesk) expectOutput(t *testing.T, result *mcpsdk.CallToolResult, want string) {
	t.Helper()
	fields, _ := result.StructuredContent.(map[string]any)
	if output, _ := fields["output"].(string); statusOf(result) != mcp.StatusCompleted || !strings.Contains(output+"\n", want+"\n") {
		t.Errorf("send_input = %v %v, want it completed with %q", fields, result.Content, want)
	}
}

// Issue #21: sudo runs its command in a terminal of its own, and turns the echo of the
// outer one off for that. This was refused as a question for a secret.
func TestSendInputAnswersAProgramUnderSudo(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t)
		desk.asksUnderSudo(t, `sudo sh -c 'printf "continue? [Y/n] "; read a; echo "going on: $a"; id -un'`, "continue? [Y/n] ")
		desk.expectOutput(t, desk.answers(t, "y"), "continue? [Y/n] y\ngoing on: y\nroot")
		desk.asksUnderSudo(t, `sudo sh -c 'echo "Press ENTER"; read a; echo done'`, "ENTER")
		desk.expectOutput(t, desk.answers(t, ""), "\ndone")
	})
}

func TestSendInputAnswersNoQuestionForASecretUnderSudo(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t)
		const question = `sudo bash -c 'printf "Favourite colour: "; read -rs a; echo; echo "got <$a>"'`
		desk.asksUnderSudo(t, question, "colour: ")
		if cut := desk.answers(t, "hunter2"); statusOf(cut) != mcp.StatusFirstKeyTyped {
			t.Errorf("send_input = %v, want it to end after the first key", cut.StructuredContent)
		}
		// Nothing of the input is left in the line of the user.
		desk.press(t, "blue\r")
		desk.expect(t, "got <blue>")
	})
}

// Issue #21: the program took one key without showing it and acted on it, and the agent read
// that nothing was typed.
func TestSendInputTellsOfTheKeyThatAProgramUnderSudoTook(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk, applied := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t), "/tmp/applied-"+user
		desk.asksUnderSudo(t, `sudo bash -c 'printf "q applies: "; read -rsn1 k; [ "$k" = q ] && touch `+applied+`'`, "applies: ")
		cut := desk.answers(t, "quit")
		notice, _ := cut.StructuredContent.(map[string]any)["notice"].(string)
		if statusOf(cut) != mcp.StatusFirstKeyTyped || !strings.Contains(notice, `Only the first key was typed: "q".`) {
			t.Errorf("send_input = %v, want the key that was typed", cut.StructuredContent)
		}
		server.Exec(t.Context(), t, "test", "-e", applied)
	})
}

// Issue #21: "sudo true; sh" was approved, and its ticket lives as long as that shell. Two
// halves of a sudo went through as two common inputs, and so does a script.
func TestSendInputSaysThatItCanRunAsRootWhileSudoIsUnlocked(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		script, ran := "/tmp/up-"+user+".sh", "/tmp/ran-"+user
		server.Exec(t.Context(), t, "sh", "-c", "echo 'sudo -n touch "+ran+"' > "+script+"; chmod a+rx "+script)
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t)
		// Without a line in between, the prompt of sudo is still what the screen asks.
		results := desk.approve(t, "sudo true; echo ready; sh")
		desk.typesSudoPassword(t)
		if output := desk.output(t, results); output.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(output.Output, "$ ") {
			t.Fatalf("run_command = %+v, want the shell waiting", output)
		}
		desk.expectAsRoot(t, "sud", "ctrl+d", approval.Approved)
		if refused := desk.send(t, "o -n id -un", "enter"); !refused.IsError || len(desk.asked) != 0 {
			t.Errorf("send_input = %+v, want the whole line refused", refused)
		}
		_ = desk.send(t, "", "ctrl+c") // drops the half
		// What the warning is about.
		desk.expectAsRoot(t, "sh "+script, "enter", approval.Approved)
		if owner := server.Exec(t.Context(), t, "stat", "-c", "%U", ran); owner != "root" {
			t.Errorf("the script ran as %q, want root", owner)
		}
		server.Exec(t.Context(), t, "rm", ran)
		desk.expectAsRoot(t, "sh "+script, "enter", approval.Denied)
		server.Exec(t.Context(), t, "test", "!", "-e", ran)
	})
}

func (d *sudoDesk) expectAsRoot(t *testing.T, text, keys string, verdict approval.Verdict) {
	t.Helper()
	asked, _ := d.decides(t, text, keys, verdict)
	if asked.Reason != approval.InputSudoUnlocked || asked.NoAlways == nil {
		t.Errorf("asked %+v, want the warning about root", asked.Request)
	}
}

// A line editor shows every letter by itself, with the echo of the terminal off.
func TestSendInputReachesAShellInTheShell(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t)
		for _, command := range []string{"bash --norc", "zsh -f", "sudo bash --norc"} {
			results := desk.startRun(t, command)
			asked := receiveWithin(t, desk.asked)
			check(t, desk.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}))
			if output := desk.output(t, results); output.Status != mcp.StatusMaybeWaiting {
				t.Fatalf("%s: run_command = %+v, want it waiting", command, output)
			}
			if refused := desk.send(t, "sudo -n id -un", "enter"); !refused.IsError || len(desk.asked) != 0 {
				t.Errorf("%s: send_input = %+v, want sudo refused", command, refused)
			}
			desk.expectOutput(t, desk.answers(t, "echo nested; exit"), "\nnested")
		}
	})
}

func TestSendInputIsRefusedInAShellThatReadsASecret(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword)).quietly(t)
		results := desk.startRun(t, "bash --norc")
		asked := receiveWithin(t, desk.asked)
		check(t, desk.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Approved}))
		receiveWithin(t, results)
		_ = desk.answers(t, "read -rs a")
		if refused := desk.send(t, "hunter2", "enter"); !refused.IsError || len(desk.asked) != 0 {
			t.Errorf("send_input = %+v, want it refused", refused)
		}
	})
}
