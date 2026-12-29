package claudecode

import (
	"context"
	"encoding/json"
	"strings"
)

// Programs are the two programs a conversation inside Pegasus needs.
//
//	programs.CLI // "/home/me/.local/bin/claude"
type Programs struct {
	// CLI is the user's own `claude`.
	CLI string
	// Relay is the pegasus-mcp that belongs to this application.
	Relay string
}

// Programs finds both. It fails with a *CLIMissingError or a *RelayMissingError.
//
//	programs, err := client.Programs()
func (c *Client) Programs() (Programs, error) {
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return Programs{}, &CLIMissingError{Err: err}
	}
	relay := c.locateRelay()
	if relay.RelayPath == "" {
		return Programs{}, &RelayMissingError{Searched: relay.RelaySearched}
	}
	return Programs{CLI: cli, Relay: relay.RelayPath}, nil
}

// SignIn is whether the user signed in to Claude Code, which they do there and
// never in Pegasus.
//
//	if signIn == claudecode.SignedOut { explainHowToSignIn() }
type SignIn string

// The answers of Client.SignIn.
const (
	SignedIn  SignIn = "signed_in"
	SignedOut SignIn = "signed_out"
	// SignInUnknown: `claude` is missing, did not answer or said something else.
	SignInUnknown SignIn = "unknown"
)

// SignIn asks `claude auth status`. Its answer also names the account, so this
// reads one field of it and neither returns nor logs the rest, not even when the
// command fails.
//
//	signIn := client.SignIn(ctx)
func (c *Client) SignIn(ctx context.Context) SignIn {
	cli, err := c.runner.LookPath(cliName)
	if err != nil {
		return SignInUnknown
	}
	ctx, cancel := context.WithTimeout(ctx, commandTimeout)
	defer cancel()
	// It exits with 1 when nobody is signed in, and answers all the same.
	output, _ := c.runner.Run(ctx, cli, "auth", "status", "--json")
	return readSignIn(output)
}

// readSignIn skips what stands before the answer, such as a warning on stderr.
func readSignIn(output string) SignIn {
	start := strings.IndexByte(output, '{')
	if start < 0 {
		return SignInUnknown
	}
	var answer struct {
		LoggedIn *bool `json:"loggedIn"`
	}
	decoder := json.NewDecoder(strings.NewReader(output[start:]))
	switch err := decoder.Decode(&answer); {
	case err != nil || answer.LoggedIn == nil:
		return SignInUnknown
	case *answer.LoggedIn:
		return SignedIn
	default:
		return SignedOut
	}
}
