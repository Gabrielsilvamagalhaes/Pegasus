package claudecode

import (
	"net/url"
	"strings"
)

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

// maskMarks are in what Claude Code prints in the place of a secret
// (`[REDACTED]` since 2.1.346, URL secrets redacted since 2.1.161) or of the
// rest of a long value. Compared in lower case.
var maskMarks = []string{"redacted", "***", "•••", "…"}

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
	kind, command, address := fields["Type"], fields["Command"], fields["URL"]
	args, hasArgs := fields["Args"]
	variables, hasVariables := fields["Environment"]
	switch {
	case kind == "stdio" && isWhole(command) && hasArgs && args == "" && hasVariables && variables == "":
		return append(add, serverName, "--", command), true
	case (kind == "http" || kind == "sse") && isWholeURL(address):
		return append(add, "--transport", kind, serverName, address), true
	}
	return nil, false
}

// isWhole is false for an empty value and for one that looks masked or cut.
func isWhole(value string) bool {
	lower := strings.ToLower(value)
	for _, mark := range maskMarks {
		if strings.Contains(lower, mark) {
			return false
		}
	}
	return value != "" && !strings.HasSuffix(value, "...")
}

// isWholeURL also refuses the parts of a URL that carry secrets. How Claude
// Code redacts them is not documented, so what is printed there is not trusted.
func isWholeURL(address string) bool {
	parsed, err := url.Parse(address)
	if err != nil || !isWhole(address) {
		return false
	}
	return parsed.User == nil && parsed.RawQuery == "" && !parsed.ForceQuery && parsed.Fragment == ""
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
