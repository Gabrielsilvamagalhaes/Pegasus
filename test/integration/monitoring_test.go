//go:build integration

package integration

import (
	"net"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/region"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestAServerIsMonitoredOverTheSession(t *testing.T) {
	server := Start(t.Context(), t)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	registry := session.NewRegistry(dialer, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	login, err := registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser}, session.OpenRequest{
		Target:      server.Target(PasswordUser),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	check(t, err)
	tunnel, err := registry.Tunnel(login)
	check(t, err)
	reading, err := monitoring.Read(t.Context(), tunnel)
	check(t, err)
	if !strings.Contains(reading.System.Name, "Debian") || reading.CPU.Cores == 0 || reading.CPU.Busy == 0 {
		t.Errorf("read %+v and %+v, want a Debian with cores that worked", reading.System, reading.CPU)
	}
	if reading.Memory.Total <= reading.Memory.Available || reading.Memory.Available == 0 {
		t.Errorf("read %+v, want a part of the memory in use", reading.Memory)
	}
	if len(reading.Filesystems) == 0 || reading.Filesystems[0].MountedOn != "/" || reading.Filesystems[0].Size == 0 {
		t.Errorf("read %+v (%q), want the root", reading.Filesystems, reading.StorageFailure)
	}
	if reached := tunnel.RemoteAddress(); !reached.IsValid() {
		t.Error("the session has no address, want the one of the container")
	}
	found, err := region.Read(t.Context(), tunnel)
	check(t, err)
	if found.IsEstimate || found.City != "" {
		t.Errorf("found %+v, want no city and no estimate for a container on a private network", found)
	}
}
