package app

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// FakeAgentAccess keeps the switches in memory and fails with Err.
type FakeAgentAccess struct {
	Err     error
	Allowed map[host.ID]bool
}

func (f *FakeAgentAccess) AgentAllowed(_ context.Context, id host.ID) (bool, error) {
	return f.Allowed[id], f.Err
}

func (f *FakeAgentAccess) SetAgentAllowed(_ context.Context, id host.ID, allowed bool) error {
	if f.Err == nil {
		f.Allowed[id] = allowed
	}
	return f.Err
}

func startBridge(t *testing.T, socket string) *AgentBridgeService {
	t.Helper()
	service := NewAgentBridgeService(mcp.NewServer(mcp.Setup{}), &FakeAgentAccess{}, socket)
	if err := service.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("ServiceStartup() error = %v", err)
	}
	t.Cleanup(func() { _ = service.ServiceShutdown() })
	return service
}

func TestBridgeListensWhileTheApplicationRuns(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	service := startBridge(t, socket)
	agent, err := agentsocket.Dial(context.Background(), socket)
	if err != nil {
		t.Fatalf("Dial() error = %v", err)
	}
	defer func() { _ = agent.Close() }()
	if !service.BridgeStatus().Listening {
		t.Error("BridgeStatus() says it is not listening")
	}
	if err := service.ServiceShutdown(); err != nil {
		t.Errorf("ServiceShutdown() error = %v", err)
	}
	if got := service.BridgeStatus(); got != (AgentBridgeStatus{}) {
		t.Errorf("BridgeStatus() after shutdown = %+v, want nothing connected", got)
	}
	if _, err := agentsocket.Dial(context.Background(), socket); !errors.Is(err, agentsocket.ErrNotRunning) {
		t.Errorf("Dial() after shutdown = %v, want ErrNotRunning", err)
	}
}

func TestASecondApplicationStartsWithoutTheBridge(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "p", "mcp.sock")
	first, second := startBridge(t, socket), startBridge(t, socket)
	if !first.BridgeStatus().Listening || second.BridgeStatus().Listening {
		t.Errorf("listening = %t and %t, want only the first",
			first.BridgeStatus().Listening, second.BridgeStatus().Listening)
	}
	if err := second.ServiceShutdown(); err != nil {
		t.Errorf("ServiceShutdown() error = %v", err)
	}
}

func TestWailsStartsAndStopsTheBridge(t *testing.T) {
	var service any = NewAgentBridgeService(nil, nil, "")
	if _, ok := service.(application.ServiceStartup); !ok {
		t.Error("AgentBridgeService does not implement application.ServiceStartup")
	}
	if _, ok := service.(application.ServiceShutdown); !ok {
		t.Error("AgentBridgeService does not implement application.ServiceShutdown")
	}
}

func TestBridgeServiceSwitchesTheAccessOfAHost(t *testing.T) {
	service := NewAgentBridgeService(nil, &FakeAgentAccess{Allowed: map[host.ID]bool{}}, "")
	ctx := context.Background()
	if allowed, err := service.AgentAllowed(ctx, "a"); allowed || err != nil {
		t.Errorf("AgentAllowed() = %t, %v; want false", allowed, err)
	}
	if err := service.SetAgentAllowed(ctx, "a", true); err != nil {
		t.Fatalf("SetAgentAllowed() error = %v", err)
	}
	if allowed, err := service.AgentAllowed(ctx, "a"); !allowed || err != nil {
		t.Errorf("AgentAllowed() = %t, %v; want true", allowed, err)
	}
}

func TestBridgeServiceCodesEveryFailure(t *testing.T) {
	service := NewAgentBridgeService(nil, &FakeAgentAccess{Err: errors.New("disk full")}, "")
	_, readErr := service.AgentAllowed(context.Background(), "a")
	for _, err := range []error{readErr, service.SetAgentAllowed(context.Background(), "a", true)} {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeAgentAccessStorage {
			t.Errorf("error = %v, want code %s", err, codeAgentAccessStorage)
		}
	}
}

func TestAgentServerOffersTheRegisteredTools(t *testing.T) {
	if len(agentTools(dependencies{})) == 0 || newAgentServer(dependencies{}).ClientCount() != 0 {
		t.Error("newAgentServer() offers no tool or starts with clients")
	}
}

// The audit has to see what the others decide, and the policy has to decide
// before the user is asked. The whole order is in docs/adr/0001.
func TestAgentGatesStandInTheDocumentedOrder(t *testing.T) {
	want := []mcp.Gate{
		mcp.NewAuditGate(nil, nil, nil), mcp.NewDatabaseAuditGate(nil, nil), (*mcp.PanicGate)(nil), (*mcp.RulesGate)(nil), mcp.NewFreeTabGate(nil), mcp.NewControlGate(nil), mcp.NewPolicyGate(nil, nil, nil),
		mcp.NewSudoGate(nil, nil, nil), mcp.NewTransferGate(nil, nil, nil, nil, mcp.TransferHistory{}, nil), mcp.NewInputGate(nil, nil, nil),
		mcp.NewDatabaseGate(nil, nil, nil), mcp.NewApprovalGate(nil, nil),
	}
	isSame := func(one, other mcp.Gate) bool { return reflect.TypeOf(one) == reflect.TypeOf(other) }
	if gates := agentGates(dependencies{}); !slices.EqualFunc(gates, want, isSame) {
		t.Errorf("agentGates() = %T, want %T", gates, want)
	}
}

// The audit sees what every other gate answered only while it is the first one
// (issue #24, f49): without it an agent leaves no trace.
func TestTheAuditGateIsRegisteredFirst(t *testing.T) {
	gates := agentGates(dependencies{})
	if len(gates) == 0 || reflect.TypeOf(gates[0]) != reflect.TypeOf(mcp.NewAuditGate(nil, nil, nil)) {
		t.Errorf("agentGates() = %T, want the audit gate first", gates)
	}
}

func TestTheTransferGateStandsBeforeTheApprovalGate(t *testing.T) {
	gates := agentGates(dependencies{})
	placeOf := func(wanted mcp.Gate) int {
		return slices.IndexFunc(gates, func(gate mcp.Gate) bool { return reflect.TypeOf(gate) == reflect.TypeOf(wanted) })
	}
	transfer, approval := placeOf(mcp.NewTransferGate(nil, nil, nil, nil, mcp.TransferHistory{}, nil)), placeOf(mcp.NewApprovalGate(nil, nil))
	if transfer < 0 || approval != len(gates)-1 || transfer > approval {
		t.Errorf("the transfer gate is at %d and the approval gate at %d of %d, want that one last", transfer, approval, len(gates))
	}
}
