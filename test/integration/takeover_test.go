//go:build integration

package integration

import (
	"context"
	"errors"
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
		desk.expectNotHandedBack(t, session.BlockCommandRunning)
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

func (d *commandDesk) expectNotHandedBack(t *testing.T, want session.HandBackBlock) {
	t.Helper()
	var refused *session.HandBackError
	if err := d.agents.HandBack(d.id); !errors.As(err, &refused) || refused.Block != want {
		t.Errorf("HandBack() error = %v, want the block %q", err, want)
	}
}

// f41: the shell of the agent is gone, and with it the prompts that say when the
// agent may read again. The program in its place gets nothing from Pegasus.
func TestTakeoverOfAShellThatWasReplaced(t *testing.T) {
	const listens = `trap 'echo got a signal' WINCH URG USR1 HUP TERM; while :; do read -r line && echo "read $line"; done`
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", `printf '%s\n' "$1" > "/tmp/listens-$2"`, "sh", listens, user)
		desk := login(t, server, user)
		if output := desk.run(t, "exec bash /tmp/listens-"+user); output.Status != mcp.StatusRunning {
			t.Fatalf("run_command = %+v, want it running", output)
		}
		desk.enter(t, "private")
		desk.expect(t, "read private\r\n")
		for range 5 {
			desk.expectNotHandedBack(t, session.BlockCommandRunning)
			if output := desk.lastCommand(t); output.Status != mcp.StatusUserInControl || output.Output+output.Screen != "" {
				t.Errorf("run_command_output = %+v, want nothing of the user", output)
			}
			if output := desk.run(t, "ls"); output.Status != mcp.StatusUserInControl {
				t.Errorf("run_command = %+v, want the user in control", output)
			}
		}
		desk.enter(t, "last")
		desk.expect(t, "read last\r\n")
		if screen := desk.observer.Output(); strings.Count(screen, "read ") != 2 || strings.Contains(screen, "got a signal") {
			t.Errorf("screen = %q, want the program to get the two lines alone", screen)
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

// A line of the user can wait in the terminal of the server. The shell takes it
// right after its prompt, so not every prompt is a clean one.
func TestTakeoverNeverTypesIntoAProgramOfTheUser(t *testing.T) {
	const catches = "cat -v > /tmp/typed\r"
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for name, tc := range map[string]struct{ setup, agent, typed string }{
			"under a command of the agent": {"true", "echo started; sleep 0.3", catches},
			"two lines at once":            {"true", "echo started", "sleep 0.3\r" + catches},
			"without bracketed paste":      {pasteOff[user], "echo started; sleep 0.3", "\r\r" + catches},
			"a line that is not whole":     {pasteOff[user], "echo started; sleep 0.3", "cat -v > \\\r/tmp/typed\r"},
			"hooks that change each time":  {hooksGone[user], "echo started; sleep 0.3", "sleep 0.3\r" + catches},
		} {
			t.Run(name, func(t *testing.T) {
				server.Exec(t.Context(), t, "rm", "-f", "/tmp/typed")
				desk := login(t, server, user)
				desk.expectRun(t, tc.setup, "", 0)
				status := desk.start(t, tc.agent)
				desk.expect(t, "started\r\n")
				desk.press(t, tc.typed)
				<-status
				desk.tryUntilTheProgramRuns(t, server)
				if err := desk.agents.HandBack(desk.id); !errors.Is(err, session.ErrPromptNotClean) {
					t.Errorf("HandBack() error = %v, want it refused", err)
				}
				desk.press(t, "\x04")
				check(t, WaitFor(t.Context(), "what the program got", func(ctx context.Context) error {
					got, err := docker(ctx, "exec", server.container, "cat", "/tmp/typed")
					if err != nil || got != "" {
						return fmt.Errorf("got %q, %w", got, err)
					}
					return nil
				}))
			})
		}
	})
}

// tryUntilTheProgramRuns has the user press the button and the agent run a
// command over and over. Neither may get to the program.
func (d *commandDesk) tryUntilTheProgramRuns(t *testing.T, server *Server) {
	t.Helper()
	check(t, WaitFor(t.Context(), "cat", func(ctx context.Context) error {
		_ = d.agents.HandBack(d.id)
		output := mcp.RunCommandOutput{}
		d.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: d.id, Command: "true"}, &output)
		if output.Status == mcp.StatusCompleted {
			t.Errorf("run_command = %+v, want nothing to run", output)
		}
		_, err := docker(ctx, "exec", server.container, "pgrep", "-x", "cat")
		return err
	}))
}

// pasteOff has the line editor of each shell say no more when it reads.
var pasteOff = map[string]string{
	PasswordUser: "bind 'set enable-bracketed-paste off'", ZshUser: "unset zle_bracketed_paste",
}

// hooksGone removes what marks the start of a line, again at every prompt.
var hooksGone = map[string]string{
	PasswordUser: `PROMPT_COMMAND="PS0='x'"`, ZshUser: "gone() { preexec_functions=(); }; precmd_functions+=(gone)",
}

// The line of the user meets the end of the command and the next prompt at
// another point each time, and both sides act at once.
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
			desk.tryUntilTheProgramRuns(t, server)
			if desk.agents.HandBack(desk.id) == nil {
				t.Error("the terminal was handed back under the program of the user")
			}
			desk.press(t, "\x04")
			desk.handBack(t)
			desk.expectRun(t, "cat "+file, "", 0)
		}
	})
}

// What the user types may be for the command of the agent, as a password is.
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
				desk.handBack(t)
				output := desk.run(t, "echo next")
				if output.Status != mcp.StatusCompleted || output.Output != "next" || !strings.Contains(output.Screen, "hello ana") {
					t.Errorf("run_command = %+v, want it completed with the screen of the user", output)
				}
			})
		}
	})
}

// Whatever the interface and the agent try meanwhile, what the user runs is as it
// would be without Pegasus.
func TestTakeoverLeavesWhatTheUserRunsAlone(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "cd /tmp && mkdir -p u-"+user+" && cd u-"+user, "", 0)
		for _, line := range []string{
			"SECONDS=0; sleep 2 & wait; echo waited $((SECONDS > 1)) $? > wait",
			"for i in 1 2 3; do sleep 0.3; echo $i; done > loop",
			"exec 3>&1 > shell; echo mine; sleep 0.3; false",
			"echo code $?; exec 1>&3 3>&-",
			"{ sleep 0.3; echo both; } > group 2>&1",
		} {
			desk.press(t, line+"\r")
			for step := range 5 {
				_ = desk.agents.HandBack(desk.id)
				check(t, desk.sessions.Resize(desk.id, ssh.WindowSize{Columns: 90 + step, Rows: 30}))
				desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "true"}, &mcp.RunCommandOutput{})
			}
			desk.press(t, "k") // the agent may have got the terminal at a clean prompt
			desk.press(t, "\x15")
		}
		desk.handBack(t)
		desk.expectRun(t, "head wait loop shell group", "==> wait <==\nwaited 1 0\n\n==> loop <==\n1\n2\n3\n\n"+
			"==> shell <==\nmine\ncode 1\n\n==> group <==\nboth", 0)
	})
}

// After a change of the hooks the next prompt is not clean, and the one after an
// empty line is.
func TestTakeoverEndsWithAnEmptyLineAfterAChangeOfTheHooks(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		change := map[string]string{PasswordUser: "PS0=x", ZshUser: "preexec_functions=()"}[user]
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		desk.press(t, change+"\r")
		check(t, WaitFor(t.Context(), "the prompt", func(context.Context) error {
			var refused *session.HandBackError
			if err := desk.agents.HandBack(desk.id); !errors.As(err, &refused) || refused.Block != session.BlockPromptUnknown {
				return fmt.Errorf("HandBack() error = %w, want %q", err, session.BlockPromptUnknown)
			}
			return nil
		}))
		desk.press(t, "\r")
		desk.handBack(t)
		desk.expectRun(t, "echo back", "back", 0)
		if screen := desk.observer.Output(); strings.Contains(screen, "pegasus") || strings.Contains(screen, "]133;") {
			t.Errorf("the user sees what Pegasus does in %q", screen)
		}
	})
}

// The shell itself tells of the line that waits, at the prompt before it.
func TestTakeoverTellsWhyTheTerminalStays(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		// A slow prompt keeps what it says apart from the line that follows it.
		configure(t, server, user, `PS1='$(sleep 0.2)ready$ '`, `[ -z "$ZSH_VERSION" ] || setopt prompt_subst`)
		desk := login(t, server, user)
		desk.expectRun(t, "echo last output", "last output", 0)
		check(t, WaitFor(t.Context(), "the prompt after it", func(context.Context) error {
			if _, after, _ := strings.Cut(desk.observer.Output(), "\nlast output\r\n"); !strings.Contains(after, "ready$ ") {
				return errors.New("not shown yet")
			}
			return nil
		}))
		desk.press(t, "\r")
		desk.handBack(t)
		blocks := make(chan session.HandBackBlock, 99)
		desk.agents.OnControlChanged(func(changed session.ControlState) { blocks <- changed.Blocked })
		desk.press(t, "sleep 0.3\rsleep 0.3\r")
		for _, want := range []session.HandBackBlock{
			session.BlockCommandRunning, session.BlockLineWaiting, session.BlockCommandRunning, session.NotBlocked,
		} {
			if got := receiveWithin(t, blocks); got != want {
				t.Fatalf("block = %q, want %q", got, want)
			}
		}
	})
}
