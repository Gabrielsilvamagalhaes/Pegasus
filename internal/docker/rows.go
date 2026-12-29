package docker

import (
	"encoding/json"
	"strings"
)

// rowFormat makes docker print the fields of each entry as a JSON list of texts, so
// that no name can break a row. A field is a template without its braces.
func rowFormat(fields ...string) string {
	parts := make([]string, 0, len(fields))
	for _, field := range fields {
		parts = append(parts, "{{json ("+field+")}}")
	}
	return quote("[" + strings.Join(parts, ",") + "]")
}

// readRows reads what rowFormat made docker print. It passes over warnings, which come
// between the rows, and fails on a row of another shape.
func readRows(output string, width int) ([][]string, error) {
	rows := [][]string{}
	for line := range strings.Lines(output) {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		var row []string
		if err := json.Unmarshal([]byte(line), &row); err != nil || len(row) != width {
			return nil, &Failure{Kind: Unreadable, Message: line}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// rowsOf reads the rows of a command that worked.
func rowsOf(given answer, width int) ([][]string, error) {
	if err := failureOf(given); err != nil {
		return nil, err
	}
	return readRows(given.output, width)
}

// splitNames reads a list such as "data_pgdata,/srv/app".
func splitNames(list string) []string {
	names := []string{}
	for name := range strings.SplitSeq(list, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}
