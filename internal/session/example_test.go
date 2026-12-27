package session_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

func ExampleService_Open() {
	shell := sshtest.NewFakeShell()
	dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: shell}} // or ssh.NewDialer
	sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
	defer sessions.CloseAll()

	id, err := sessions.Open(context.Background(), session.OpenRequest{
		Target:      ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: "deploy"},
		Credentials: session.TypedPassword{Password: "s3cret"},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	if err != nil {
		fmt.Println("open:", err)
		return
	}
	_ = sessions.Write(id, []byte("uptime\r"))
	fmt.Printf("%q\n", shell.Typed())
	// Output: "uptime\r"
}
