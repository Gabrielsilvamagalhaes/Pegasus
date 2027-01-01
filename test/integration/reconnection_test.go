//go:build integration

package integration

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestReconnectionBringsThePortForwardBack(t *testing.T) {
	forwarded := startForwarding(t)
	open := forwarded.ping(t)
	forwarded.server.DropConnections(t.Context(), t)
	forwarded.expectGone(t, open)
	_, err := forwarded.registry.Open(t.Context(),
		session.Origin{HostID: forwardedHost, Opener: session.OpenerUser, Replaces: forwarded.id},
		session.OpenRequest{
			Target:      forwarded.server.Target(PasswordUser),
			Credentials: session.TypedPassword{Password: TestPassword},
			Size:        ssh.WindowSize{Columns: 80, Rows: 24},
		})
	check(t, err)
	forwarded.runner.Resume(t.Context(), forwarded.id)
	forwarded.ping(t)
}
