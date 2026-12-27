package session_test

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func TestOnlySessionsOfAgentsAreInterrupted(t *testing.T) {
	server := &sessiontest.FakeIntegratedServer{}
	registry := session.NewRegistry(server, sessiontest.NewFakeObserver())
	t.Cleanup(registry.Sessions().CloseAll)
	for _, opener := range []session.Opener{session.OpenerUser, session.OpenerAgent} {
		source := &sessiontest.FakeCredentialSource{Credentials: []ssh.Credential{ssh.Password("x")}}
		if _, err := registry.Open(t.Context(), session.Origin{Opener: opener},
			session.OpenRequest{Credentials: source}); err != nil {
			t.Fatal(err)
		}
	}
	sent, err := registry.InterruptAgentSessions()
	if sent != 1 || err != nil {
		t.Fatalf("InterruptAgentSessions() = %d, %v; want 1", sent, err)
	}
	if strings.Contains(server.Shell(0).Typed(), "\x03") || !strings.Contains(server.Shell(1).Typed(), "\x03") {
		t.Errorf("typed %q and %q, want Ctrl+C in the second only", server.Shell(0).Typed(), server.Shell(1).Typed())
	}
}
