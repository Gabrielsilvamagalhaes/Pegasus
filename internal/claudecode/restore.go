package claudecode

import "strings"

// removalHint is the line Claude Code 2.1.358 ends an entry with. Without it
// the output may have been cut, and headers or variables with it.
const removalHint = "\nTo remove this server"

// restorableFields are the lines of an entry that `claude mcp add` can be told
// again. Headers, OAuth, Timeout, variables and anything new are not among
// them.
var restorableFields = map[string]bool{
	"Scope": true, "Status": true, "Type": true,
	"Command": true, "Args": true, "URL": true, "Environment": true,
}

// restoreArguments returns the arguments that add the printed entry again, and
// false when that cannot be done exactly. `claude mcp get` joins the arguments
// of a command with spaces, so an entry with any cannot be told apart. What
// Claude Code does not print at all cannot be noticed here.
func restoreArguments(output string) ([]string, bool) {
	fields, complete := readEntry(output)
	if !complete {
		return nil, false
	}
	add := []string{mcpCommand, "add", scopeFlag, userScopeName}
	kind, command, url := fields["Type"], fields["Command"], fields["URL"]
	args, hasArgs := fields["Args"]
	variables, hasVariables := fields["Environment"]
	switch {
	case kind == "stdio" && command != "" && hasArgs && args == "" && hasVariables && variables == "":
		return append(add, serverName, "--", command), true
	case (kind == "http" || kind == "sse") && url != "":
		return append(add, "--transport", kind, serverName, url), true
	}
	return nil, false
}

// readEntry is the strict reading of an entry: every line up to the removal
// hint has to be a restorable field, seen once.
func readEntry(output string) (map[string]string, bool) {
	_, entry, found := strings.Cut("\n"+output, "\n"+serverName+":\n")
	entry, _, ended := strings.Cut(entry, removalHint)
	if !found || !ended {
		return nil, false
	}
	fields := map[string]string{}
	for line := range strings.SplitSeq(strings.TrimRight(entry, "\n"), "\n") {
		name, value, isField := strings.Cut(line, ":")
		key, indented := strings.CutPrefix(name, "  ")
		if _, seen := fields[key]; !isField || !indented || !restorableFields[key] || seen {
			return nil, false
		}
		fields[key] = strings.TrimPrefix(value, " ")
	}
	return fields, true
}
