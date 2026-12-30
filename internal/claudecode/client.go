// Package claudecode registers the Pegasus relay in Claude Code by running
// Claude Code's own `claude mcp` commands. It never reads or writes the
// configuration files of Claude Code.
package claudecode

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
)

const (
	cliName    = "claude"
	relayName  = "pegasus-mcp"
	serverName = "pegasus"
	// mcpCommand and scopeFlag are words of every registration command.
	mcpCommand    = "mcp"
	scopeFlag     = "--scope"
	userScopeName = "user"
	// commandTimeout keeps a `claude` that hangs from hanging the interface.
	commandTimeout = 20 * time.Second
	// notFoundText is in what `claude mcp get` prints for a name nobody
	// registered (Claude Code 2.1.358). Any other failure is shown.
	notFoundText = "No MCP server"
)

// CommandRunner is the access to the programs of the system.
//
//	client := claudecode.NewClient(claudecode.ExecRunner{}, executable)
type CommandRunner interface {
	// LookPath returns the executable that name stands for. A name with a
	// slash is checked where it is, any other is searched in PATH.
	LookPath(name string) (string, error)
	// Run returns what the program printed on stdout and stderr, also when it
	// fails.
	Run(ctx context.Context, path string, args ...string) (string, error)
	// Ask writes input to the program and returns what it printed on stdout, also
	// when it fails.
	Ask(ctx context.Context, path, input string, args ...string) (string, error)
}

// Client runs the registration commands.
//
//	client := claudecode.NewClient(runner, "/usr/bin/pegasus")
type Client struct {
	runner     CommandRunner
	executable string
}

// NewClient returns a client that looks for the relay next to executable, the
// path of the application, and then in PATH.
//
//	client := claudecode.NewClient(claudecode.ExecRunner{}, "/usr/bin/pegasus")
func NewClient(runner CommandRunner, executable string) *Client {
	return &Client{runner: runner, executable: executable}
}

// Registration asks Claude Code what it has under the name of Pegasus. It
// does not fail: what cannot be told is StateUnknown, with the reason. Without
// the `claude` command it answers with the command to run by hand.
//
//	registration := client.Registration(ctx)
func (c *Client) Registration(ctx context.Context) Registration {
	found := c.locateRelay()
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return found
	}
	found.CLIFound = true
	found, _ = c.query(ctx, cli, found)
	return found
}

// query also returns what `claude mcp get` printed, which Replace needs to
// rebuild the entry.
func (c *Client) query(ctx context.Context, cli string, found Registration) (Registration, string) {
	output, err := c.run(ctx, cli, mcpCommand, "get", serverName)
	if err != nil && strings.Contains(output, notFoundText) {
		found.State = StateNotRegistered
		return found, output
	}
	if err == nil {
		found = classify(found, output)
	} else {
		found.Problem = err.Error()
	}
	if found.State == StateUnknown {
		found.QueryCommand, found.Output = commandLine([]string{mcpCommand, "get", serverName}), output
	}
	return found, output
}

// Register adds the relay to Claude Code for every project of the user.
//
//	err := client.Register(ctx)
func (c *Client) Register(ctx context.Context) error {
	relay := c.locateRelay()
	if relay.RelayPath == "" {
		return &RelayMissingError{Searched: relay.RelaySearched}
	}
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return &CLIMissingError{Err: err}
	}
	_, err = c.run(ctx, cli, addArguments(relay.RelayPath)...)
	return err
}

// Unregister removes the registration of the current relay, and no other
// entry: it asks again before removing. With nothing registered it succeeds.
//
//	err := client.Unregister(ctx)
func (c *Client) Unregister(ctx context.Context) error {
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return &CLIMissingError{Err: err}
	}
	// `claude` has no conditional removal, only removal by name, so this asks
	// right before removing. An entry written by someone else between the two
	// commands is still removed: that cannot be prevented from here.
	switch now, _ := c.query(ctx, cli, c.locateRelay()); now.State {
	case StateNotRegistered:
		return nil
	case StateRegistered:
		return c.remove(ctx, cli)
	default:
		return &ChangedError{State: now.State}
	}
}

func (c *Client) remove(ctx context.Context, cli string) error {
	_, err := c.run(ctx, cli, removeArguments()...)
	return err
}

func removeArguments() []string {
	return []string{mcpCommand, "remove", scopeFlag, userScopeName, serverName}
}

func addArguments(relay string) []string {
	return []string{mcpCommand, "add", scopeFlag, userScopeName, serverName, "--", relay}
}

func (c *Client) run(ctx context.Context, cli string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	output, err := c.runner.Run(ctx, cli, args...)
	if err == nil {
		return output, nil
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		err = context.DeadlineExceeded
	}
	line := commandLine(args)
	return output, &CommandError{Command: line, Output: output, Err: err}
}

// locateRelay prefers the relay installed beside the application, so that an
// older one somewhere in PATH is not registered.
func (c *Client) locateRelay() Registration {
	beside := filepath.Join(filepath.Dir(c.executable), relayName)
	found := Registration{State: StateUnknown, RelaySearched: beside + ", PATH"}
	for _, candidate := range []string{beside, relayName} {
		path, err := c.runner.LookPath(candidate)
		if err != nil {
			continue
		}
		found.RelayPath = path
		found.ManualCommand = commandLine(addArguments(path))
		break
	}
	return found
}
