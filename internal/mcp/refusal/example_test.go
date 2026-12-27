package refusal_test

import (
	"os"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/refusal"
)

func ExampleAnswerRequests() {
	agent := strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize"}`)
	_ = refusal.AnswerRequests(agent, os.Stdout, "Pegasus is not running")
	// Output: {"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"Pegasus is not running"}}
}
