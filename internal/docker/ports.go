package docker

import (
	"slices"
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
