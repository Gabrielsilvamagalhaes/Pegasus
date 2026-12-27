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
	// notFoundText is in what `claude mcp get` and `remove` print for a name
	// nobody registered (Claude Code 2.1.358). Any other failure is shown.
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

// Registration is what is known about Pegasus in Claude Code.
//
//	if !registration.Registered { offerToConnect(registration.RelayPath) }
type Registration struct {
	CLIFound   bool `json:"cliFound"`
	Registered bool `json:"registered"`
	// RelayPath is empty when the relay was not found in RelaySearched.
	RelayPath     string `json:"relayPath"`
	RelaySearched string `json:"relaySearched"`
	// ManualCommand registers the relay from a terminal. It is set when the
	// relay was found.
	ManualCommand string `json:"manualCommand"`
}

// Registration asks Claude Code whether Pegasus is registered. Without the
// `claude` command it answers with the command to run by hand.
//
//	registration, err := client.Registration(ctx)
func (c *Client) Registration(ctx context.Context) (Registration, error) {
	found := c.locateRelay()
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return found, nil
	}
	found.CLIFound = true
	output, err := c.run(ctx, cli, "mcp", "get", serverName)
	if isNotFound(output, err) {
		return found, nil
	}
	found.Registered = err == nil
	return found, err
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

// Unregister removes the registration. Removing what is not there succeeds.
//
//	err := client.Unregister(ctx)
func (c *Client) Unregister(ctx context.Context) error {
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return &CLIMissingError{Err: err}
	}
	output, err := c.run(ctx, cli, "mcp", "remove", "--scope", "user", serverName)
	if isNotFound(output, err) {
		return nil
	}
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

func isNotFound(output string, err error) bool {
	return err != nil && strings.Contains(output, notFoundText)
}

// locateRelay prefers the relay installed beside the application, so that an
// older one somewhere in PATH is not registered.
func (c *Client) locateRelay() Registration {
	beside := filepath.Join(filepath.Dir(c.executable), relayName)
	found := Registration{RelaySearched: beside + ", PATH"}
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
