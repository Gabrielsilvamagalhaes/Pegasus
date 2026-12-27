package mcp

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// relayProcess builds the real relay and returns how an agent would launch it,
// with its runtime directory in a temporary one.
func relayProcess(t *testing.T, runtimeDir string) *mcpsdk.CommandTransport {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "pegasus-mcp")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "../../cmd/pegasus-mcp")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the relay: %v\n%s", err, output)
	}
	command := exec.Command(binary) //nolint:noctx // the transport stops it
	command.Env = append(os.Environ(), "XDG_RUNTIME_DIR="+runtimeDir)
	return &mcpsdk.CommandTransport{Command: command}
}

func TestAnAgentReachesTheServerThroughTheRelay(t *testing.T) {
	hosts, runtimeDir := openHosts(t), t.TempDir()
	setAgentAllowed(t, hosts, saveHost(t, hosts, "web-1").ID, true)
	saveHost(t, hosts, "off")
	serveAt(t, filepath.Join(runtimeDir, "pegasus", "mcp.sock"), Setup{Tools: []Tool{NewListHostsTool(hosts)}})
	agent := handshake(t, relayProcess(t, runtimeDir))
	if got := listedHosts(t, agent); len(got) != 1 || got[0] != "web-1" {
		t.Errorf("list_hosts through the relay = %q, want web-1", got)
	}
}

func TestTheRelayTellsTheAgentPegasusIsNotRunning(t *testing.T) {
	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-agent", Version: "1"}, nil)
	_, err := client.Connect(context.Background(), relayProcess(t, t.TempDir()), nil)
	if err == nil || !strings.Contains(err.Error(), "Pegasus is not running") {
		t.Errorf("Connect() error = %v, want it to say that Pegasus is not running", err)
	}
}
