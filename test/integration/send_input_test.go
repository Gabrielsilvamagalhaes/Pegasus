//go:build integration

package integration

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// inputDesk is the application on a host that lets the agent run anything without
// asking, with a user who decides about every input by hand.
type inputDesk struct {
	*panicDesk
	queue   *approval.Queue
	asked   chan approval.Pending
	journal *audit.Repository
}

func newInputDesk(t *testing.T, server *Server, user string) *inputDesk {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "audit.db"), audit.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	desk := &inputDesk{
		panicDesk: newPanicDesk(t, server), queue: approval.NewQueue(), asked: make(chan approval.Pending, 99),
		journal: audit.NewRepository(database),
	}
	desk.sessions.WithCommandLimits(session.CommandLimits{Quiet: 500 * time.Millisecond})
	desk.queue.OnAsked(func(pending approval.Pending) { desk.asked <- pending })
	desk.queue.FollowControl(desk.agents)
	desk.agent = connectAgent(t, desk.agents, mcp.Setup{
		Tools: []mcp.Tool{
			mcp.NewOpenSessionTool(desk.agents), mcp.NewRunCommandTool(desk.agents), mcp.NewRunCommandOutputTool(desk.agents),
			mcp.NewReadScreenTool(desk.agents), mcp.NewSendInputTool(desk.agents),
		},
		Gates: []mcp.Gate{
			mcp.NewAuditGate(desk.journal, desk.registry, desk.agents), mcp.NewControlGate(desk.agents),
			mcp.NewPolicyGate(desk.agents, desk.registry, desk.hosts), mcp.NewInputGate(desk.agents, desk.registry, desk.queue),
			mcp.NewApprovalGate(desk.agents, desk.queue),
		},
	})
	id := desk.save(t, user)
	desk.choose(t, id, policy.Automatic)
	desk.open(t, id)
	return desk
}

// waits runs a command that then waits for input with the last line shown.
func (d *inputDesk) waits(t *testing.T, command, lastLine string) {
	t.Helper()
	if output := d.run(t, command); output.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(output.Output, lastLine) {
		t.Fatalf("run_command = %+v, want it waiting at %q", output, lastLine)
	}
}

func (d *inputDesk) send(t *testing.T, text, keys string) <-chan *mcpsdk.CallToolResult {
	t.Helper()
	results := make(chan *mcpsdk.CallToolResult, 1)
	go func() {
		result, _ := d.agent.CallTool(t.Context(), &mcpsdk.CallToolParams{
			Name: string(mcp.SendInputName), Arguments: mcp.SendInputInput{SessionID: d.id, Text: text, Keys: keys},
		})
		results <- result
	}()
	return results
}

func (d *inputDesk) answer(t *testing.T, verdict approval.Verdict) approval.Pending {
	t.Helper()
	asked := receiveWithin(t, d.asked)
	check(t, d.queue.Answer(asked.ID, approval.Decision{Verdict: verdict}))
	return asked
}

// expectStatus returns the fields of the result.
func expectStatus(t *testing.T, results <-chan *mcpsdk.CallToolResult, want mcp.CommandStatus) map[string]any {
	t.Helper()
	result := receiveWithin(t, results)
	fields, _ := result.StructuredContent.(map[string]any)
	if fields["status"] != string(want) {
		t.Errorf("send_input = %v %v, want %s", fields, result.Content, want)
	}
	return fields
}

func (d *inputDesk) expectRefused(t *testing.T, text, keys, reason string) {
	t.Helper()
	failure := d.call(t, mcp.SendInputName, mcp.SendInputInput{SessionID: d.id, Text: text, Keys: keys}, &mcp.RunCommandOutput{})
	if !strings.Contains(failure, reason) || len(d.asked) != 0 {
		t.Errorf("send_input = %q with %d questions, want it refused with %q", failure, len(d.asked), reason)
	}
}

func (d *inputDesk) isWithTheUser(context.Context) error {
	if controls := d.agents.Controls(); len(controls) != 1 || controls[0].Controller != session.ControllerUser {
		return fmt.Errorf("controls = %+v", controls)
	}
	return nil
}

const confirmation = `printf 'Do you want to continue? [y/N] '; read -r answer; echo "installing $answer"; (exit 4)`

func TestSendInputAnswersAConfirmation(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, confirmation, "Do you want to continue? [y/N] ")
		results := desk.send(t, "y", "enter")
		if asked := desk.answer(t, approval.Approved); asked.Kind != approval.InputKind ||
			!strings.HasPrefix(asked.Text, "first\ny\nenter\n1\n"+confirmation+"\n0\n") || !strings.HasSuffix(asked.Text, "continue? [y/N] ") {
			t.Errorf("asked %q, want the input, the command and the question", asked.Text)
		}
		fields := expectStatus(t, results, mcp.StatusCompleted)
		if fmt.Sprint(fields["exit_code"]) != "4" || fields["output"] != "Do you want to continue? [y/N] y\ninstalling y" {
			t.Errorf("send_input = %v, want the echo, the output and the exit code", fields)
		}
		desk.expect(t, "continue? [y/N] y\r\ninstalling y")
		page, err := desk.journal.List(t.Context(), audit.Query{})
		check(t, err)
		if entry := page.Entries[0]; !entry.IsInput || entry.Command != "text: \"y\"\nkeys: \"enter\"" || entry.Outcome != audit.OutcomeCompleted || entry.Decision != "approved" {
			t.Errorf("entry = %+v, want the approved input", entry)
		}
		desk.expectRefused(t, "touch pwned", "enter", "no command of yours is running")
		desk.expectRun(t, "ls", "", 0)
	})
}

func TestSendInputThatIsDeniedTypesNothing(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, confirmation, "continue? [y/N] ")
		results := desk.send(t, "y", "enter")
		desk.answer(t, approval.Denied)
		expectStatus(t, results, mcp.StatusDenied)
		if screen := desk.readScreen(t, 0); screen.Status != mcp.StatusMaybeWaiting || !strings.HasSuffix(screen.Screen, "continue? [y/N] ") {
			t.Errorf("read_screen = %+v, want the question as it was", screen)
		}
		expectStatus(t, desk.send(t, "", "ctrl+c"), mcp.StatusCompleted)
		if len(desk.asked) != 0 {
			t.Error("the user was asked about Ctrl+C")
		}
	})
}

func TestSendInputCtrlCStopsTheCommandAtOnce(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, "echo started; sleep 300", "started")
		fields := expectStatus(t, desk.send(t, "", "ctrl+c"), mcp.StatusCompleted)
		if fmt.Sprint(fields["exit_code"]) != "130" || len(desk.asked) != 0 {
			t.Errorf("send_input = %v with %d questions, want the command stopped", fields, len(desk.asked))
		}
		desk.expectRefused(t, "", "ctrl+c", "no command of yours is running")
		desk.expectRun(t, "echo next", "next", 0)
	})
}

func TestSendInputNeverAnswersAQuestionForASecret(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		for command, lastLine := range map[string]string{
			`printf 'Favourite colour: '; read -rs answer`:               "Favourite colour: ",
			`printf 'Passphrase for the vault: '; read -r answer`:        "vault: ",
			`stty -echo; printf 'Go on? '; read -r answer; stty echo`:    "Go on? ",
			`stty -echo -icanon; printf 'Go on? '; read -r a; stty sane`: "Go on? ",
		} {
			desk.waits(t, command, lastLine)
			desk.expectRefused(t, "hunter2", "enter", "asks for a password or another secret")
			expectStatus(t, desk.send(t, "", "ctrl+c"), mcp.StatusCompleted)
			desk.expectRun(t, "stty sane", "", 0)
			time.Sleep(2 * time.Second) // between two Ctrl+C
		}
		page, err := desk.journal.List(t.Context(), audit.Query{})
		check(t, err)
		for _, entry := range page.Entries {
			if strings.Contains(entry.Command, "hunter2") {
				t.Errorf("entry = %+v, want nothing of the answer", entry)
			}
		}
	})
}

func TestSendInputIsRefusedAtThePromptOfSudo(t *testing.T) {
	server := Start(t.Context(), t)
	desk := newInputDesk(t, server, SudoUser)
	desk.waits(t, "sudo -k; sudo id -u", "] password: ")
	expectStatus(t, desk.send(t, string(TestPassword), "enter"), mcp.StatusAnsweringSudo)
	expectStatus(t, desk.send(t, "", "ctrl+c"), mcp.StatusAnsweringSudo)
	if len(desk.asked) != 0 {
		t.Error("the user was asked about an input for sudo")
	}
}

func TestSendInputIsAskedAgainWhenTheProgramGoesOn(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, `printf 'Keep the logs? '; read -r -t 6 one; printf '\nDelete everything? '; read -r two; echo "one=$one two=$two"`, "logs? ")
		results := desk.send(t, "y", "enter")
		if first := receiveWithin(t, desk.asked); !strings.HasPrefix(first.Text, "first\n") || !strings.HasSuffix(first.Text, "logs? ") {
			t.Errorf("asked %q, want the first question", first.Text)
		}
		if second := desk.answer(t, approval.Approved); !strings.HasPrefix(second.Text, "repeated\n") || !strings.HasSuffix(second.Text, "Delete everything? ") {
			t.Errorf("asked %q, want the second question", second.Text)
		}
		if fields := expectStatus(t, results, mcp.StatusCompleted); !strings.HasSuffix(fields["output"].(string), "\none= two=y") {
			t.Errorf("send_input = %v, want the answer to the second question only", fields)
		}
	})
}

// Issue #21: only the colours change, and Enter would choose another entry.
func TestSendInputIsAskedAgainWhenAnotherEntryIsMarked(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, `printf 'Delete? \033[7m[No]\033[0m [Yes]'; read -r -t 6 one; printf '\rDelete? [No] \033[7m[Yes]\033[0m'; read -r two; echo "end"`, "Delete? [No] [Yes]")
		results := desk.send(t, "", "enter")
		if first := receiveWithin(t, desk.asked); !strings.Contains(first.Text, "\n1\n[No]\n") {
			t.Errorf("asked %q, want [No] marked", first.Text)
		}
		if second := desk.answer(t, approval.Denied); !strings.HasPrefix(second.Text, "repeated\n") || !strings.Contains(second.Text, "\n1\n[Yes]\n") {
			t.Errorf("asked %q, want it again with [Yes] marked", second.Text)
		}
		expectStatus(t, results, mcp.StatusDenied)
	})
}

// The program reads every key by itself and chose the other form of the arrows.
func TestSendInputPressesKeysInAMenu(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, `stty -echo -icanon; printf '\033[?1hMenu'; head -c 4 | od -An -tx1; printf '\033[?1l'; stty sane`, "Menu")
		desk.expectRefused(t, "y", "", "keys without text")
		results := desk.send(t, "", "down enter")
		desk.answer(t, approval.Approved)
		if fields := expectStatus(t, results, mcp.StatusCompleted); !strings.Contains(fields["output"].(string), "1b 4f 42 0") {
			t.Errorf("send_input = %v, want the arrow and Enter", fields)
		}
	})
}

// The limit that the question names: a program that ends without reading the input
// leaves it to the shell. Pegasus then takes the terminal from the agent.
func TestSendInputThatNobodyReadGoesToTheShellAndTheTerminalToTheUser(t *testing.T) {
	inBashAndZsh(t, func(t *testing.T, server *Server, user string) {
		desk := newInputDesk(t, server, user)
		desk.waits(t, "echo started; sleep 4", "started")
		results := desk.send(t, "echo left-over", "enter")
		desk.answer(t, approval.Approved)
		receiveWithin(t, results)
		desk.expect(t, "left-over\r\n")
		check(t, WaitFor(t.Context(), "the user in control", desk.isWithTheUser))
		check(t, WaitFor(t.Context(), "the record", func(ctx context.Context) error {
			page, err := desk.journal.List(ctx, audit.Query{})
			check(t, err)
			if last := page.Entries[0]; !strings.HasPrefix(last.Command, "text: \"echo left-over\"\n") || !strings.HasSuffix(last.Command, "the shell ran it as a command.") {
				return fmt.Errorf("entry = %+v", last)
			}
			return nil
		}))
	})
}
