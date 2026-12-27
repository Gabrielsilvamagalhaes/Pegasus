package claudecode_test

import (
	"context"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/claudecode/claudecodetest"
)

func ExampleNewClient() {
	runner := &claudecodetest.FakeCommandRunner{
		Paths: map[string]string{"/usr/bin/pegasus-mcp": "/usr/bin/pegasus-mcp"},
	}
	client := claudecode.NewClient(runner, "/usr/bin/pegasus")
	registration := client.Registration(context.Background())
	fmt.Println(registration.CLIFound, registration.State)
	fmt.Println(registration.ManualCommand)
	// Output:
	// false unknown
	// claude mcp add --scope user pegasus -- /usr/bin/pegasus-mcp
}
