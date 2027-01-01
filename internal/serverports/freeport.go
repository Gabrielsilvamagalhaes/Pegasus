package serverports

import (
	"context"
	"net"
	"strconv"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
)

const (
	// firstOpenToAll is the lowest port that a program may take without being root.
	firstOpenToAll = 1024
	// liftedBy brings 443 to 8443 and 80 to 8080, as people do by hand.
	liftedBy = 8000
	// triedPorts is how many numbers in a row are tried.
	triedPorts = 100
)

// freePort finds a number of this computer for a port of the server: the same one, or the
// next that is free.
func freePort(ctx context.Context, network forward.Network, remote int) (int, error) {
	first := remote
	if first < firstOpenToAll {
		first += liftedBy
	}
	// Close to the last port there are not enough numbers after it.
	first = min(first, 65535)
	for step := range triedPorts {
		port := first + step
		if !isPort(port) {
			port = first - triedPorts + step
		}
		if isFree(ctx, network, port) {
			return port, nil
		}
	}
	return 0, &Failure{Kind: NoFreePort, Port: remote}
}

// isFree asks for both loopback addresses. A browser takes "localhost" for ::1 first, and
// would show the program of this computer that listens there.
func isFree(ctx context.Context, network forward.Network, port int) bool {
	if !canListen(ctx, network, "tcp4", "127.0.0.1", port) {
		return false
	}
	return canListen(ctx, network, "tcp6", "::1", port) || !canListen(ctx, network, "tcp6", "::1", 0)
}

func canListen(ctx context.Context, network forward.Network, family, address string, port int) bool {
	listener, err := network.Listen(ctx, family, net.JoinHostPort(address, strconv.Itoa(port)))
	if err != nil {
		return false
	}
	return listener.Close() == nil
}
