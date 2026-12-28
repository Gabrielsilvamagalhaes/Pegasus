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
