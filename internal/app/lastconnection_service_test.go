package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeLastConnections lists Listed. Err fails every call.
type FakeLastConnections struct {
	Listed []host.LastConnection
	Err    error
}

func (f FakeLastConnections) LastConnections(context.Context) ([]host.LastConnection, error) {
	return f.Listed, f.Err
}

func TestLastConnectionServiceListsAndCloses(t *testing.T) {
	isClosed := false
	want := host.LastConnection{HostID: "h1", At: 1_798_768_600_123}
	service := NewLastConnectionService(FakeLastConnections{Listed: []host.LastConnection{want}}, func() { isClosed = true })
	listed, err := service.ListLastConnections(context.Background())
	if err != nil || len(listed) != 1 || listed[0] != want {
		t.Errorf("ListLastConnections() = %+v, %v; want %+v", listed, err, want)
	}
	if err := service.ServiceShutdown(); err != nil || !isClosed {
		t.Errorf("ServiceShutdown() = %v, closed %t; want closed", err, isClosed)
	}
}

func TestLastConnectionServiceCodesAStorageFailure(t *testing.T) {
	service := NewLastConnectionService(FakeLastConnections{Err: errors.New("disk full")}, func() {})
	_, err := service.ListLastConnections(context.Background())
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != codeLastConnectionsStorage {
		t.Errorf("error = %v, want code %q", err, codeLastConnectionsStorage)
	}
}
