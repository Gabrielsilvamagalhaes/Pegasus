package docker

import (
	"slices"
	"strconv"
	"strings"
)

// everyAddress are the ways to say that a port is open on all addresses.
var everyAddress = []string{"0.0.0.0:", "[::]:", ":::", "*:"}

// publishedPorts reads the ports of a container or a service, such as
// "0.0.0.0:443->443/tcp, [::]:443->443/tcp, 9000/tcp", and keeps the ones open on the
// server, each once.
func publishedPorts(listed string) []string {
	ports := []string{}
	for port := range strings.SplitSeq(listed, ",") {
		outside, inside, isPublished := strings.Cut(strings.TrimSpace(port), "->")
		if !isPublished {
			continue
		}
		for _, address := range everyAddress {
			outside = strings.TrimPrefix(outside, address)
		}
		if shown := outside + " → " + inside; !slices.Contains(ports, shown) {
			ports = append(ports, shown)
		}
	}
	return ports
}

// PublishedPort is one TCP port of a container that is open on the server.
//
//	link(published.Text, published.Address, published.Port)
type PublishedPort struct {
	// Text says it as Container.Ports does.
	Text string `json:"text"`
	// Address is where the server itself reaches it.
	Address string `json:"address"`
	Port    int    `json:"port"`
}

const (
	loopback = "127.0.0.1"
	// longestRange is how many ports of a range get a place of their own.
	longestRange = 20
)

// tcpPorts splits what publishedPorts returns. A range, such as "9000-9001 → 9000-9001/tcp",
// becomes one for each port, and a long one is left out.
func tcpPorts(shown []string) []PublishedPort {
	ports := []PublishedPort{}
	for _, text := range shown {
		outside, inside, _ := strings.Cut(text, " → ")
		inside, isTCP := strings.CutSuffix(inside, "/tcp")
		if !isTCP {
			continue
		}
		address, listed := loopback, outside
		if split := strings.LastIndex(outside, ":"); split >= 0 {
			address, listed = strings.Trim(outside[:split], "[]"), outside[split+1:]
		}
		ports = append(ports, portsOfRange(text, address, listed, inside)...)
	}
	return ports
}

func portsOfRange(text, address, outside, inside string) []PublishedPort {
	first, last, err := rangeOf(outside)
	innerFirst, _, innerErr := rangeOf(inside)
	if err != nil || innerErr != nil || last-first >= longestRange {
		return nil
	}
	if first == last {
		return []PublishedPort{{Text: text, Address: address, Port: first}}
	}
	ports := []PublishedPort{}
	for port := first; port <= last; port++ {
		one := strconv.Itoa(port) + " → " + strconv.Itoa(innerFirst+port-first) + "/tcp"
		ports = append(ports, PublishedPort{Text: one, Address: address, Port: port})
	}
	return ports
}

func rangeOf(listed string) (first, last int, err error) {
	from, to, isRange := strings.Cut(listed, "-")
	if first, err = strconv.Atoi(from); err != nil || !isRange {
		return first, first, err
	}
	last, err = strconv.Atoi(to)
	return first, last, err
}
