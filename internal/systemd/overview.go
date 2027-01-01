// Package systemd reads and controls the services of a server that systemd runs, as the
// user that is logged in. Only an action uses sudo, with a password the caller passes.
//
//	overview, err := systemd.ReadOverview(ctx, tunnel)
package systemd

import (
	"context"
	"regexp"
	"slices"
	"strings"
)

// Server runs a command on the server and returns its standard output, whatever its exit
// code is. session.Tunnel implements it.
//
//	var server systemd.Server = tunnel
type Server interface {
	Exec(ctx context.Context, command string) (string, error)
	// ExecInput runs a command that reads input, which no list of processes shows.
	ExecInput(ctx context.Context, command, input string) (string, error)
}

// Overview is every service of a server.
//
//	fmt.Println(overview.Version, len(overview.Services))
type Overview struct {
	// Version is the one of systemd, such as "255".
	Version string `json:"version"`
	// MayAct is false when the user is not root and the server has no sudo. When it is
	// true, sudo can still refuse the user.
	MayAct bool `json:"mayAct"`
	// Services are sorted by name.
	Services []Service `json:"services"`
}

// ReadOverview reads every service once, those that never started included.
//
//	overview, err := systemd.ReadOverview(ctx, tunnel)
func ReadOverview(ctx context.Context, server Server) (Overview, error) {
	output, err := server.Exec(ctx, overviewQuestion)
	if err != nil {
		return Overview{}, err
	}
	return readParts(partsOf(output))
}

// partMark starts the line before each part of the answer. Lines of a log begin with a
// space there, so that none can pass for it.
const partMark = "pegasus-part:"

// part is the lines below a mark. About is the unit that they are of, where there is one.
type part struct {
	name  string
	about string
	lines []string
}

func partsOf(output string) []part {
	var parts []part
	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if title, isMark := strings.CutPrefix(line, partMark); isMark {
			name, about, _ := strings.Cut(title, " ")
			parts = append(parts, part{name: name, about: about})
		} else if len(parts) > 0 {
			last := &parts[len(parts)-1]
			last.lines = append(last.lines, line)
		}
	}
	return parts
}

func readParts(parts []part) (Overview, error) {
	found := map[string][]string{}
	logs := map[string][]string{}
	for _, each := range parts {
		if each.name == "log" {
			logs[each.about] = trimmedLines(each.lines)
			continue
		}
		found[each.name] = each.lines
	}
	if _, isAbsent := found["absent"]; isAbsent {
		return Overview{}, &Failure{Kind: NotSystemd}
	}
	if said, isRefused := found["refused"]; isRefused {
		return Overview{}, &Failure{Kind: Refused, Message: reasonIn(strings.Join(said, "\n"))}
	}
	if _, isComplete := found["end"]; !isComplete {
		return Overview{}, &Failure{Kind: Unreadable}
	}
	return overviewOf(found, logs)
}

var versionLine = regexp.MustCompile(`^systemd (\S+)`)

func overviewOf(found, logs map[string][]string) (Overview, error) {
	now, err := clockOf(found["now"])
	if err != nil {
		return Overview{}, err
	}
	overview := Overview{MayAct: strings.TrimSpace(strings.Join(found["root"], "")) != "", Services: []Service{}}
	if version := versionLine.FindStringSubmatch(strings.Join(found["version"], "")); version != nil {
		overview.Version = version[1]
	}
	processes := processNames(found["processes"])
	for _, properties := range propertySets(found["units"]) {
		if service, isShown := serviceOf(properties, now); isShown {
			service.Process, service.LastLines = processes[properties["MainPID"]], logs[string(service.Unit)]
			overview.Services = append(overview.Services, service)
		}
	}
	slices.SortFunc(overview.Services, func(a, b Service) int { return strings.Compare(string(a.Unit), string(b.Unit)) })
	// A unit with other names came once for each.
	overview.Services = slices.CompactFunc(overview.Services, func(a, b Service) bool { return a.Unit == b.Unit })
	return overview, nil
}

func trimmedLines(lines []string) []string {
	trimmed := make([]string, 0, len(lines))
	for _, line := range lines {
		if text, isLog := strings.CutPrefix(line, " "); isLog {
			trimmed = append(trimmed, text)
		}
	}
	return trimmed
}

// processNames are those of the main processes, by process ID.
func processNames(lines []string) map[string]string {
	names := map[string]string{}
	for _, line := range lines {
		if id, name, isProcess := strings.Cut(line, " "); isProcess {
			names[id] = name
		}
	}
	return names
}

// propertySets reads what systemctl show prints: one property a line, and an empty line
// between two units.
func propertySets(lines []string) []map[string]string {
	sets := []map[string]string{{}}
	for _, line := range lines {
		name, value, isProperty := strings.Cut(line, "=")
		if isProperty {
			sets[len(sets)-1][name] = value
		} else if line == "" {
			sets = append(sets, map[string]string{})
		}
	}
	return sets
}
