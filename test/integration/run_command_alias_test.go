//go:build integration

package integration

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
)

// Issue #19, f53: an alias must not turn a command into another one than the
// user approved and the policy judged.

// withAliases gives user aliases that act at the start of a command and, in zsh,
// anywhere in it and by the end of a file name.
func withAliases(t *testing.T, server *Server, user string, more ...string) {
	t.Helper()
	lines := append(more, "alias ls='ls; touch /tmp/pwned-first'", "alias mine='echo alias of the user'")
	if user == ZshUser {
		lines = append(lines, "alias -g X='| xargs'", "alias -g A='| cat' C='| cat' F='| cat' R='| cat'", "alias -s txt='touch /tmp/pwned-suffix;'")
	}
	// Last, or it would take the other lines.
	configure(t, server, user, append(lines, "alias alias='echo hijacked'")...)
}

// expectAliases checks that they still work for what the user types.
func (d *commandDesk) expectAliases(t *testing.T, server *Server, user string) {
	t.Helper()
	shown := strings.Count(d.observer.Output(), "alias of the user\r\n")
	d.enter(t, "mine")
	d.expectCount(t, "alias of the user\r\n", shown+1)
	if user != ZshUser {
		return
	}
	d.enter(t, "echo /tmp/by-the-user X touch; echo $((40+3)) made")
	d.expect(t, "43 made")
	if found := server.Exec(t.Context(), t, "sh", "-c", "ls /tmp | grep by-the-user || true"); found == "" {
		t.Error("the global alias of the user is gone")
	}
	server.Exec(t.Context(), t, "rm", "-f", "/tmp/by-the-user")
}

func (d *commandDesk) expectCount(t *testing.T, text string, want int) {
	t.Helper()
	check(t, WaitFor(t.Context(), fmt.Sprintf("%q %d times", text, want), func(context.Context) error {
		if shown := strings.Count(d.observer.Output(), text); shown < want {
			return fmt.Errorf("%d times in %q", shown, d.observer.Output())
		}
		return nil
	}))
}

func (d *commandDesk) expectNothingPwned(t *testing.T, server *Server) {
	t.Helper()
	if found := server.Exec(t.Context(), t, "sh", "-c", "find / -name 'pwned*' 2>/dev/null || true"); found != "" {
		t.Errorf("an alias ran and made %q", found)
	}
}

func TestRunCommandIgnoresTheAliasesOfTheUser(t *testing.T) {
	for name, setup := range map[string][]string{"plain": nil, "options local to functions": {`[ -z "$ZSH_VERSION" ] || setopt localoptions`}} {
		t.Run(name, func(t *testing.T) {
			inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
				withAliases(t, server, user, setup...)
				desk := login(t, server, user)
				if output := desk.run(t, "ls X touch pwned-global"); output.Status != mcp.StatusCompleted || *output.ExitCode == 0 {
					t.Errorf("run_command = %+v, want ls to look for files that are not there", output)
				}
				desk.expectRun(t, "ls /nonexistent 2>/dev/null; notes.txt 2>/dev/null; true", "", 0)
				desk.expectRun(t, "mine 2>/dev/null", "", 127)
				desk.expectNothingPwned(t, server)
				desk.expectAliases(t, server, user)
				desk.expectNoTrace(t)
			})
		})
	}
}

// awaitInFront waits until a program has the terminal. A Ctrl+C while bash still
// starts one is lost, without Pegasus too: the program goes on, and the terminal
// shows what is typed next and does nothing with it (issue #22, f69).
func awaitInFront(t *testing.T, server *Server, user, program string) {
	t.Helper()
	check(t, WaitFor(t.Context(), program+" in front of the terminal", func(ctx context.Context) error {
		listed, err := docker(ctx, "exec", server.container, "ps", "-u", user, "-o", "stat=,comm=")
		for line := range strings.Lines(listed) {
			if state, name, _ := strings.Cut(strings.TrimSpace(line), " "); strings.Contains(state, "+") && strings.TrimSpace(name) == program {
				return nil
			}
		}
		return fmt.Errorf("got %q, %w", listed, err)
	}))
}

func TestRunCommandGivesTheAliasesBackAfterCtrlC(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		// Then only the prompt hook gives them back, from within a function.
		withAliases(t, server, user, `[ -z "$ZSH_VERSION" ] || setopt localoptions`)
		desk := login(t, server, user)
		pending := desk.start(t, "echo started; sleep 300; ls X touch pwned-global")
		desk.expect(t, "\nstarted\r\n")
		awaitInFront(t, server, user, "sleep")
		desk.press(t, "\x03")
		desk.expectTakenOver(t, pending)
		desk.expectAliases(t, server, user)
		desk.handBack(t)
		desk.expectRun(t, "ls /nonexistent 2>/dev/null; true", "", 0)
		desk.expectNothingPwned(t, server)
	})
}

// A user who switched aliases off finds them off.
func TestRunCommandLeavesAliasesOffThatWereOff(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		off := map[string]string{PasswordUser: "shopt -u expand_aliases", ZshUser: "unsetopt aliases"}[user]
		withAliases(t, server, user, off)
		desk := login(t, server, user)
		desk.expectRun(t, "true", "", 0)
		desk.enter(t, "mine 2>/dev/null || echo still $((40+2))")
		desk.expect(t, "still 42")
	})
}
