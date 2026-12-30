package app

import "testing"

func TestTheTraySaysWhatThereIsToSee(t *testing.T) {
	for name, c := range map[string]struct {
		look                             trayLook
		mark                             trayMark
		sessions, waiting, agent, tipped string
	}{
		"nothing":      {trayLook{}, trayMarkNone, "No open sessions", "0 requests wait for approval", "Stop agent", "No open sessions"},
		"one of each":  {trayLook{sessions: 1, waiting: 1}, trayMarkWaiting, "1 session open", "1 request waits for approval", "Stop agent", "1 request waits for approval"},
		"many":         {trayLook{sessions: 3, waiting: 2}, trayMarkWaiting, "3 sessions open", "2 requests wait for approval", "Stop agent", "2 requests wait for approval"},
		"stopped":      {trayLook{sessions: 2, isAgentStopped: true}, trayMarkStopped, "2 sessions open", "0 requests wait for approval", "Allow agent again", "Agent stopped"},
		"stopped last": {trayLook{waiting: 1, isAgentStopped: true}, trayMarkStopped, "No open sessions", "1 request waits for approval", "Allow agent again", "Agent stopped"},
	} {
		got := []string{c.look.sessionsText(), c.look.waitingText(), c.look.agentText(), c.look.tooltip()}
		want := []string{c.sessions, c.waiting, c.agent, c.tipped}
		for i := range want {
			if got[i] != want[i] {
				t.Errorf("%s: text = %q, want %q", name, got[i], want[i])
			}
		}
		if c.look.mark() != c.mark {
			t.Errorf("%s: mark = %d, want %d", name, c.look.mark(), c.mark)
		}
	}
}
