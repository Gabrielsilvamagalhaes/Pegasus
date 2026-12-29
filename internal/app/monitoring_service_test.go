package app

import (
	"context"
	"errors"
	"net/netip"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/region"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeMonitoredServer is the server of the session "s". It prints Output and fails with Err.
type FakeMonitoredServer struct {
	Output string
	Err    error
}

func (f *FakeMonitoredServer) monitoredServer(id session.ID) (region.Server, error) {
	if id != "s" {
		return nil, session.ErrUnknownSession
	}
	return f, nil
}

func (f *FakeMonitoredServer) Exec(context.Context, string) (string, error) { return f.Output, f.Err }

func (f *FakeMonitoredServer) RemoteAddress() netip.Addr { return netip.MustParseAddr("200.160.2.3") }

func TestMonitoringServiceReadsTheServerOfASession(t *testing.T) {
	server := &FakeMonitoredServer{Output: "pegasus-section:system\nLinux 6.1 x86_64\n" +
		"pegasus-section:ticks\ncpu 1 0 0 3\ncpu0 1 0 0 3\npegasus-section:memory\nMemTotal: 8 kB\n"}
	reading, err := NewMonitoringService(server).ReadServer(t.Context(), "s")
	if err != nil || reading.CPU.Cores != 1 || reading.Memory.Total != 8192 {
		t.Errorf("ReadServer() = %+v, %v; want 1 core and 8192 bytes", reading, err)
	}
}

func TestMonitoringServiceCodesEveryFailure(t *testing.T) {
	server := &FakeMonitoredServer{Output: "pegasus-section:system\nDarwin 24 arm64\n"}
	service := NewMonitoringService(server)
	expectCode := func(id session.ID, want ErrorCode) {
		t.Helper()
		_, err := service.ReadServer(t.Context(), id)
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("ReadServer(%q) error = %v, want code %q", id, err, want)
		}
	}
	expectCode("s", "monitoring.not_linux")
	expectCode("gone", codeMonitoringSessionEnded)
	server.Err = errors.New("no channel")
	expectCode("s", codeMonitoringUnknown)
}

func TestMonitoringServiceFindsTheRegionOfASession(t *testing.T) {
	server := &FakeMonitoredServer{}
	service := NewMonitoringService(server)
	found, err := service.ReadRegion(t.Context(), "s")
	if want := (region.Region{Country: "BR", IsEstimate: true}); err != nil || found != want {
		t.Errorf("ReadRegion() = %+v, %v; want %+v", found, err, want)
	}
	server.Err = errors.New("no channel")
	for id, want := range map[session.ID]ErrorCode{"s": codeMonitoringUnknown, "gone": codeMonitoringSessionEnded} {
		var coded *CodedError
		if _, err := service.ReadRegion(t.Context(), id); !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("ReadRegion(%q) error = %v, want code %q", id, err, want)
		}
	}
}
