package mcp

import (
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func TestListSessionsReturnsOnlyThoseOfTheClient(t *testing.T) {
	desk := newAgentDesk(t)
	web, db := desk.enabledHost(t, "web-1"), desk.enabledHost(t, "db-1")
	agent, other := desk.connect(t), desk.connect(t)
	onWeb, onDB := desk.open(t, agent, web.ID), desk.open(t, agent, db.ID)
	desk.open(t, other, web.ID)
	listed := answered[ListSessionsOutput](t, call(t, agent, ListSessionsName, ListSessionsInput{}))
	want := []ListedSession{
		{SessionID: onWeb, HostID: web.ID, HostName: "web-1", Control: session.ControllerAgent},
		{SessionID: onDB, HostID: db.ID, HostName: "db-1", Control: session.ControllerAgent},
	}
	if !slices.Equal(listed.Sessions, want) {
		t.Errorf("list_sessions = %+v, want %+v", listed.Sessions, want)
	}
}

func TestListSessionsForgetsATabTheUserClosed(t *testing.T) {
	desk := newAgentDesk(t)
	enabled := desk.enabledHost(t, "web-1")
	agent := desk.connect(t)
	opened := desk.open(t, agent, enabled.ID)
	if err := desk.registry.Sessions().Close(opened); err != nil {
		t.Fatal(err)
	}
	text := received(t, call(t, agent, ListSessionsName, ListSessionsInput{}))
	if !strings.Contains(text, `"structuredContent":{"sessions":[]}`) {
		t.Errorf("list_sessions = %s, want an empty list", text)
	}
	expectRefusal(t, call(t, agent, CloseSessionName, CloseSessionInput{SessionID: opened}), unknownSessionText)
}
