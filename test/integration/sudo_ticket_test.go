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
			`printf %s "$SUDO_PROMPT"; stty -echo; for i in 1 2 3 4 5 6 7 8 9; do sudo -u nobody true; done; touch "/tmp/asks-$USER"; read -r x; stty echo; echo; echo "got $x"`,
		} {
			desk := newSudoDesk(t, server, user, vault.Secret(TestPassword))
			results := desk.approve(t, command)
			if strings.HasPrefix(command, "sudo true;") {
				desk.typesSudoPassword(t)
			}
			desk.expectPrompt(t, session.SudoUnconfirmed)
			if strings.Contains(command, "/tmp/asks-") {
				// A sudo that still runs takes what is typed away from read.
				check(t, WaitFor(t.Context(), "the last sudo to end", func(ctx context.Context) error {
					_, err := docker(ctx, "exec", server.container, "test", "-e", "/tmp/asks-"+user)
					return err
				}))
			}
			desk.press(t, "mine\r")
			_ = desk.output(t, results)
			desk.expect(t, "got mine")
			desk.handBack(t) // with Ctrl+C: a program took the line (issue #20)
			_ = desk.output(t, desk.startRun(t, "true"))
		}
	})
}

// typesSudoPassword is the user answering the sudo of a line with more in it.
func (d *sudoDesk) typesSudoPassword(t *testing.T) {
	t.Helper()
	d.expectPrompt(t, session.SudoNotAlone)
	d.press(t, string(TestPassword)+"\r")
	d.expectPrompt(t, session.SudoNotAsking)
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
			results := desk.approve(t, command)
			if command != "sudo id -un" {
				desk.typesSudoPassword(t)
			}
			desk.expectRoot(t, results)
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
			results := desk.approve(t, "sudo sh -c 'echo started; sleep 1'")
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
	results := desk.approve(t, "sudo sh -c 'echo started; sleep 1'")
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
// The desk has no NewAutoModeApprover, so what the gates ask reaches the queue here.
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
		desk.typesSudoPassword(t)
		desk.typesSudoPassword(t)
		desk.expectRoot(t, results)
		desk.expectRoot(t, desk.approve(t, "sudo id -un"))
		if len(desk.refused)+len(desk.prompts) != 0 {
			t.Errorf("%d refusals and %d prompts, want none", len(desk.refused), len(desk.prompts))
		}
	})
}

// Issues #18 and #20: a call that returned because its command fell silent. sudo is
// answered, followed and made to forget all the same, and tells the user once.
func TestSudoThatOutlivesItsCallIsFollowedToItsEnd(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "sh", "-c", "echo 'Defaults pwfeedback' > /etc/sudoers.d/feedback")
	for name, saved := range map[string]vault.Secret{"saved": vault.Secret(TestPassword), "typed by the user": ""} {
		t.Run(name, func(t *testing.T) {
			desk, ends := newSudoDesk(t, server, SudoUser, saved).quietly(t), newCue(server)
			news := make(chan session.CommandWaiting, 9)
			desk.agents.OnCommandWaiting(func(changed session.CommandWaiting) { news <- changed })
			results := desk.approve(t, "sudo sh -c 'id -un; "+ends.awaited()+"; exit 3'")
			if saved == "" {
				if got := receiveWithin(t, desk.prompts); got.State != session.SudoPasswordMissing || !got.Notify {
					t.Errorf("announced %+v, want the user notified", got)
				}
			}
			desk.expectWaiting(t, results, map[bool]string{true: "] password: ", false: "] password: \nroot"}[saved == ""])
			if got := desk.expectNews(t, news); !got.Waiting || got.Notify != (saved != "") {
				t.Errorf("news = %+v, want a notice only without one of sudo", got)
			}
			if saved == "" {
				for _, key := range string(TestPassword) + "\r" {
					desk.press(t, string(key))
				}
			}
			ends.give(t)
			output := desk.awaitExitCode(t, 3)
			for _, read := range []string{output.Output, desk.readScreen(t, 0).Screen} {
				if !strings.Contains(read, "] password: \nroot") || sudoFeedback.MatchString(read) || strings.Contains(read, string(TestPassword)) {
					t.Errorf("the agent reads %q, want nothing on the line of the password", read)
				}
			}
			check(t, WaitFor(t.Context(), "sudo to forget", ticketIsGone(t, server)))
		})
	}
}

// hiddenSudo is a script that nobody is asked about, and that tells whether it could
// become root without a password.
const hiddenSudo = "sh /tmp/hidden.sh 2>/dev/null; echo root-$?"

// usesSudo has the user type their password in the terminal, which the script then
// needs no more.
func (d *panicDesk) usesSudo(t *testing.T, round int) {
	t.Helper()
	d.press(t, fmt.Sprintf("echo round-$((%[1]d+40)); sudo -k; sudo echo unlocked-$((%[1]d+60)); echo over-$((%[1]d+70))\r", round))
	d.expect(t, fmt.Sprintf("round-%d\r\n[pegasus sudo", round+40))
	d.press(t, string(TestPassword)+"\r")
	// Until sudo has ended, it takes what is typed away from the shell.
	d.expect(t, fmt.Sprintf("unlocked-%d\r\nover-%d\r\n", round+60, round+70))
	d.press(t, fmt.Sprintf("%s-$((%d+50))\r", hiddenSudo, round))
	d.expect(t, fmt.Sprintf("root-0-%d", round+50))
}

// Issue #22: whoever hands a terminal over hands over no root with it, the first time
// and every other time.
func TestTheSudoOfTheUserEndsWhenTheyHandTheTerminalOver(t *testing.T) {
	inBashAndZshWithSudo(t, func(t *testing.T, server *Server, user string) {
		server.Exec(t.Context(), t, "sh", "-c", "echo 'sudo -n true' > /tmp/hidden.sh; chmod a+r /tmp/hidden.sh")
		shared := newSharedTabDesk(t, server, user)
		opened := newSudoDesk(t, server, user, "")
		shared.usesSudo(t, 0)
		shared.getsTab(t)
		for name, desk := range map[string]*panicDesk{"shared": shared.panicDesk, "of the agent": opened.panicDesk} {
			for round := range 2 {
				desk.usesSudo(t, round+1)
				desk.handBack(t)
				if got := desk.run(t, hiddenSudo); got.Output != "root-1" {
					t.Errorf("run_command in the tab %s = %+v, want sudo to ask", name, got)
				}
			}
		}
		if len(shared.asked)+len(opened.asked) != 0 {
			t.Errorf("%d questions, want none", len(shared.asked)+len(opened.asked))
		}
	})
}

// stuckStartup keeps the second channel from running anything, and leaves terminals alone.
const stuckStartup = `case $- in *i*) ;; *) exec sleep 600;; esac`

// Issue #22: "sudo -K" never ran, and the script of the agent was root without a question.
func TestEveryCommandIsAskedAboutWhileSudoCannotForget(t *testing.T) {
	server := Start(t.Context(), t)
	server.Exec(t.Context(), t, "sh", "-c", "echo 'sudo -n true' > /tmp/hidden.sh; chmod a+r /tmp/hidden.sh")
	desk := newSudoDesk(t, server, SudoUser, "")
	_ = desk.run(t, "true") // the shell is ready then
	desk.usesSudo(t, 1)
	startup := func(lines string) {
		server.Exec(t.Context(), t, "sh", "-c", `printf '%s\n' "$1" > /home/`+SudoUser+"/.bashrc", "sh", lines)
	}
	startup(stuckStartup)
	desk.handBack(t)
	for _, verdict := range []approval.Verdict{approval.Denied, approval.Approved} {
		results := desk.startRun(t, hiddenSudo)
		asked := receiveWithin(t, desk.asked)
		if asked.Kind != approval.CommandKind || asked.Reason != approval.SudoTicketLeft {
			t.Errorf("asked %+v, want the reason %q", asked, approval.SudoTicketLeft)
		}
		check(t, desk.queue.Answer(asked.ID, approval.Decision{Verdict: verdict, Message: "no"}))
		output := desk.output(t, results)
		if verdict == approval.Denied && output.Status != mcp.StatusDenied {
			t.Errorf("run_command = %+v, want it denied", output)
		}
		if verdict == approval.Approved && output.Output != "root-0" {
			t.Errorf("run_command = %+v, want the ticket still there, or this test shows nothing", output)
		}
	}
	startup("")
	if got := desk.run(t, hiddenSudo); got.Output != "root-1" || len(desk.asked) != 0 {
		t.Errorf("run_command = %+v with %d questions, want sudo to ask for the password", got, len(desk.asked))
	}
}
