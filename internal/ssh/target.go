package ssh

import (
	"errors"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"unicode"
)

// ErrInvalidTarget reports a target that cannot be dialed as typed.
//
//	if errors.Is(err, ssh.ErrInvalidTarget) { /* ask the user to fix the form */ }
var ErrInvalidTarget = errors.New("invalid SSH target")

// Endpoint is the network location of an SSH server. Host keys are bound to
// it, not to the user who logs in.
//
//	endpoint := ssh.Endpoint{Address: "203.0.113.7", Port: 22}
type Endpoint struct {
	Address string
	Port    int
}

// String returns the endpoint as host:port, with IPv6 addresses bracketed.
//
//	ssh.Endpoint{Address: "::1", Port: 22}.String() // "[::1]:22"
func (e Endpoint) String() string {
	return net.JoinHostPort(e.Address, strconv.Itoa(e.Port))
}

// Target is an endpoint plus the user to log in as.
//
//	target := ssh.Target{Endpoint: endpoint, User: "deploy"}
type Target struct {
	Endpoint Endpoint
	User     string
}

// Validate reports the first field that would make the connection fail before
// it starts, wrapped in ErrInvalidTarget.
//
//	if err := target.Validate(); err != nil { return err }
func (t Target) Validate() error {
	if !isHostNameOrIP(t.Endpoint.Address) {
		return fmt.Errorf("%w: address %q: expected a host name or IP alone, without user, port or brackets",
			ErrInvalidTarget, t.Endpoint.Address)
	}
	if t.Endpoint.Port < 1 || t.Endpoint.Port > 65535 {
		return fmt.Errorf("%w: port %d: expected 1-65535", ErrInvalidTarget, t.Endpoint.Port)
	}
	if strings.TrimSpace(t.User) == "" {
		return fmt.Errorf("%w: user %q: expected a login name", ErrInvalidTarget, t.User)
	}
	return nil
}

// isHostNameOrIP catches what people paste by habit, such as "root@host" or
// "host:22". It leaves the finer rules of DNS names to the resolver.
func isHostNameOrIP(address string) bool {
	if _, err := netip.ParseAddr(address); err == nil {
		return true
	}
	return address != "" && !strings.ContainsFunc(address, isForeignToHostName)
}

func isForeignToHostName(character rune) bool {
	return !unicode.IsLetter(character) && !unicode.IsDigit(character) && !strings.ContainsRune(".-_", character)
}
