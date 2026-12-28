//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// These tests are about which prompts a terminal can be handed back at.

// The line of the user meets the end of the command and the next prompt at
// another point each time, and both sides act at once. The shell can be slow to
// draw a prompt it already told about, and the network slow to carry the line
// (issue #20, f64).
func TestTakeoverMeetsThePromptAtAnyMoment(t *testing.T) {
	const slowPrompt = `PS1='$(sleep 0.3)ready$ '`
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for name, tc := range map[string]struct {
			startup string
			latency time.Duration
			rounds  int
			step    time.Duration
		}{
			"at once":                      {"true", 0, 25, 2 * time.Millisecond},
			"slow prompt":                  {slowPrompt, 0, 5, 20 * time.Millisecond},
			"slow network":                 {"true", 60 * time.Millisecond, 5, 80 * time.Millisecond},
			"slow prompt and slow network": {slowPrompt, 60 * time.Millisecond, 5, 80 * time.Millisecond},
		} {
			t.Run(name, func(t *testing.T) {
				configure(t, server, user, tc.startup, `[ -z "$ZSH_VERSION" ] || setopt prompt_subst`)
				desk := login(t, server.behindSlowNetwork(t, tc.latency), user)
				desk.expectRun(t, "echo ready", "ready", 0)
				for round := range tc.rounds {
					file := fmt.Sprintf("/tmp/at-%s-%d-%s", user, round, strings.ReplaceAll(name, " ", "-"))
					status := desk.start(t, "sleep 0.02")
					time.Sleep(time.Duration(round) * tc.step)
					desk.press(t, "cat -v > "+file+"\r")
					<-status
					desk.tryUntilTheProgramRuns(t, server, "\r")
					if desk.agents.HandBack(desk.id) == nil {
						t.Error("the terminal was handed back under the program of the user")
					}
					desk.press(t, "\x04")
					desk.handBack(t)
					desk.expectOnlyEnters(t, file)
				}
			})
		}
	})
}

// f64: Ctrl+G brings a prompt all by itself in zsh, and that is not the one after
// the line that follows it on a slow network.
func TestTakeoverAfterAKeyThatShowsAPrompt(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server.behindSlowNetwork(t, 60*time.Millisecond), user)
		desk.expectRun(t, "echo ready", "ready", 0)
		for round := range 8 {
			file := fmt.Sprintf("/tmp/ctrl-g-%s-%d", user, round)
			desk.press(t, "\x07")
			time.Sleep(time.Duration(20+3*round) * time.Millisecond)
			desk.press(t, "cat -v > "+file+"\r")
			desk.tryUntilTheProgramRuns(t, server, "\r")
			desk.press(t, "\x04")
			desk.handBack(t)
			desk.expectOnlyEnters(t, file)
		}
	})
}

// f64: the user is at the second line of a command, where Enter goes on with it.
// The command of the agent would complete the line.
func TestTakeoverNeverCompletesALineOfTheUser(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		for name, setup := range map[string]string{"with bracketed paste": "true", "without": pasteOff[user]} {
			t.Run(name, func(t *testing.T) {
				desk := login(t, server, user)
				desk.expectRun(t, setup, "", 0)
				status := desk.start(t, "echo started; sleep 0.3")
				desk.expect(t, "started\r\n")
				desk.press(t, "touch /tmp/half-"+user+" &&\r")
				<-status
				for range 20 {
					if desk.agents.HandBack(desk.id) == nil {
						t.Error("the terminal was handed back in the middle of a line")
					}
					desk.press(t, "\r")
					desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "true"}, &mcp.RunCommandOutput{})
				}
				desk.press(t, "\x03")
				desk.handBack(t)
				desk.expectRun(t, "ls /tmp/half-"+user+" 2>/dev/null; echo none", "none", 0)
			})
		}
	})
}

// f64: a key can start a program with no line entered.
func TestTakeoverNeverTypesIntoAProgramThatAKeyStarted(t *testing.T) {
	bindings := map[string][]string{
		PasswordUser: {`bind -x '"\C-t": cat -v > /tmp/typed'`},
		ZshUser:      {"reads() { cat -v > /tmp/typed < /dev/tty; }", "zle -N reads", "bindkey '^T' reads"},
	}
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "rm", "-f", "/tmp/typed")
		configure(t, server, user, bindings[user]...)
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		desk.press(t, "\x14")
		desk.tryUntilTheProgramRuns(t, server, "")
		for range 10 {
			desk.expectNotHandedBack(t, session.BlockPromptOutdated)
		}
		server.Exec(t.Context(), t, "pkill", "-x", "cat")
		time.Sleep(100 * time.Millisecond)
		desk.expectNotHandedBack(t, session.BlockPromptOutdated) // the end of a widget shows no new prompt
		desk.handBack(t)
		desk.expectRun(t, "cat /tmp/typed", "", 0)
	})
}

// f65: the prompt that Pegasus knows never comes back, and the banner says so.
func TestTakeoverOfAShellThatLostItsHooks(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		shell := map[string]string{PasswordUser: "bash", ZshUser: "zsh"}[user]
		gone := map[string]string{PasswordUser: "PROMPT_COMMAND=", ZshUser: "precmd_functions=()"}[user]
		for name, lines := range map[string][]string{
			"exec": {"exec " + shell}, "startup files loaded again": {gone, "true"},
		} {
			t.Run(name, func(t *testing.T) {
				desk := login(t, server, user)
				desk.expectRun(t, "echo ready", "ready", 0)
				for _, line := range lines {
					desk.press(t, line+"\r")
				}
				desk.awaitBlock(t, session.BlockOtherPrompt)
			})
		}
	})
}

// f65: what marks the start of a line starts no process.
func TestTakeoverLeavesTheTrapsOfTheUserAlone(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		desk.enter(t, "trap 'echo a child ended' CHLD")
		for range 5 {
			desk.enter(t, ":")
			desk.enter(t, "")
		}
		desk.enter(t, "echo traps $((6*7))")
		desk.expect(t, "traps 42\r\n")
		if screen := desk.observer.Output(); strings.Contains(screen, "\na child ended") {
			t.Errorf("screen = %q, want no child", screen)
		}
	})
}

// After a change of the hooks the next prompt is not clean, and the one after an
// empty line is.
func TestTakeoverEndsWithAnEmptyLineAfterAChangeOfTheHooks(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		// Each change comes with what the user does to have a clean prompt again.
		for _, change := range map[string][][2]string{
			PasswordUser: {
				{"PS0=x", ""}, {"PROMPT_COMMAND+='; true'", ""},
				{"shopt -u promptvars", "shopt -s promptvars"}, {"exec 2>/dev/null", "exec 2>/dev/tty"},
			},
			ZshUser: {{"preexec_functions=()", ""}, {"zmodload -u zsh/zselect", "zmodload zsh/zselect"}},
		}[user] {
			desk.press(t, change[0]+"\r")
			desk.awaitBlock(t, session.BlockPromptUnknown)
			desk.press(t, change[1]+"\r")
			desk.handBackAfterEnter(t)
			desk.expectRun(t, "echo again", "again", 0)
		}
		desk.expectRun(t, "echo back", "back", 0)
		if screen := desk.observer.Output(); strings.Contains(screen, "pegasus") || strings.Contains(screen, "]133;") {
			t.Errorf("the user sees what Pegasus does in %q", screen)
		}
	})
}

// Keys that the shell found waiting at its prompt need not be a line that it runs
// next. When they are not, no other prompt comes by itself, and Ctrl+C brings one,
// as the banner says under takeover.blocked.line_waiting.
func TestTakeoverEndsWithCtrlCAfterKeysThatWereNoLine(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo ready", "ready", 0)
		desk.awaitLineEditor(t)
		desk.press(t, "sleep 0.3\rk\x15")
		desk.awaitBlock(t, session.BlockLineWaiting)
		time.Sleep(300 * time.Millisecond)
		desk.expectNotHandedBack(t, session.BlockLineWaiting)
		desk.press(t, "\x03")
		check(t, WaitFor(t.Context(), "the prompt after Ctrl+C", func(context.Context) error {
			return desk.agents.HandBack(desk.id)
		}))
		desk.expectRun(t, "echo next", "next", 0)
	})
}

// expectOnlyEnters checks that nothing but Enter got to the "cat -v" that wrote
// file. The user of these tests presses Enter at any moment: one that arrives
// while the line editor still reads keeps its carriage return, which cat -v
// writes as ^M. What Pegasus types would show as other characters.
func (d *commandDesk) expectOnlyEnters(t *testing.T, file string) {
	t.Helper()
	d.expectRun(t, `sed 's/\^M//g' `+file+` | tr -d '\n'`, "", 0)
}

func (d *commandDesk) awaitBlock(t *testing.T, want session.HandBackBlock) {
	t.Helper()
	check(t, WaitFor(t.Context(), string(want), func(context.Context) error {
		var refused *session.HandBackError
		if err := d.agents.HandBack(d.id); !errors.As(err, &refused) || refused.Block != want {
			return fmt.Errorf("HandBack() error = %w, want %q", err, want)
		}
		return nil
	}))
}

// awaitLineEditor waits until the shell reads its prompt line itself. Until then the
// terminal edits what is typed: a key and the Ctrl+U after it would be gone before
// the shell can find them waiting. Both shells ask for bracketed paste once they read.
func (d *commandDesk) awaitLineEditor(t *testing.T) {
	t.Helper()
	const starts, stops = "\x1b[?2004h", "\x1b[?2004l"
	check(t, WaitFor(t.Context(), "the line editor", func(context.Context) error {
		screen := d.observer.Output()
		if strings.LastIndex(screen, starts) <= strings.LastIndex(screen, stops) {
			return fmt.Errorf("the terminal shows %q, want %q last", screen, starts)
		}
		return nil
	}))
}

// handBackAfterEnter is a user who presses Enter for as long as the prompt is said
// to be unknown.
func (d *commandDesk) handBackAfterEnter(t *testing.T) {
	t.Helper()
	check(t, WaitFor(t.Context(), "a known prompt", func(context.Context) error {
		err := d.agents.HandBack(d.id)
		var refused *session.HandBackError
		switch {
		case err == nil || !errors.As(err, &refused):
		case refused.Block == session.BlockPromptUnknown:
			d.press(t, "\r")
		case refused.Block == session.BlockPromptOutdated:
			d.press(t, "\x03")
		}
		return err
	}))
}
