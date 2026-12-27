package forward_test

import (
	"context"
	"fmt"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward/forwardtest"
)

func ExampleNewRunner() {
	sessions := &forwardtest.FakeSessions{Tunnel: forwardtest.NewFakeTunnel()}
	runner := forward.NewRunner(&net.ListenConfig{}, sessions, func(status forward.Status) {
		fmt.Println(status.State)
	})
	defer runner.Close()
	// Port 0 lets the system choose: a saved forward always names its port.
	details := forward.Details{Label: "db", RemoteHost: "127.0.0.1", RemotePort: 5432}
	err := runner.Start(context.Background(), forward.Forward{ID: "1", HostID: "web", Details: details})
	fmt.Println(err)
	runner.Stop("1")
	// Output:
	// active
	// <nil>
	// stopped
}
