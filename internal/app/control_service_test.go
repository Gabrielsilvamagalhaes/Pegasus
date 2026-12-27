package app

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeControlledSessions records what is handed back and fails with Err.
type FakeControlledSessions struct {
	Listed     []session.ControlState
	HandedBack []session.ID
	Err        error
}

func (f *FakeControlledSessions) Controls() []session.ControlState { return f.Listed }

func (f *FakeControlledSessions) HandBack(id session.ID) error {
	f.HandedBack = append(f.HandedBack, id)
	return f.Err
}

func TestControlServiceHandsATerminalBack(t *testing.T) {
	sessions := &FakeControlledSessions{Listed: []session.ControlState{{SessionID: "s", Controller: session.ControllerUser}}}
	service := NewControlService(sessions)
	if listed := service.ListControls(); !slices.Equal(listed, sessions.Listed) {
		t.Errorf("ListControls() = %+v, want %+v", listed, sessions.Listed)
	}
	if err := service.HandBackControl("s"); err != nil || !slices.Equal(sessions.HandedBack, []session.ID{"s"}) {
		t.Errorf("HandBackControl() error = %v after %q, want the session handed back", err, sessions.HandedBack)
	}
}

func TestControlServiceExplainsWhyATerminalStays(t *testing.T) {
	for reason, want := range map[error]ErrorCode{
		session.ErrUnknownSession:   codeControlSessionOver,
		session.ErrNoAgentInSession: codeControlNoAgent,
		errors.New("x"):             codeControlFailure,
		&session.HandBackError{Block: session.BlockLineWaiting}: codeControlNotClean,
	} {
		service := NewControlService(&FakeControlledSessions{Err: fmt.Errorf("wrapped: %w", reason)})
		var coded *CodedError
		if err := service.HandBackControl("s"); !errors.As(err, &coded) || coded.Code != want {
			t.Errorf("HandBackControl() error = %v, want %s", err, want)
		}
	}
}

func TestTheGatesStandInTheOrderOfTheADR(t *testing.T) {
	names := []string{}
	for _, gate := range agentGates(dependencies{}) {
		names = append(names, fmt.Sprintf("%T", gate))
	}
	last := -1
	for _, name := range []string{"*mcp.auditGate", "*mcp.PanicGate", "mcp.controlGate", "mcp.approvalGate"} {
		at := slices.Index(names, name)
		if at <= last {
			t.Errorf("gates = %q, want audit, panic, control and approval in this order", names)
		}
		last = at
	}
}
