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
	return c.query(ctx, cli, found)
}

func (c *Client) query(ctx context.Context, cli string, found Registration) Registration {
	output, err := c.run(ctx, cli, "mcp", "get", serverName)
	if err != nil && strings.Contains(output, notFoundText) {
		found.State = StateNotRegistered
		return found
	}
	if err == nil {
		found = classify(found, output)
	} else {
		found.Problem = err.Error()
	}
	if found.State == StateUnknown {
		found.QueryCommand, found.Output = commandLine(cliName, []string{"mcp", "get", serverName}), output
	}
	return found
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
	switch now := c.query(ctx, cli, c.locateRelay()); now.State {
	case StateNotRegistered:
		return nil
	case StateRegistered:
		return c.remove(ctx, cli)
	default:
		return &ChangedError{State: now.State}
	}
}

// Replace puts the current relay in the place of the user's entry that runs
// seen, the Registration.FoundCommand the user agreed to remove. An entry that
// is no longer that one is left alone.
//
//	err := client.Replace(ctx, registration.FoundCommand)
func (c *Client) Replace(ctx context.Context, seen string) error {
	relay := c.locateRelay()
	if relay.RelayPath == "" {
		return &RelayMissingError{Searched: relay.RelaySearched}
	}
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return &CLIMissingError{Err: err}
	}
	now := c.query(ctx, cli, relay)
	if now.State != StateOtherCommand || now.FoundCommand != seen {
		return &ChangedError{State: now.State}
	}
	if err := c.remove(ctx, cli); err != nil {
		return err
	}
	return c.Register(ctx)
}

func (c *Client) remove(ctx context.Context, cli string) error {
	_, err := c.run(ctx, cli, "mcp", "remove", "--scope", "user", serverName)
	return err
}

func addArguments(relay string) []string {
	return []string{"mcp", "add", "--scope", "user", serverName, "--", relay}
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
	line := commandLine(cliName, args)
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
		found.ManualCommand = commandLine(cliName, addArguments(path))
		break
	}
	return found
}
