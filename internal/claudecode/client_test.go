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

func TestRegistrationFollowsWhatClaudeAnswers(t *testing.T) {
	for name, test := range map[string]struct {
		reply      claudecodetest.Reply
		registered bool
		failed     bool
	}{
		"registered":     {claudecodetest.Reply{Output: "pegasus:"}, true, false},
		"not registered": {claudecodetest.Reply{Output: `No MCP server named "pegasus".`, Err: errExit}, false, false},
		"broken":         {claudecodetest.Reply{Output: "bad config", Err: errExit}, false, true},
	} {
		t.Run(name, func(t *testing.T) {
			runner := installed()
			runner.Replies[get] = test.reply
			got, err := claudecode.NewClient(runner, executable).Registration(context.Background())
			if got.Registered != test.registered || (err != nil) != test.failed || !got.CLIFound {
				t.Errorf("Registration() = %+v, %v", got, err)
			}
		})
	}
}

func TestWithoutClaudeTheCommandToRunIsGiven(t *testing.T) {
	runner := installed()
	delete(runner.Paths, "claude")
	got, err := claudecode.NewClient(runner, executable).Registration(context.Background())
	want := "claude mcp add --scope user pegasus -- " + beside
	if err != nil || got.CLIFound || got.ManualCommand != want || len(runner.Ran) != 0 {
		t.Errorf("Registration() = %+v, %v; want command %q", got, err, want)
	}
}

func TestTheRelayInPathIsUsedWhenNoneIsBesideTheApplication(t *testing.T) {
	runner := installed()
	delete(runner.Paths, beside)
	runner.Paths["pegasus-mcp"] = "/home/a user's/pegasus-mcp"
	got, _ := claudecode.NewClient(runner, executable).Registration(context.Background())
	want := `claude mcp add --scope user pegasus -- '/home/a user'\''s/pegasus-mcp'`
	if got.ManualCommand != want {
		t.Errorf("ManualCommand = %q, want %q", got.ManualCommand, want)
	}
}

func TestRegisterAndUnregisterRunTheCommandsOfClaude(t *testing.T) {
	runner := installed()
	client := claudecode.NewClient(runner, executable)
	ctx := context.Background()
	if err := errors.Join(client.Register(ctx), client.Unregister(ctx)); err != nil {
		t.Fatalf("error = %v", err)
	}
	want := []string{"/bin/claude " + add, "/bin/claude " + remove}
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
	runner.Replies[remove] = claudecodetest.Reply{Err: context.DeadlineExceeded}
	err := claudecode.NewClient(runner, executable).Unregister(context.Background())
	var failed *claudecode.CommandError
	if !errors.As(err, &failed) || failed.FailureCode() != "claudecode.timed_out" {
		t.Fatalf("Unregister() = %v, want claudecode.timed_out", err)
	}
}

func TestRemovingWhatIsNotRegisteredSucceeds(t *testing.T) {
	runner := installed()
	runner.Replies[remove] = claudecodetest.Reply{Output: `No MCP server named "pegasus" in user scope`, Err: errExit}
	if err := claudecode.NewClient(runner, executable).Unregister(context.Background()); err != nil {
		t.Errorf("Unregister() = %v", err)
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
