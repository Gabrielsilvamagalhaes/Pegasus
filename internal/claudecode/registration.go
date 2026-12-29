package claudecode

import "strings"

// State is what Claude Code has under the name "pegasus".
type State string

// The states of a registration.
const (
	// StateNotRegistered: there is no such server.
	StateNotRegistered State = "not_registered"
	// StateRegistered: the user scope runs the current relay.
	StateRegistered State = "registered"
	// StateOtherCommand: the user scope runs something else.
	StateOtherCommand State = "other_command"
	// StateOtherScope: the server is in a scope this package does not change.
	StateOtherScope State = "other_scope"
	// StateUnknown: the question failed or the answer was not understood.
	StateUnknown State = "unknown"
)

const userScope = "User config"

// otherScopes begin the names Claude Code 2.1.358 gives the other scopes.
var otherScopes = []string{
	"Local config", "Project config", "Dynamic config", "Enterprise config",
	"Managed settings", "Agent config", "claude.ai config",
}

// Registration is what is known about Pegasus in Claude Code.
//
//	if registration.State == claudecode.StateNotRegistered { offerToConnect() }
type Registration struct {
	CLIFound bool  `json:"cliFound"`
	State    State `json:"state"`
	// FoundCommand is what the registered server runs, in StateOtherCommand.
	FoundCommand string `json:"foundCommand"`
	// FoundScope is where the server is, in StateOtherScope.
	FoundScope string `json:"foundScope"`
	// QueryCommand, Output and Problem explain StateUnknown.
	QueryCommand string `json:"queryCommand"`
	Output       string `json:"output"`
	Problem      string `json:"problem"`
	// RelayPath is empty when the relay was not found in RelaySearched.
	RelayPath     string `json:"relayPath"`
	RelaySearched string `json:"relaySearched"`
	// ManualCommand registers the relay from a terminal. It is set when the
	// relay was found.
	ManualCommand string `json:"manualCommand"`
}

// classify reads the answer of `claude mcp get`. Its format is not documented,
// so anything missing or new is StateUnknown and never StateRegistered. Only the
// arguments may be missing: without any, Claude Code 2.1.358 prints no line for them.
func classify(found Registration, output string) Registration {
	fields := readFields(output)
	scope := fields["Scope"]
	switch {
	case strings.HasPrefix(scope, userScope):
		return classifyUserEntry(found, fields)
	case isOtherScope(scope):
		found.State, found.FoundScope = StateOtherScope, scope
	default:
		found.State = StateUnknown
	}
	return found
}

func classifyUserEntry(found Registration, fields map[string]string) Registration {
	command, args, url := fields["Command"], fields["Args"], fields["URL"]
	switch {
	case fields["Type"] == "stdio" && command != "":
		found.State, found.FoundCommand = StateOtherCommand, strings.TrimSpace(command+" "+args)
		if command == found.RelayPath && args == "" {
			found.State, found.FoundCommand = StateRegistered, ""
		}
	case (fields["Type"] == "http" || fields["Type"] == "sse") && url != "":
		found.State, found.FoundCommand = StateOtherCommand, url
	default:
		found.State = StateUnknown
	}
	return found
}

// readFields returns the "  Name: value" lines under the "pegasus:" heading,
// the first of each name.
func readFields(output string) map[string]string {
	fields := map[string]string{}
	_, entry, found := strings.Cut("\n"+output, "\n"+serverName+":\n")
	if !found {
		return fields
	}
	for line := range strings.SplitSeq(entry, "\n") {
		name, value, isField := strings.Cut(line, ":")
		key, indented := strings.CutPrefix(name, "  ")
		if _, seen := fields[key]; isField && indented && !seen {
			fields[key] = strings.TrimSpace(value)
		}
	}
	return fields
}

func isOtherScope(scope string) bool {
	for _, prefix := range otherScopes {
		if strings.HasPrefix(scope, prefix) {
			return true
		}
	}
	return false
}
