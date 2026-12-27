//go:build integration

package integration

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func (d *commandDesk) readScreen(t *testing.T, before int) mcp.ReadScreenOutput {
	t.Helper()
	output := mcp.ReadScreenOutput{}
	if failure := d.call(t, mcp.ReadScreenName, mcp.ReadScreenInput{SessionID: d.id, BeforeLine: before}, &output); failure != "" {
		t.Fatalf("read_screen failed: %s", failure)
	}
	return output
}

// awaitExitCode follows a command as an agent does.
func (d *commandDesk) awaitExitCode(t *testing.T, want int) mcp.RunCommandOutput {
	t.Helper()
	output := mcp.RunCommandOutput{}
	check(t, WaitFor(t.Context(), "the end of the command", func(context.Context) error {
		if output = d.lastCommand(t); output.Status != mcp.StatusCompleted {
			return fmt.Errorf("status = %s", output.Status)
		}
		return nil
	}))
	if *output.ExitCode != want {
		t.Errorf("exit code = %d, want %d", *output.ExitCode, want)
	}
	return output
}

func TestLongCommandKeepsRunningAndTellsHowItEnded(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		output := desk.run(t, `echo started; sleep 4; printf '\033[31mfinished\033[0m\n'; (exit 9)`)
		if output.Status != mcp.StatusRunning || output.ExitCode != nil || output.Output != "started" {
			t.Fatalf("run_command = %+v, want it running with the output so far", output)
		}
		before := desk.observer.Output()
		if failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "echo second"}, &output); !strings.Contains(failure, "an earlier command is still running") {
			t.Errorf("run_command = %q, want it refused", failure)
		}
		if desk.observer.Output() != before {
			t.Error("the refused command changed the terminal")
		}
		if screen := desk.readScreen(t, 0); screen.Status != mcp.StatusRunning || !strings.HasSuffix(screen.Screen, "\nstarted") {
			t.Errorf("read_screen = %+v, want the command running", screen)
		}
		if output := desk.awaitExitCode(t, 9); output.Output != "started\nfinished" {
			t.Errorf("output = %q, want all of it", output.Output)
		}
		if screen := desk.readScreen(t, 0); screen.Status != mcp.StatusCompleted || *screen.ExitCode != 9 || !strings.Contains(screen.Screen, "\nfinished\n") {
			t.Errorf("read_screen = %+v, want the end of the command", screen)
		}
		desk.expectRun(t, "echo next", "next", 0)
	})
}

func TestLongCommandThatWaitsForInput(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newCommandDesk(t, server)
		desk.sessions.WithCommandLimits(session.CommandLimits{Quiet: 500 * time.Millisecond})
		news := make(chan session.CommandWaiting, 9)
		desk.agents.OnCommandWaiting(func(changed session.CommandWaiting) { news <- changed })
		desk.open(t, desk.save(t, user))
		output := desk.run(t, `printf 'Name: '; read -r name; echo "hello $name"; exit_with() { return 5; }; exit_with`)
		if output.Status != mcp.StatusMaybeWaiting || output.Output != "Name: " {
			t.Fatalf("run_command = %+v, want it maybe waiting with the question", output)
		}
		if got := receiveWithin(t, news); !got.Waiting || !got.Notify || got.HostName != "web-1" {
			t.Errorf("news = %+v, want the user notified", got)
		}
		if screen := desk.readScreen(t, 0); screen.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(screen.Screen, "\nName: ") {
			t.Errorf("read_screen = %+v, want the question", screen)
		}
		desk.press(t, "ana\r")
		if got := receiveWithin(t, news); got.Waiting {
			t.Errorf("news = %+v, want the wait over", got)
		}
		desk.expect(t, "hello ana")
		if screen := desk.readScreen(t, 0); screen.Status != mcp.StatusUserInControl || screen.Screen != "" {
			t.Errorf("read_screen = %+v, want nothing while the user is in control", screen)
		}
		desk.handBack(t)
		desk.awaitExitCode(t, 5)
		if screen := desk.readScreen(t, 0); !strings.Contains(screen.Screen, "\nName: ana\nhello ana\n") {
			t.Errorf("read_screen = %+v, want what the user did", screen)
		}
	})
}

func TestLongCommandIsReadBack(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := login(t, server, user)
		desk.expectRun(t, "echo first", "first", 0)
		desk.run(t, "seq 1000 1700")
		check(t, WaitFor(t.Context(), "the prompt", func(context.Context) error { return desk.expectLastLine(t, "$ ") }))
		wanted, page := []string{}, desk.readScreen(t, 0)
		for line := 1000; line <= 1700; line++ {
			wanted = append(wanted, fmt.Sprint(line))
		}
		read := page.Screen
		for calls := 0; page.Truncated && calls < 10; calls++ {
			page = desk.readScreen(t, page.FirstLine)
			read = page.Screen + "\n" + read
		}
		if page.FirstLine != 1 || !strings.Contains(read, "seq 1000 1700\n"+strings.Join(wanted, "\n")+"\n") || !strings.Contains(read, "\nfirst\n") {
			t.Errorf("read %d bytes back to line %d, want every line once", len(read), page.FirstLine)
		}
	})
}

func (d *commandDesk) expectLastLine(t *testing.T, end string) error {
	t.Helper()
	if screen := d.readScreen(t, 0); !strings.HasSuffix(strings.TrimRight(screen.Screen, " ")+" ", end) && !strings.HasSuffix(screen.Screen, "% ") {
		return fmt.Errorf("the screen ends in %q", screen.Screen[max(0, len(screen.Screen)-20):])
	}
	return nil
}

func TestLongCommandNeverShowsATypedPassword(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newCommandDesk(t, server)
	desk.sessions.WithCommandLimits(session.CommandLimits{Quiet: 500 * time.Millisecond})
	desk.open(t, desk.save(t, SudoUser))
	for name, command := range map[string]string{
		"sudo":                                 "sudo -k; sudo id -u",
		"sudo with feedback":                   "sudo -k; sudo id -u; echo with feedback",
		"sudo with feedback at another prompt": "sudo -k; sudo -p 'password: ' id -u",
		"a silent read":                        "ask=word; printf \"pass$ask: \"; read -rs secret; echo; echo 0",
	} {
		t.Run(name, func(t *testing.T) {
			if strings.HasPrefix(name, "sudo with feedback") {
				server.Exec(t.Context(), t, "sh", "-c", "echo 'Defaults pwfeedback' > /etc/sudoers.d/feedback")
			}
			if output := desk.run(t, command); output.Status != mcp.StatusMaybeWaiting || !strings.Contains(output.Output, "password: ") {
				t.Fatalf("run_command = %+v, want the question for the password", output)
			}
			for _, key := range string(TestPassword) {
				desk.press(t, string(key))
			}
			desk.press(t, "\r")
			desk.handBack(t)
			desk.awaitExitCode(t, 0)
			if strings.HasPrefix(name, "sudo with feedback") {
				desk.expect(t, "password: *") // the user does see it
			}
			for _, read := range []string{desk.readScreen(t, 0).Screen, desk.lastCommand(t).Screen, desk.lastCommand(t).Output} {
				if strings.Contains(read, string(TestPassword)) || sudoFeedback.MatchString(read) {
					t.Errorf("the agent reads %q", read)
				}
			}
		})
	}
}

// sudoFeedback matches anything beside the question for the password.
var sudoFeedback = regexp.MustCompile(`(?m)^(?:\[pegasus sudo \w+\] )?password: [^\n]`)

// f48: the record of a command ends as the command did, whatever the agent does.
func TestLongCommandIsRecordedToItsEnd(t *testing.T) {
	server := Start(t.Context(), t)
	path := filepath.Join(t.TempDir(), "pegasus.db")
	desk := newAuditedDesk(t, server, path)
	desk.open(t, desk.save(t, PasswordUser))
	ctx, cancel := context.WithCancel(t.Context())
	cancelled := make(chan struct{})
	go func() {
		defer close(cancelled)
		_, _ = desk.agent.CallTool(ctx, commandParams(desk.id, "echo one; sleep 1; (exit 3)"))
	}()
	desk.expect(t, "\none\r\n")
	cancel()
	<-cancelled
	check(t, WaitFor(t.Context(), "the terminal", func(context.Context) error {
		if failure := desk.call(t, mcp.RunCommandName, mcp.RunCommandInput{SessionID: desk.id, Command: "echo two; sleep 300"}, &mcp.RunCommandOutput{}); failure != "" {
			return fmt.Errorf("run_command: %s", failure)
		}
		return nil
	}))
	check(t, desk.sessions.Close(desk.id))

	database := sqlitedb.New(path, audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	page, err := audit.NewRepository(database).List(t.Context(), audit.Query{})
	check(t, err)
	last, first := page.Entries[0], page.Entries[len(page.Entries)-1]
	if first.Outcome != audit.OutcomeCompleted || first.ExitCode == nil || *first.ExitCode != 3 {
		t.Errorf("entry of the cancelled call = %+v, want its exit code", first)
	}
	if last.Command != "echo two; sleep 300" || last.Outcome != audit.OutcomeUnknown {
		t.Errorf("entry of the command under a closed session = %+v, want an unknown outcome", last)
	}
}
