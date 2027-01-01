// Package serverports shows the TCP ports that listen on a server and opens them on this
// computer, through the SSH connection of a live session and on loopback alone. It changes
// nothing on the server.
//
// Nothing here is reachable through MCP.
package serverports

import (
	"cmp"
	"context"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Executor runs a command on the server and returns its standard output, whatever its exit
// code is. session.Tunnel implements it.
//
//	var server serverports.Executor = tunnel
type Executor interface {
	Exec(ctx context.Context, command string) (string, error)
}

// Listener is a TCP port that a program of the server listens on.
//
//	for _, listener := range listeners { show(listener.Port, listener.Name) }
type Listener struct {
	Port int `json:"port"`
	// Address is where the server itself reaches the port.
	Address string `json:"address"`
	// Name is the one of the program, empty when it belongs to another user.
	Name string `json:"name"`
}

// loopback is how a server reaches what listens on all of its addresses.
const loopback = "127.0.0.1"

const (
	listedMark = "pegasus-listed"
	// question falls back on netstat, which BusyBox has in place of ss.
	question = `sh -c 'PATH=$PATH:/usr/sbin:/sbin; export LC_ALL=C; ` +
		`if command -v ss >/dev/null; then ss -ltnp && echo ` + listedMark +
		`; else netstat -ltnp && echo ` + listedMark + `; fi' 2>/dev/null`
)

// ReadListeners asks the server which ports listen, in order and each once. It fails with
// Unreadable for a server with neither ss nor netstat.
//
//	listeners, err := serverports.ReadListeners(ctx, tunnel)
func ReadListeners(ctx context.Context, server Executor) ([]Listener, error) {
	output, err := server.Exec(ctx, question)
	if err != nil {
		return nil, err
	}
	if !strings.Contains(output, listedMark) {
		return nil, &Failure{Kind: Unreadable}
	}
	return listenersOf(output), nil
}

func listenersOf(output string) []Listener {
	found := map[int]Listener{}
	for line := range strings.Lines(output) {
		listener, ok := listenerOf(strings.Fields(line))
		if !ok {
			continue
		}
		known, isKnown := found[listener.Port]
		if !isKnown || (known.Address != loopback && listener.Address == loopback) {
			found[listener.Port] = listener
		}
	}
	return inOrder(found)
}

func inOrder(found map[int]Listener) []Listener {
	listeners := make([]Listener, 0, len(found))
	for _, listener := range found {
		listeners = append(listeners, listener)
	}
	slices.SortFunc(listeners, func(a, b Listener) int { return cmp.Compare(a.Port, b.Port) })
	return listeners
}

// listenerOf reads a line of ss, which starts with the state, or of netstat, which starts
// with the protocol. Both have the address of the port in the fourth column.
func listenerOf(columns []string) (Listener, bool) {
	if len(columns) < 5 || (columns[0] != "LISTEN" && !strings.HasPrefix(columns[0], "tcp")) {
		return Listener{}, false
	}
	split := strings.LastIndex(columns[3], ":")
	if split < 0 {
		return Listener{}, false
	}
	port, err := strconv.Atoi(columns[3][split+1:])
	if err != nil || !isPort(port) {
		return Listener{}, false
	}
	return Listener{Port: port, Address: reachedAt(columns[3][:split]), Name: programIn(columns[4:])}, true
}

// reachedAt turns "0.0.0.0", "[::]" and "*" into the loopback address, and leaves out the
// interface of an address such as "127.0.0.53%lo".
func reachedAt(listed string) string {
	plain, _, _ := strings.Cut(strings.Trim(listed, "[]"), "%")
	address, err := netip.ParseAddr(plain)
	if err != nil || address.Unmap().IsUnspecified() {
		return loopback
	}
	return address.Unmap().String()
}

var (
	// ssProgram matches `users:(("nginx",pid=812,fd=6))`.
	ssProgram = regexp.MustCompile(`users:\(\("([^"]+)"`)
	// netstatProgram matches "812/nginx:".
	netstatProgram = regexp.MustCompile(`(?:^| )\d+/([^ :]+)`)
)

func programIn(columns []string) string {
	line := strings.Join(columns, " ")
	for _, pattern := range []*regexp.Regexp{ssProgram, netstatProgram} {
		if match := pattern.FindStringSubmatch(line); match != nil {
			return match[1]
		}
	}
	return ""
}

func isPort(port int) bool { return port >= 1 && port <= 65535 }

// Named adds the ports of containers to listeners, and gives theirs the name of the
// container: to the server they belong to Docker, or to no program at all.
//
//	shown := serverports.Named(listeners, ofContainers)
func Named(listeners, ofContainers []Listener) []Listener {
	found := map[int]Listener{}
	for _, listener := range slices.Concat(listeners, ofContainers) {
		found[listener.Port] = listener
	}
	return inOrder(found)
}
