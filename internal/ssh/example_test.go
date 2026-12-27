package ssh_test

import (
	"context"
	"fmt"
	"io"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func ExampleDialer_Dial() {
	server := sshtest.NewLoopbackServer("s3cret") // production passes a *net.Dialer
	defer server.Close()
	dialer := ssh.NewDialer(server, ssh.AcceptAnyHostKey{})
	target := ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: "deploy"}

	connection, err := dialer.Dial(context.Background(), target, ssh.Password("s3cret"))
	if err != nil {
		fmt.Println("dial:", err)
		return
	}
	defer func() { _ = connection.Close() }()
	shell, err := connection.OpenShell(context.Background(), ssh.WindowSize{Columns: 80, Rows: 24})
	if err != nil {
		fmt.Println("open shell:", err)
		return
	}
	_, _ = io.WriteString(shell, "echo")
	output := make([]byte, 4)
	_, _ = io.ReadFull(shell, output)
	fmt.Println(string(output))
	// Output: echo
}
