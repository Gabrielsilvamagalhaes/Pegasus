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
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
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
	const catches = "cat -v > /tmp/typed\r"
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for name, tc := range map[string]struct{ setup, agent, typed string }{
			"under a command of the agent": {"true", "echo started; sleep 0.3", catches},
			"two lines at once":            {"true", "echo started", "sleep 0.3\r" + catches},
			"without bracketed paste":      {pasteOff[user], "echo started; sleep 0.3", "\r\r" + catches},
			"a line that is not whole":     {pasteOff[user], "echo started; sleep 0.3", "cat -v > \\\r/tmp/typed\r"},
		} {
			t.Run(name, func(t *testing.T) {
				server.Exec(t.Context(), t, "rm", "-f", "/tmp/typed")
				desk := login(t, server, user)
				desk.expectRun(t, tc.setup, "", 0)
				status := desk.start(t, tc.agent)
				desk.expect(t, "started\r\n")
				desk.press(t, tc.typed)
				<-status
				desk.handBack(t)
				desk.expectRefused(t, "The command did not run") // from the first moment on
				awaitProgram(t, server, "cat")
				desk.expectRefused(t, busyText)
				desk.press(t, "\x04")
				desk.handBack(t)
				desk.expectRun(t, "cat /tmp/typed", "", 0)
			})
		}
	})
}

// pasteOff has the line editor of each shell say no more when it reads.
var pasteOff = map[string]string{
	PasswordUser: "bind 'set enable-bracketed-paste off'", ZshUser: "unset zle_bracketed_paste",
}

const busyText = "the user started something in this terminal"

func (d *commandDesk) expectRefused(t *testing.T, want string) {
	t.Helper()
	output := mcp.RunCommandOutput{}
	failure := d.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: d.id, Command: "ls"}, &output)
	if !strings.Contains(failure, want) {
		t.Fatalf("run_command = %q and %+v, want %q; screen: %q", failure, output, want, d.observer.Output())
	}
}

// The line of the user meets the end of the command and the next prompt at
// another point each time, and the agent asks at once.
func TestTakeoverMeetsThePromptAtAnyMoment(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		for round := range 25 {
			file := fmt.Sprintf("/tmp/at-%s-%d", user, round)
			status := desk.start(t, "sleep 0.02")
			time.Sleep(time.Duration(round) * 2 * time.Millisecond)
			desk.press(t, "cat -v > "+file+"\r")
			<-status
			desk.handBack(t)
			desk.expectRefused(t, "The command did not run")
			awaitProgram(t, server, "cat")
			desk.press(t, "\x04")
			desk.handBack(t)
			desk.expectRun(t, "cat "+file, "", 0)
		}
	})
}

func awaitProgram(t *testing.T, server *Server, name string) {
	t.Helper()
	check(t, WaitFor(t.Context(), "the program of the user", func(ctx context.Context) error {
		_, err := docker(ctx, "exec", server.container, "pgrep", "-x", name)
		return err
	}))
}

// What the user types may be for the command of the agent, as a password is. The
// shell is free after that, though no further prompt will come.
func TestTakeoverToAnswerACommandLeavesTheShellFree(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for name, setup := range map[string]string{"with bracketed paste": "true", "without": pasteOff[user]} {
			t.Run(name, func(t *testing.T) {
				desk := login(t, server, user)
				desk.expectRun(t, setup, "", 0)
				status := desk.start(t, `printf 'Name: '; read -r name; echo "hello $name"`)
				desk.expect(t, "Name: ")
				desk.press(t, "ana\r")
				desk.expectTakenOver(t, status)
				desk.expect(t, "hello ana")
				check(t, desk.sessions.Resize(desk.id, ssh.WindowSize{Columns: 100, Rows: 30}))
				desk.handBack(t)
				output := desk.run(t, "echo next")
				if output.Status != mcp.StatusCompleted || output.Output != "next" || !strings.Contains(output.Screen, "hello ana") {
					t.Errorf("run_command = %+v, want it completed with the screen of the user", output)
				}
			})
		}
	})
}

// Lines for a program of the user, typed while it runs, leave no doubt behind.
func TestTakeoverEndsWithTheProgramOfTheUser(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "true", "", 0)
		for round := range 5 {
			desk.press(t, "bash --norc\r")
			desk.press(t, "echo inner $((40+2))\rexit\r")
			desk.expect(t, "inner 42\r\n")
			desk.handBack(t)
			desk.expectRun(t, fmt.Sprintf("echo round %d", round), fmt.Sprintf("round %d", round), 0)
		}
		screen := desk.observer.Output()
		for _, trace := range []string{"pegasus", "]133;", "^X^_"} {
			if strings.Contains(screen, trace) {
				t.Errorf("the user sees %q in %q", trace, screen)
			}
		}
	})
}

// Without an answer the terminal stays busy, which only costs a new session.
func TestTakeoverOfAShellThatCannotBeAsked(t *testing.T) {
	server := Start(t.Context(), t)
	for user, line := range map[string]string{PasswordUser: "trap 'true mine' WINCH", ZshUser: "TRAPURG() { true mine; }"} {
		configure(t, server, user, line)
		desk := login(t, server, user)
		status := desk.start(t, "echo started; sleep 0.3")
		desk.expect(t, "started\r\n")
		desk.press(t, "\r")
		<-status
		desk.expectCount(t, "ready$ ", 3)
		desk.handBack(t)
		desk.expectRefused(t, busyText)
		desk.press(t, "trap | grep -c mine; typeset -f TRAPURG | grep -c mine\r")
		desk.expect(t, "1\r\n")
	}
}
