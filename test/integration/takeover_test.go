//go:build integration

package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// start leaves a call of run_command in progress, whose status comes later.
func (d *commandDesk) start(t *testing.T, command string) <-chan mcp.CommandStatus {
	t.Helper()
	statuses := make(chan mcp.CommandStatus, 1)
	input := mcp.RunCommandInput{SessionID: d.id, Command: command}
	go func() {
		result, err := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{Name: string(mcp.RunCommandName), Arguments: input})
		if err != nil {
			statuses <- mcp.CommandStatus(err.Error())
			return
		}
		answer, _ := result.StructuredContent.(map[string]any)
		statuses <- mcp.CommandStatus(fmt.Sprint(answer["status"]))
	}()
	return statuses
}

func (d *commandDesk) press(t *testing.T, keys string) {
	t.Helper()
	check(t, d.sessions.Write(d.id, []byte(keys)))
}

func (d *commandDesk) lastCommand(t *testing.T) mcp.RunCommandOutput {
	t.Helper()
	output := mcp.RunCommandOutput{}
	if failure := d.call(t, mcp.RunCommandOutputName, mcp.ReadCommandInput{SessionID: d.id}, &output); failure != "" {
		t.Fatalf("run_command_output failed: %s", failure)
	}
	return output
}

func (d *commandDesk) expectTakenOver(t *testing.T, statuses <-chan mcp.CommandStatus) {
	t.Helper()
	select {
	case status := <-statuses:
		if status != mcp.StatusUserInControl {
			t.Errorf("run_command = %q, want the user in control", status)
		}
	case <-time.After(waitLimit):
		t.Fatal("run_command did not return")
	}
}

func TestTakeoverInTheMiddleOfACommand(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		pending := desk.start(t, "echo started; sleep 300; echo never")
		desk.expect(t, "\nstarted\r\n")
		pressed := time.Now()
		desk.press(t, "private words")
		desk.expectTakenOver(t, pending)
		if took := time.Since(pressed); took > time.Second {
			t.Errorf("the call returned %s after the key, want at once", took)
		}
		desk.expect(t, "private words")
		for range 3 {
			if output := desk.lastCommand(t); output.Status != mcp.StatusUserInControl || output.Output != "started" || output.Screen != "" {
				t.Errorf("run_command_output = %+v, want nothing after the key", output)
			}
		}
		desk.press(t, "\x03")
		desk.enter(t, "echo mine $((6*7))")
		desk.expect(t, "mine 42")
		if output := desk.run(t, "touch /tmp/under-"+user); output.Status != mcp.StatusUserInControl {
			t.Errorf("run_command = %+v, want the user in control", output)
		}
		desk.handBack(t)
		output := desk.lastCommand(t)
		if output.Status != mcp.StatusCompleted || *output.ExitCode != 130 || output.Output != "started" ||
			!strings.Contains(output.Screen, "private words") || !strings.Contains(output.Screen, "\nmine 42\n") {
			t.Errorf("run_command_output = %+v, want what happened since the key", output)
		}
		desk.expectRun(t, "ls /tmp/under-"+user+" 2>/dev/null; echo back", "back", 0)
	})
}

// f40: the keys fall before, during and after the moment the shell takes the
// command. All of them must reach the shell, in one line of the user's own.
func TestTakeoverNeverCutsTheLineOfTheUser(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		for round := range 25 {
			word := fmt.Sprintf("keep%d:", round)
			status := desk.start(t, "echo agent; sleep 0.05")
			time.Sleep(time.Duration(round) * 3 * time.Millisecond)
			for _, key := range "echo " + word + "  touch /tmp/oops-" + user {
				desk.press(t, string(key))
			}
			<-status
			desk.press(t, "\r")
			// With one space it is what echo printed, and with two what was typed.
			desk.expect(t, word+" touch /tmp/oops-"+user+"\r\n")
			desk.handBack(t)
		}
		if found := server.Exec(t.Context(), t, "sh", "-c", "ls /tmp | grep oops || true"); found != "" {
			t.Errorf("the end of the line of the user ran by itself and made %q", found)
		}
		if strings.Contains(desk.observer.Output(), "__pegasus") {
			t.Errorf("the user sees what Pegasus typed in %q", desk.observer.Output())
		}
	})
}

// f41: the shell of the agent is gone, so its command never ends.
func TestTakeoverOfAShellThatReplacedTheOneOfTheAgent(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		if output := desk.run(t, "exec bash --norc"); output.Status != mcp.StatusRunning {
			t.Fatalf("run_command = %+v, want it running", output)
		}
		desk.enter(t, "echo private $((6*7))")
		desk.expect(t, "private 42")
		if output := desk.lastCommand(t); output.Status != mcp.StatusUserInControl || strings.Contains(output.Output+output.Screen, "private") {
			t.Errorf("run_command_output = %+v, want nothing of the user", output)
		}
		desk.handBack(t)
		if output := desk.lastCommand(t); output.Status != mcp.StatusRunning || !strings.Contains(output.Screen, "private 42") {
			t.Errorf("run_command_output = %+v, want the screen of the user", output)
		}
		desk.enter(t, "echo again $((7*7))")
		desk.expect(t, "again 49")
		if output := desk.lastCommand(t); strings.Contains(output.Output+output.Screen, "again") {
			t.Errorf("run_command_output = %+v, want nothing after the second takeover", output)
		}
	})
}

// The key comes at another step of the loading each time. The shell must end up
// as the user set it up, with their line run once.
func TestTakeoverWhileTheIntegrationLoads(t *testing.T) {
	server := Start(t.Context(), t)
	for _, user := range []string{PasswordUser, ZshUser} {
		configure(t, server, user, "IFS=': '", "HISTFILE=~/.history", "HISTSIZE=99", "SAVEHIST=99", "HISTCONTROL=")
		for step := range 8 {
			t.Run(fmt.Sprintf("%s at %dms", user, 90+step*6), func(t *testing.T) {
				server.Exec(t.Context(), t, "rm", "-f", "/home/"+user+"/.history")
				desk := login(t, server, user)
				desk.expect(t, "ready$ ")
				time.Sleep(time.Duration(90+step*6) * time.Millisecond)
				desk.enter(t, `echo "$((6*7))[${IFS-unset}]"`)
				desk.expect(t, "42[: ]")
				desk.expectNoTrace(t)
				desk.enter(t, "exit")
				desk.expectEnd(t, session.EndExited)
				if saved := server.Exec(t.Context(), t, "cat", "/home/"+user+"/.history"); strings.Contains(saved, "pegasus") ||
					strings.Count(saved, "echo") != 1 {
					t.Errorf("history = %q, want only the lines of the user", saved)
				}
			})
		}
	}
}

func TestTakeoverIsNotCausedByTheTerminalItself(t *testing.T) {
	server := Start(t.Context(), t)
	desk := login(t, server, PasswordUser)
	desk.expectRun(t, "echo ready", "ready", 0)
	for _, reply := range []string{"\x1b[?1;2c", "\x1b[24;80R", "\x1b[I", "\x1b[O"} {
		desk.press(t, reply)
	}
	listed := mcp.ListSessionsOutput{}
	desk.call(t, mcp.ListSessionsName, mcp.ListSessionsInput{}, &listed)
	if len(listed.Sessions) != 1 || listed.Sessions[0].Control != session.ControllerAgent {
		t.Errorf("list_sessions = %+v, want the agent in control", listed)
	}
	desk.press(t, "\x15")
	check(t, WaitFor(t.Context(), "the user in control", func(context.Context) error {
		desk.call(t, mcp.ListSessionsName, mcp.ListSessionsInput{}, &listed)
		if listed.Sessions[0].Control != session.ControllerUser {
			return fmt.Errorf("got %+v", listed)
		}
		return nil
	}))
}

// The line waits in the terminal of the server while the command of the agent
// runs. Then the shell shows a prompt and takes the line at once, so a prompt
// alone does not mean that the shell is free.
func TestTakeoverNeverTypesIntoAProgramOfTheUser(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		pending := desk.start(t, "echo started; sleep 1")
		desk.expect(t, "started\r\n")
		desk.press(t, "cat -v > /tmp/typed-"+user+"\r")
		desk.expectTakenOver(t, pending)
		check(t, WaitFor(t.Context(), "the program of the user", func(ctx context.Context) error {
			_, err := docker(ctx, "exec", server.container, "pgrep", "-x", "cat")
			return err
		}))
		desk.handBack(t)
		for range 2 {
			failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "ls"}, &mcp.RunCommandOutput{})
			if !strings.Contains(failure, "the user started something in this terminal") {
				t.Errorf("run_command = %q, want the terminal to be busy", failure)
			}
		}
		desk.press(t, "\x04")
		desk.handBack(t)
		desk.expectRun(t, "cat /tmp/typed-"+user, "", 0)
	})
}

// What the user types may be for the command of the agent, as a password is. The
// shell is free after that, though no further prompt will come.
func TestTakeoverToAnswerACommandLeavesTheShellFree(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		pending := desk.start(t, `printf 'Name: '; read -r name; echo "hello $name"`)
		desk.expect(t, "Name: ")
		desk.enter(t, "ana")
		desk.expectTakenOver(t, pending)
		desk.expect(t, "hello ana")
		desk.handBack(t)
		output := desk.run(t, "echo next")
		if output.Status != mcp.StatusCompleted || output.Output != "next" || !strings.Contains(output.Screen, "hello ana") {
			t.Errorf("run_command = %+v, want it completed with the screen of the user", output)
		}
	})
}
