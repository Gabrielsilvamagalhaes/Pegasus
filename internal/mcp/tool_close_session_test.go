package mcp

import (
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func TestCloseSessionEndsTheSessionAndItsTab(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	opened := desk.open(t, agent, enabled.ID)
	text := received(t, call(t, agent, CloseSessionName, CloseSessionInput{SessionID: opened}))
	if !strings.Contains(text, `"structuredContent":{"closed":true}`) {
		t.Errorf("close_session = %s, want closed", text)
	}
	if len(desk.registry.List()) != 0 || !slices.Equal(desk.closedTab, []session.ID{opened}) {
		t.Errorf("%d sessions left and tabs %q closed, want none and %q", len(desk.registry.List()), desk.closedTab, opened)
	}
	expectRefusal(t, call(t, agent, CloseSessionName, CloseSessionInput{SessionID: opened}), unknownSessionText)
}

func TestASessionOfAnotherClientLooksLikeNone(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	owner, intruder := desk.connect(t), desk.connect(t)
	opened := desk.open(t, owner, enabled.ID)
	for _, id := range []session.ID{opened, "no-such-session"} {
		expectRefusal(t, call(t, intruder, CloseSessionName, CloseSessionInput{SessionID: id}), unknownSessionText)
	}
	if len(desk.registry.List()) != 1 || len(desk.closedTab) != 0 {
		t.Error("another client closed the session")
	}
}
