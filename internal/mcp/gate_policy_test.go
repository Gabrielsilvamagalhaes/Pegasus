package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// policedSession is the one session of FakePolicedSessions.
const policedSession session.ID = "s1"

// FakePolicedSessions has one session, of whichever client asks unless Err is
// set. Login is who it logged in as.
type FakePolicedSessions struct {
	Err     error
	Login   string
	Missing bool
	Ran     []string
	Asked   []string
}

func (f *FakePolicedSessions) Find(_ context.Context, _ session.OwnerID, id session.ID) (session.AgentSession, error) {
	return session.AgentSession{ID: id, HostID: "h1"}, f.Err
}

func (f *FakePolicedSessions) List() []session.Entry {
	other := session.Entry{SessionID: "s0", HostID: "h0", User: "other"}
	if f.Missing {
		return []session.Entry{other}
	}
	return []session.Entry{other, {SessionID: policedSession, HostID: "h1", Address: "203.0.113.7", Port: 22, User: f.Login}}
}

func (f *FakePolicedSessions) RunCommand(
	_ context.Context, _ session.OwnerID, _ session.ID, command string,
) (session.CommandReport, error) {
	f.Ran = append(f.Ran, command)
	return session.CommandReport{State: session.CommandCompleted}, nil
}

func (f *FakePolicedSessions) CheckCommand(
	ctx context.Context, owner session.OwnerID, id session.ID, _ string,
) (session.AgentSession, error) {
	return f.Find(ctx, owner, id)
}

func (f *FakePolicedSessions) SessionEnd(session.ID) <-chan struct{} { return nil }

// Ask denies everything, so what ran was allowed by the policy.
func (f *FakePolicedSessions) Ask(_ context.Context, request approval.Request) (approval.Decision, error) {
	f.Asked = append(f.Asked, request.Text)
	return approval.Decision{Verdict: approval.Denied}, nil
}

// FakeSessionPolicies returns Policy for the login it expects.
type FakeSessionPolicies struct {
	Policy policy.Policy
	Err    error
	Logins []ssh.Target
}

func (f *FakeSessionPolicies) SessionPolicy(_ context.Context, _ host.ID, login ssh.Target) (policy.Policy, error) {
	f.Logins = append(f.Logins, login)
	return f.Policy, f.Err
}

func runPoliced(t *testing.T, sessions *FakePolicedSessions, policies *FakeSessionPolicies, commands ...string) {
	t.Helper()
	agent := serve(t, Setup{
		Tools: []Tool{NewRunCommandTool(sessions)},
		Gates: []Gate{NewPolicyGate(sessions, sessions, policies), NewApprovalGate(sessions, sessions)},
	}).connect(t)
	for _, command := range commands {
		call(t, agent, RunCommandName, RunCommandInput{SessionID: policedSession, Command: command})
	}
}

func TestThePolicyGateSparesTheUserWhatThePolicyAllows(t *testing.T) {
	list := policy.DefaultAllowlist()
	for _, tc := range []struct {
		level      policy.Level
		login      string
		ran, asked int
	}{
		{policy.ApproveAll, "deploy", 0, 2},
		{policy.Allowlist, "deploy", 1, 1},
		{policy.Automatic, "deploy", 2, 0},
		{policy.Automatic, "root", 1, 1},
	} {
		t.Run(string(tc.level)+" as "+tc.login, func(t *testing.T) {
			sessions := &FakePolicedSessions{Login: tc.login}
			policies := &FakeSessionPolicies{Policy: policy.Policy{Level: tc.level, Allowlist: list}}
			runPoliced(t, sessions, policies, "ls -la", "ls -la; id")
			if len(sessions.Ran) != tc.ran || len(sessions.Asked) != tc.asked {
				t.Errorf("ran %q and asked about %q, want %d and %d", sessions.Ran, sessions.Asked, tc.ran, tc.asked)
			}
			want := ssh.Target{Endpoint: ssh.Endpoint{Address: "203.0.113.7", Port: 22}, User: tc.login}
			if len(policies.Logins) != 2 || policies.Logins[0] != want {
				t.Errorf("the policy was read for %+v, want it twice for the login of the session", policies.Logins)
			}
		})
	}
}

func TestThePolicyGateAsksWhenItCannotTell(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	for name, tc := range map[string]struct {
		sessions *FakePolicedSessions
		policies *FakeSessionPolicies
	}{
		"host deleted":      {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: automatic, Err: host.ErrNotFound}},
		"host edited":       {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: automatic, Err: host.ErrLoginChanged}},
		"database failure":  {&FakePolicedSessions{}, &FakeSessionPolicies{Policy: automatic, Err: errors.New("disk full")}},
		"unreadable policy": {&FakePolicedSessions{}, &FakeSessionPolicies{}},
		"invalid list": {&FakePolicedSessions{}, &FakeSessionPolicies{
			Policy: policy.Policy{Level: policy.Automatic, Allowlist: []policy.Entry{"a;b"}},
		}},
		"unregistered session": {&FakePolicedSessions{Missing: true}, &FakeSessionPolicies{Policy: automatic}},
	} {
		t.Run(name, func(t *testing.T) {
			runPoliced(t, tc.sessions, tc.policies, "ls")
			if len(tc.sessions.Ran) != 0 || len(tc.sessions.Asked) != 1 {
				t.Errorf("ran %q and asked about %q, want only the question", tc.sessions.Ran, tc.sessions.Asked)
			}
		})
	}
}

func TestThePolicyGateDecidesNothingAboutASessionOfAnotherClient(t *testing.T) {
	sessions := &FakePolicedSessions{Err: session.ErrUnknownSession}
	policies := &FakeSessionPolicies{Policy: policy.Policy{Level: policy.Automatic}}
	runPoliced(t, sessions, policies, "ls")
	if len(sessions.Ran) != 0 || len(sessions.Asked) != 0 || len(policies.Logins) != 0 {
		t.Errorf("ran %q, asked %q and read %d policies; want nothing", sessions.Ran, sessions.Asked, len(policies.Logins))
	}
}

func TestThePolicyGateLeavesOtherToolsAlone(t *testing.T) {
	audit := FakeAuditGate{Decisions: make(chan CallDecision, 1)}
	agent := serve(t, Setup{
		Tools: []Tool{NewListHostsTool(&FakeAgentHostLister{})}, Gates: []Gate{audit, NewPolicyGate(nil, nil, nil)},
	}).connect(t)
	if result := callListHosts(t, agent); result.IsError {
		t.Errorf("list_hosts = %s", received(t, result))
	}
	if decision := receive(t, audit.Decisions); decision != Undecided {
		t.Errorf("decision = %q, want none", decision)
	}
}
