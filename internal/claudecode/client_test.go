package claudecode_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

const (
	executable = "/opt/pegasus/pegasus"
	beside     = "/opt/pegasus/pegasus-mcp"
	get        = "mcp get pegasus"
	add        = "mcp add --scope user pegasus -- " + beside
	remove     = "mcp remove --scope user pegasus"
)

var errExit = errors.New("exit status 1")

func installed() *claudecodetest.FakeCommandRunner {
	return &claudecodetest.FakeCommandRunner{
		Paths:   map[string]string{"claude": "/bin/claude", beside: beside},
		Replies: map[string]claudecodetest.Reply{},
	}
}

const hint = "\nTo remove this server, run: claude mcp remove \"pegasus\" -s user"

// entry is what `claude mcp get pegasus` prints.
func entry(scope, command, args string) claudecodetest.Reply {
	return claudecodetest.Reply{Output: "pegasus:\n  Scope: " + scope +
		"\n  Status: - Not checked\n  Type: stdio\n  Command: " + command + "\n  Args: " + args + "\n  Environment:\n" + hint}
}

func userEntry(command string) claudecodetest.Reply {
	return entry("User config (available in all your projects)", command, "")
}

func TestRegistrationReadsWhatClaudeAnswers(t *testing.T) {
	for name, test := range map[string]struct {
		reply          claudecodetest.Reply
		state          claudecode.State
		command, scope string
	}{
		"current relay": {userEntry(beside), claudecode.StateRegistered, "", ""},
		// 2.1.358 leaves out the lines that would be empty.
		"no arguments": {
			claudecodetest.Reply{Output: "pegasus:\n  Scope: User config\n  Type: stdio\n  Command: " + beside + "\n" + hint},
			claudecode.StateRegistered, "", "",
		},
		"other path":     {userEntry("/old/pegasus-mcp"), claudecode.StateOtherCommand, "/old/pegasus-mcp", ""},
		"extra argument": {entry("User config", beside, "--x"), claudecode.StateOtherCommand, beside + " --x", ""},
		"web server": {
			claudecodetest.Reply{Output: "pegasus:\n  Scope: User config\n  Type: http\n  URL: https://x.test/mcp"},
			claudecode.StateOtherCommand, "https://x.test/mcp", "",
		},
		"other scope": {
			entry("Enterprise config (managed by your organization)", beside, ""),
			claudecode.StateOtherScope, "", "Enterprise config (managed by your organization)",
		},
		"new scope name": {entry("Galaxy config", beside, ""), claudecode.StateUnknown, "", ""},
		"new format":     {claudecodetest.Reply{Output: "pegasus is here"}, claudecode.StateUnknown, "", ""},
		"no command":     {claudecodetest.Reply{Output: "pegasus:\n  Scope: User config\n  Type: stdio"}, claudecode.StateUnknown, "", ""},
		"not registered": {
			claudecodetest.Reply{Output: `No MCP server named "pegasus".`, Err: errExit},
			claudecode.StateNotRegistered, "", "",
		},
		"broken": {claudecodetest.Reply{Output: "bad config", Err: errExit}, claudecode.StateUnknown, "", ""},
	} {
		t.Run(name, func(t *testing.T) {
			runner := installed()
			runner.Replies[get] = test.reply
			got := claudecode.NewClient(runner, executable).Registration(context.Background())
			if got.State != test.state || got.FoundCommand != test.command || got.FoundScope != test.scope {
				t.Errorf("Registration() = %+v", got)
			}
		})
	}
}

func TestAnUnknownStateKeepsTheOutputAndTheCommandToRun(t *testing.T) {
	runner := installed()
	runner.Replies[get] = claudecodetest.Reply{Output: "bad config", Err: errExit}
	got := claudecode.NewClient(runner, executable).Registration(context.Background())
	if got.Output != "bad config" || got.QueryCommand != "claude mcp get pegasus" || got.Problem == "" {
		t.Errorf("Registration() = %+v, want the failure explained", got)
	}
	if got.ManualCommand != "claude "+add {
		t.Errorf("ManualCommand = %q", got.ManualCommand)
	}
}

func TestOnlyTheEntryOfTheCurrentRelayIsRemoved(t *testing.T) {
	for name, reply := range map[string]claudecodetest.Reply{
		"other path":  userEntry("/old/pegasus-mcp"),
		"other scope": entry("Managed settings", beside, ""),
		"unreadable":  {Output: "?"},
	} {
		runner := installed()
		runner.Replies[get] = reply
		err := claudecode.NewClient(runner, executable).Unregister(context.Background())
		var changed *claudecode.ChangedError
		if !errors.As(err, &changed) || len(runner.Ran) != 1 {
			t.Errorf("%s: Unregister() = %v after %q", name, err, runner.Ran)
		}
	}
}

func TestReplaceRemovesOnlyTheEntryThatWasShown(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry("/old/pegasus-mcp")
	client, ctx := claudecode.NewClient(runner, executable), context.Background()
	var changed *claudecode.ChangedError
	if err := client.Replace(ctx, "/another"); !errors.As(err, &changed) || len(runner.Ran) != 1 {
		t.Fatalf("Replace() = %v after %q", err, runner.Ran)
	}
	runner.Ran = nil
	if err := client.Replace(ctx, "/old/pegasus-mcp"); err != nil {
		t.Fatalf("Replace() error = %v", err)
	}
	want := []string{"/bin/claude " + get, "/bin/claude " + remove, "/bin/claude " + add}
	if !reflect.DeepEqual(runner.Ran, want) {
		t.Errorf("ran %q, want %q", runner.Ran, want)
	}
}

func TestWithoutClaudeTheCommandToRunIsGiven(t *testing.T) {
	runner := installed()
	delete(runner.Paths, "claude")
	got := claudecode.NewClient(runner, executable).Registration(context.Background())
	want := "claude mcp add --scope user pegasus -- " + beside
	if got.CLIFound || got.ManualCommand != want || len(runner.Ran) != 0 {
		t.Errorf("Registration() = %+v; want command %q", got, want)
	}
}

func TestTheRelayInPathIsUsedWhenNoneIsBesideTheApplication(t *testing.T) {
	runner := installed()
	delete(runner.Paths, beside)
	runner.Paths["pegasus-mcp"] = "/home/a user's/pegasus-mcp"
	got := claudecode.NewClient(runner, executable).Registration(context.Background())
	want := `claude mcp add --scope user pegasus -- '/home/a user'\''s/pegasus-mcp'`
	if got.ManualCommand != want {
		t.Errorf("ManualCommand = %q, want %q", got.ManualCommand, want)
	}
}

func TestRegisterAndUnregisterRunTheCommandsOfClaude(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(beside)
	client := claudecode.NewClient(runner, executable)
	ctx := context.Background()
	if err := errors.Join(client.Register(ctx), client.Unregister(ctx)); err != nil {
		t.Fatalf("error = %v", err)
	}
	want := []string{"/bin/claude " + add, "/bin/claude " + get, "/bin/claude " + remove}
	if !reflect.DeepEqual(runner.Ran, want) {
		t.Errorf("ran %q, want %q", runner.Ran, want)
	}
}

func TestAFailedCommandCarriesItsOutput(t *testing.T) {
	runner := installed()
	runner.Replies[add] = claudecodetest.Reply{Output: "already exists", Err: errExit}
	err := claudecode.NewClient(runner, executable).Register(context.Background())
	var failed *claudecode.CommandError
	if !errors.As(err, &failed) || !errors.Is(err, errExit) {
		t.Fatalf("Register() = %v, want a CommandError", err)
	}
	if failed.FailureCode() != "claudecode.command_failed" || failed.FailureParams()["output"] != "already exists" {
		t.Errorf("failure = %s %v", failed.FailureCode(), failed.FailureParams())
	}
}

func TestACommandPastItsDeadlineSaysSo(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(beside)
	runner.Replies[remove] = claudecodetest.Reply{Err: context.DeadlineExceeded}
	err := claudecode.NewClient(runner, executable).Unregister(context.Background())
	var failed *claudecode.CommandError
	if !errors.As(err, &failed) || failed.FailureCode() != "claudecode.timed_out" {
		t.Fatalf("Unregister() = %v, want claudecode.timed_out", err)
	}
}

func TestRemovingWhatIsNotRegisteredSucceeds(t *testing.T) {
	runner := installed()
	runner.Replies[get] = claudecodetest.Reply{Output: `No MCP server named "pegasus".`, Err: errExit}
	if err := claudecode.NewClient(runner, executable).Unregister(context.Background()); err != nil {
		t.Errorf("Unregister() = %v", err)
	}
}

func TestAFailedRemovalIsNotSwallowed(t *testing.T) {
	runner := installed()
	runner.Replies[get] = userEntry(beside)
	runner.Replies[remove] = claudecodetest.Reply{Output: `No MCP server named "pegasus" in user scope`, Err: errExit}
	if err := claudecode.NewClient(runner, executable).Unregister(context.Background()); err == nil {
		t.Error("Unregister() succeeded and removed nothing")
	}
}

func TestMissingProgramsAreNamed(t *testing.T) {
	ctx := context.Background()
	nothing := claudecode.NewClient(&claudecodetest.FakeCommandRunner{}, executable)
	var relay *claudecode.RelayMissingError
	if err := nothing.Register(ctx); !errors.As(err, &relay) || relay.Searched != beside+", PATH" {
		t.Errorf("Register() = %v, want the searched places", err)
	}
	var cli *claudecode.CLIMissingError
	if err := nothing.Unregister(ctx); !errors.As(err, &cli) {
		t.Errorf("Unregister() = %v, want CLIMissingError", err)
	}
	onlyRelay := &claudecodetest.FakeCommandRunner{Paths: map[string]string{beside: beside}}
	if err := claudecode.NewClient(onlyRelay, executable).Register(ctx); !errors.As(err, &cli) {
		t.Errorf("Register() = %v, want CLIMissingError", err)
	}
}
