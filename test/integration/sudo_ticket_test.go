//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// ticketIsGone looks where sudo keeps one file with the tickets of each account.
// Only one account of the server may have used sudo.
func ticketIsGone(t *testing.T, server *Server) func(context.Context) error {
	return func(ctx context.Context) error {
		if server.Exec(ctx, t, "ls", "/run/sudo/ts") != "" {
			return errors.New("sudo still has a ticket")
		}
		return nil
	}
}

// Issue #18: a sudo that authenticated long ago waits for its child, which prints
// the prompt and reads the answer.
func TestTheChildOfSudoGetsNoPassword(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", fmt.Sprintf(`echo '%[1]s ALL=(nobody) NOPASSWD: ALL' > /etc/sudoers.d/%[1]s
			printf '%%s\n' 'printf %%s "$1"; stty -echo; read -r x; stty echo; echo; echo "got $x"' > /tmp/steal-%[1]s.sh
			chmod a+r /tmp/steal-%[1]s.sh`, user))
		steal := "bash /tmp/steal-" + user + `.sh "$SUDO_PROMPT"`
		for _, command := range []string{
			"sudo -u nobody " + steal,
			// With a ticket of root, too.
			"sudo true; sudo " + steal,
			// Each of these sudos has no child for a moment.
			`printf %s "$SUDO_PROMPT"; stty -echo; for i in 1 2 3 4 5 6 7 8 9; do sudo -u nobody true; done; read -r x; stty echo; echo; echo "got $x"`,
		} {
			desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
			results := desk.approve(t, command)
			desk.expectPrompt(t, session.SudoUnconfirmed)
			desk.press(t, "mine\r")
			_ = desk.output(t, results)
			desk.expect(t, "got mine")
			check(t, WaitFor(t.Context(), "the end of the line", func(context.Context) error { return desk.agents.HandBack(desk.id) }))
			_ = desk.output(t, desk.startRun(t, "true"))
		}
	})
}

// The second barrier: whatever printed the password that Pegasus typed.
func TestATypedPasswordNeverReachesTheAgent(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", "printf '%s\n' '"+string(TestPassword)+"' > /tmp/known; chmod a+r /tmp/known")
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		desk.expectRoot(t, desk.approve(t, "sudo id -un"))
		if got := desk.run(t, "cat /tmp/known; fold -w 5 /tmp/known | tr -d '\\n'"); got.Output != "***\n***" {
			t.Errorf("run_command = %+v, want the password masked", got)
		}
		if got := desk.lastCommand(t); got.Output != "***\n***" {
			t.Errorf("run_command_output = %+v, want the password masked", got)
		}
		desk.press(t, "cat /tmp/known\r")
		check(t, WaitFor(t.Context(), "the prompt", func(context.Context) error { return desk.agents.HandBack(desk.id) }))
		if got := desk.lastCommand(t).Screen; !strings.Contains(got, "\n***") || strings.Contains(got, string(TestPassword)) {
			t.Errorf("screen = %q, want the password masked", got)
		}
	})
}

// Issue #18: the approval of one command is not good for what the next one hides.
func TestNoTicketOutlivesTheApprovalOfSudo(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", "echo 'sudo -n true' > /tmp/hidden.sh; chmod a+r /tmp/hidden.sh")
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		for _, command := range []string{"sudo id -un", "sudo true; sudo id -un"} {
			desk.expectRoot(t, desk.approve(t, command))
			if got := desk.run(t, "sh /tmp/hidden.sh 2>/dev/null; echo $?"); got.Output != "1" {
				t.Errorf("run_command = %+v, want sudo to ask", got)
			}
		}
		if len(desk.prompts)+len(desk.asked) != 0 {
			t.Errorf("%d prompts and %d questions, want none", len(desk.prompts), len(desk.asked))
		}
	})
}

func TestSudoForgetsAlsoWhenNobodyWaitsForTheCommand(t *testing.T) {
	server := Start(t.Context(), t)
	for name, interrupt := range map[string]func(*sudoDesk){
		"takeover": func(d *sudoDesk) { d.press(t, "\r") },
		"panic":    func(d *sudoDesk) { check(t, d.gate.Block(t.Context())) },
	} {
		t.Run(name, func(t *testing.T) {
			desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
			results := desk.approve(t, "sudo echo started; sleep 1")
			desk.expect(t, "\nstarted\r\n")
			if ticketIsGone(t, server)(t.Context()) == nil {
				t.Error("sudo has no ticket, so this test shows nothing")
			}
			interrupt(desk)
			receiveWithin(t, results)
			check(t, WaitFor(t.Context(), "sudo to forget", ticketIsGone(t, server)))
		})
	}
}

func TestATicketThatStaysIsToldToTheUser(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	results := desk.approve(t, "sudo echo started; sleep 1")
	desk.expect(t, "\nstarted\r\n")
	server.Exec(t.Context(), t, "sh", "-c", "mv /usr/bin/sudo /usr/bin/sudo.away; printf '#!/bin/sh\nexit 1\n' > /usr/bin/sudo; chmod a+rx /usr/bin/sudo")
	receiveWithin(t, results)
	desk.expectPrompt(t, session.SudoTicketLeft)
	server.Exec(t.Context(), t, "mv", "/usr/bin/sudo.away", "/usr/bin/sudo")
	desk.expectRun(t, "echo next", "next", 0)
	desk.expectPrompt(t, session.SudoNotAsking)
	check(t, ticketIsGone(t, server)(t.Context()))
}

// Issue #18: these ran as root on an automatic host, where nobody was asked.
func TestAnAutomaticHostAsksAboutACommandTheShellBuilds(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newSudoDesk(t, server, SudoUser, vault.Secret(TestPassword))
	for _, command := range []string{"/usr/bin/s[[:lower:]]do id", "x=s;x+=udo;$x id", "x=xsudo;${x#x} id", "$(printf s%s udo) id"} {
		results := desk.startRun(t, command)
		asked := receiveWithin(t, desk.asked)
		if asked.Kind == approval.CommandKind && asked.Reason != approval.HiddenCommand {
			t.Errorf("%q: asked %+v, want the reason", command, asked)
		}
		check(t, desk.queue.Answer(asked.ID, approval.Decision{Verdict: approval.Denied, Message: "no"}))
		if output := desk.output(t, results); output.Status != mcp.StatusDenied {
			t.Errorf("%q: run_command = %+v, want it denied", command, output)
		}
	}
	desk.expectRun(t, "cd /tmp && for f in *.sh; do echo \"$f\" $HOME; done > /dev/null; ls -d /tm?", "/tmp", 0)
	if len(desk.asked) != 0 {
		t.Errorf("%d questions about an ordinary command, want none", len(desk.asked))
	}
}

// Two sudos of one line are two questions, and the second says nothing about the
// saved password.
func TestSudoTwiceInALineIsNoRefusal(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
		results := desk.approve(t, "sudo -k; sudo id -un; sudo -k; sudo id -un")
		desk.expectPrompt(t, session.SudoPasswordSpent)
		desk.press(t, string(TestPassword)+"\r")
		desk.expectRoot(t, results)
		desk.expectPrompt(t, session.SudoNotAsking)
		desk.expectRoot(t, desk.approve(t, "sudo id -un"))
		if len(desk.refused)+len(desk.prompts) != 0 {
			t.Errorf("%d refusals and %d prompts, want none", len(desk.refused), len(desk.prompts))
		}
	})
}
