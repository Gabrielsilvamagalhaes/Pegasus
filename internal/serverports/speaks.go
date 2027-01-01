package serverports

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"strings"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// Scheme is how a browser talks to a port.
//
//	if opened.Scheme == serverports.NotWeb { showAddressAlone() }
type Scheme string

// The schemes of a port.
const (
	HTTP  Scheme = "http"
	HTTPS Scheme = "https"
	// NotWeb is a port that answers as no web page, such as the one of a database.
	NotWeb Scheme = ""
)

// answerLimit is how long a port has to answer each question.
const answerLimit = 4 * time.Second

// schemeOf asks the port for a page. It fails only when the port cannot be reached.
func schemeOf(ctx context.Context, tunnel forward.Tunnel, remote ssh.Endpoint) (Scheme, error) {
	status, err := askHTTP(ctx, tunnel, remote)
	if err != nil {
		return NotWeb, unreachable(remote.Port, err)
	}
	// A server that wants TLS often says so with a 400 in plain text.
	if status != "" && status != "400" {
		return HTTP, nil
	}
	if speaksTLS(ctx, tunnel, remote) {
		return HTTPS, nil
	}
	if status != "" {
		return HTTP, nil
	}
	return NotWeb, nil
}

func unreachable(port int, err error) *Failure {
	kind := NoAnswer
	if errors.Is(err, ssh.ErrTunnelForbidden) {
		kind = Forbidden
	}
	return &Failure{Kind: kind, Port: port, cause: err}
}

// askHTTP returns the status of an answer in HTTP, such as "200", and nothing for any
// other answer.
func askHTTP(ctx context.Context, tunnel forward.Tunnel, remote ssh.Endpoint) (string, error) {
	status := ""
	err := withConnection(ctx, tunnel, remote, func(conn net.Conn) {
		_, _ = io.WriteString(conn, "HEAD / HTTP/1.1\r\nHost: localhost\r\nUser-Agent: Pegasus\r\nAccept: */*\r\nConnection: close\r\n\r\n")
		line, _ := bufio.NewReader(io.LimitReader(conn, 64)).ReadString('\n')
		if words := strings.Fields(line); len(words) > 1 && strings.HasPrefix(words[0], "HTTP/") {
			status = words[1]
		}
	})
	return status, err
}

func speaksTLS(ctx context.Context, tunnel forward.Tunnel, remote ssh.Endpoint) bool {
	isSecure := false
	err := withConnection(ctx, tunnel, remote, func(conn net.Conn) {
		// Nothing is sent over it. The browser is who checks the certificate.
		client := tls.Client(conn, &tls.Config{InsecureSkipVerify: true}) //nolint:gosec // see above
		isSecure = client.HandshakeContext(ctx) == nil
	})
	return err == nil && isSecure
}

// withConnection gives talk answerLimit. Closing is what ends it: a connection through SSH
// has no deadlines.
func withConnection(
	ctx context.Context, tunnel forward.Tunnel, remote ssh.Endpoint, talk func(net.Conn),
) error {
	ctx, cancel := context.WithTimeout(ctx, answerLimit)
	defer cancel()
	conn, err := tunnel.DialTCP(ctx, remote)
	if err != nil {
		return err
	}
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer func() {
		if stop() {
			_ = conn.Close()
		}
	}()
	talk(conn)
	return nil
}
