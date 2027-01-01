package serverports_test

import (
	"context"
	"fmt"
	"net"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serverports"
)

func ExampleReadListeners() {
	server := FakeExecutor{Output: "LISTEN 0 511 *:3000 *:* users:((\"node\",pid=9,fd=20))\npegasus-listed\n"}
	listeners, err := serverports.ReadListeners(context.Background(), server)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(listeners[0].Port, listeners[0].Name)
	// Output: 3000 node
}

func ExampleOpenPorts() {
	ports := serverports.NewOpenPorts(&net.ListenConfig{}, &FakeSessions{}, func() {})
	defer ports.CloseAll()
	_, err := ports.Open(context.Background(), web, serverports.Listener{Port: 3000})
	fmt.Println(err)
	// Output: port 3000 of the server: session_ended: no open session
}
