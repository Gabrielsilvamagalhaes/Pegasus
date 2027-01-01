package session_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeAgentAccess answers with Allowed, or fails with Err, after Meanwhile if there is one.
type FakeAgentAccess struct {
	Allowed   bool
	Err       error
	Meanwhile func()
}

func (f *FakeAgentAccess) AgentAllowed(context.Context, host.ID) (bool, error) {
	if f.Meanwhile != nil {
		f.Meanwhile()
	}
	return f.Allowed, f.Err
}

// FakeShellServer gives every connection a shell of its own, or fails with Err.
type FakeShellServer struct {
	Err    error
	Shells []*sshtest.FakeShell
}

func (f *FakeShellServer) Dial(context.Context, ssh.Target, ssh.Credential) (ssh.Connection, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	shell := sshtest.NewFakeShell()
	f.Shells = append(f.Shells, shell)
	return &sshtest.FakeConnection{Shell: shell}, nil
}

// StuckEndObserver never lets the end of a session through, as a frontend that
// has not drawn the terminal yet does.
type StuckEndObserver struct {
	*sessiontest.FakeObserver
	Ending chan session.ID
}

func (s StuckEndObserver) SessionEnded(ctx context.Context, id session.ID, _ session.EndReason) {
	s.Ending <- id
	<-ctx.Done()
}

// FakeWallClock stands still until the test moves it.
type FakeWallClock struct{ now time.Time }

func (f *FakeWallClock) Now() time.Time { return f.now }

type agentFixture struct {
	*session.AgentSessions
	clock    *FakeWallClock
	access   *FakeAgentAccess
	server   *FakeShellServer
	prompter *FakeCredentialPrompter
	secrets  *FakeHostSecrets
	registry *session.Registry
	closed   []session.ID
}

func newAgentFixture(t *testing.T, observer session.Observer) *agentFixture {
	t.Helper()
	f := &agentFixture{
		clock:  &FakeWallClock{now: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)},
		access: &FakeAgentAccess{Allowed: true}, server: &FakeShellServer{}, prompter: &FakeCredentialPrompter{},
		secrets: &FakeHostSecrets{},
	}
	f.registry = session.NewRegistry(f.server, observer)
	t.Cleanup(f.registry.Sessions().CloseAll)
	f.prompter.Answers = slices.Repeat([]session.CredentialAnswer{{Secret: "typed"}}, 9)
	sources := session.NewHostPasswords(f.secrets, f.prompter)
	hosts := session.NewHostSessions(FakeSavedHosts{}, f.registry, sources)
	f.AgentSessions = session.NewAgentSessions(f.access, hosts, f.registry).WithClock(f.clock)
	f.Connect("one")
	f.Connect("two")
	f.OnClosed(func(closed session.ClosedByAgent) { f.closed = append(f.closed, closed.SessionID) })
	return f
}

func (f *agentFixture) list(t *testing.T, owner session.OwnerID) []session.AgentSession {
	t.Helper()
	listed, err := f.List(t.Context(), owner)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	return listed
}

func (f *agentFixture) open(t *testing.T, owner session.OwnerID) session.ID {
	t.Helper()
	id, err := f.Open(t.Context(), owner, savedHostID)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	return id
}

// The interface focuses a password question only when the user caused it. One
// that came from the agent as the user's could receive what the user types.
func TestAnAgentSessionIsAlwaysMarkedAsTheAgents(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	announced := []session.Opener{}
	f.registry.OnOpened(func(entry session.Entry) { announced = append(announced, entry.Opener) })
	f.open(t, "one")
	if !slices.Equal(announced, []session.Opener{session.OpenerAgent}) {
		t.Errorf("announced openers = %q, want the agent", announced)
	}
	if len(f.prompter.Questions) != 1 || f.prompter.Questions[0].Opener != session.OpenerAgent {
		t.Errorf("questions = %+v, want one marked as the agent's", f.prompter.Questions)
	}
}

func TestAHostThatIsNotEnabledIsNeverContacted(t *testing.T) {
	broken := errors.New("disk full")
	cases := map[string]struct {
		access FakeAgentAccess
		want   error
	}{
		"switched off": {FakeAgentAccess{}, session.ErrHostNotEnabled},
		"unknown":      {FakeAgentAccess{Err: host.ErrNotFound}, session.ErrHostNotEnabled},
		"unreadable":   {FakeAgentAccess{Allowed: true, Err: broken}, broken},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t, sessiontest.NewFakeObserver())
			*f.access = tc.access
			if _, err := f.Open(t.Context(), "one", savedHostID); !errors.Is(err, tc.want) {
				t.Errorf("Open() error = %v, want %v", err, tc.want)
			}
			if len(f.server.Shells)+len(f.prompter.Questions)+len(f.registry.List()) != 0 {
				t.Error("Open() connected, asked the user or registered a session")
			}
		})
	}
}

func TestAHostDeletedDuringTheCallIsNotEnabled(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	if _, err := f.Open(t.Context(), "one", "deleted"); !errors.Is(err, session.ErrHostNotEnabled) {
		t.Errorf("Open() error = %v, want ErrHostNotEnabled", err)
	}
}

func TestAFailedConnectionKeepsItsReason(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	f.server.Err = ssh.ErrHostKeyDeclined
	_, err := f.Open(t.Context(), "one", savedHostID)
	if !errors.Is(err, session.ErrHostNotConnected) || !errors.Is(err, ssh.ErrHostKeyDeclined) {
		t.Errorf("Open() error = %v, want ErrHostNotConnected and ErrHostKeyDeclined", err)
	}
}

func TestOnlyTheOwnerReachesASession(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	first, second, others := f.open(t, "one"), f.open(t, "one"), f.open(t, "two")
	want := []session.AgentSession{
		{ID: first, HostID: savedHostID, HostName: "web-1", Control: session.ControllerAgent},
		{ID: second, HostID: savedHostID, HostName: "web-1", Control: session.ControllerAgent},
	}
	if got := f.list(t, "one"); !slices.Equal(got, want) {
		t.Errorf("List() = %+v, want %+v", got, want)
	}
	if found, err := f.Find(t.Context(), "one", first); err != nil || found != want[0] {
		t.Errorf("Find() = %+v, %v; want %+v", found, err, want[0])
	}
	for _, id := range []session.ID{others, "never existed"} {
		if err := f.Close(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) {
			t.Errorf("Close(%q) error = %v, want ErrUnknownSession", id, err)
		}
	}
	if len(f.closed) != 0 || len(f.list(t, "two")) != 1 {
		t.Error("a client closed the session of another")
	}
}

func TestASessionTheUserOpenedBelongsToNoAgent(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id, err := f.registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser},
		openRequest(session.TypedPassword{Password: "x"}))
	if err != nil {
		t.Fatal(err)
	}
	for _, owner := range []session.OwnerID{"one", ""} {
		if _, err := f.Find(t.Context(), owner, id); !errors.Is(err, session.ErrUnknownSession) || len(f.list(t, owner)) != 0 {
			t.Errorf("client %q reached the session of the user: %v", owner, err)
		}
	}
}

func TestClosingEndsTheSessionAndTellsOnce(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id := f.open(t, "one")
	if err := f.Close(t.Context(), "one", id); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := f.Close(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("second Close() error = %v, want ErrUnknownSession", err)
	}
	if !slices.Equal(f.closed, []session.ID{id}) || len(f.registry.List()) != 0 {
		t.Errorf("told %q and %d sessions left, want %q and none", f.closed, len(f.registry.List()), id)
	}
}

func TestASessionTheUserClosedIsGoneForTheAgent(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id := f.open(t, "one")
	if err := f.registry.Sessions().Close(id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Find(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) || len(f.list(t, "one")) != 0 {
		t.Errorf("Find() error = %v and %d listed, want ErrUnknownSession and none", err, len(f.list(t, "one")))
	}
	if len(f.closed) != 0 {
		t.Error("the user closing the tab was reported as the agent's doing")
	}
}

func TestAShellThatExitedIsGoneBeforeItsTabShowsIt(t *testing.T) {
	observer := StuckEndObserver{FakeObserver: sessiontest.NewFakeObserver(), Ending: make(chan session.ID, 1)}
	f := newAgentFixture(t, observer)
	id := f.open(t, "one")
	f.server.Shells[0].Exit()
	<-observer.Ending
	if len(f.registry.List()) != 1 {
		t.Fatal("the registry forgot the session before its end was shown")
	}
	if _, err := f.Find(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) || len(f.list(t, "one")) != 0 {
		t.Errorf("Find() error = %v and %d listed, want ErrUnknownSession and none", err, len(f.list(t, "one")))
	}
}

func TestASessionThatEndsWhileItIsLookedUpWasNotTakenByTheUser(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id := f.open(t, "one")
	f.access.Meanwhile = func() {
		for !errors.Is(f.registry.Sessions().Close(id), session.ErrUnknownSession) {
			time.Sleep(time.Millisecond)
		}
	}
	if found, err := f.Find(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() = %+v, %v, want ErrUnknownSession", found, err)
	}
}

func TestReleasingAClientLeavesItsSessionsOpenAndUnowned(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id := f.open(t, "one")
	f.open(t, "two")
	f.Release("one")
	if _, err := f.Find(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() after Release() error = %v, want ErrUnknownSession", err)
	}
	if len(f.registry.List()) != 2 || len(f.list(t, "two")) != 1 {
		t.Errorf("%d sessions live and %d of the other client, want 2 and 1", len(f.registry.List()), len(f.list(t, "two")))
	}
}

func TestAnUnreadableSwitchIsNotMistakenForAnUnknownSession(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id, broken := f.open(t, "one"), errors.New("disk full")
	f.access.Err = broken
	if _, err := f.Find(t.Context(), "one", id); !errors.Is(err, broken) {
		t.Errorf("Find() error = %v, want %v", err, broken)
	}
	if _, err := f.List(t.Context(), "one"); !errors.Is(err, broken) {
		t.Errorf("List() error = %v, want %v", err, broken)
	}
}

func TestEnablingAHostAgainGivesItsSessionsBack(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	id := f.open(t, "one")
	f.access.Allowed = false
	if _, err := f.Find(t.Context(), "one", id); !errors.Is(err, session.ErrUnknownSession) {
		t.Errorf("Find() on a disabled host error = %v, want ErrUnknownSession", err)
	}
	f.access.Allowed = true
	if _, err := f.Find(t.Context(), "one", id); err != nil {
		t.Errorf("Find() after enabling the host again error = %v", err)
	}
}

// failOpening makes one opening fail and returns the error of the next one.
func (f *agentFixture) failOpening(t *testing.T, dialled error, answers int) error {
	t.Helper()
	f.server.Err = dialled
	f.prompter.Answers = f.prompter.Answers[:answers]
	if _, err := f.Open(t.Context(), "one", savedHostID); err == nil {
		t.Fatal("Open() succeeded, want a failure")
	}
	f.server.Err, f.prompter.Questions = nil, nil
	f.prompter.Answers = []session.CredentialAnswer{{Secret: "typed"}}
	_, err := f.Open(t.Context(), "two", savedHostID)
	return err
}

func TestAHostIsLeftAloneForAMinuteAfterARefusedLogin(t *testing.T) {
	declined := fmt.Errorf("%w: %w", ssh.ErrHostKeyRejected, ssh.ErrHostKeyDeclined)
	unanswered := fmt.Errorf("%w: %w", ssh.ErrHostKeyRejected, ssh.ErrHostKeyUnanswered)
	cases := map[string]struct {
		dialled error
		answers int
	}{
		"credential refused by the server": {ssh.ErrAuthRejected, 9},
		"no credential given":              {nil, 0},
		"host key declined":                {declined, 9},
		"host key unanswered":              {unanswered, 9},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			f := newAgentFixture(t, sessiontest.NewFakeObserver())
			if err := f.failOpening(t, tc.dialled, tc.answers); !errors.Is(err, session.ErrHostCoolingDown) {
				t.Errorf("Open() right after error = %v, want ErrHostCoolingDown", err)
			}
			f.clock.now = f.clock.now.Add(session.AgentHostCooldown - time.Second)
			if _, err := f.Open(t.Context(), "one", savedHostID); !errors.Is(err, session.ErrHostCoolingDown) {
				t.Errorf("Open() a second too early error = %v, want ErrHostCoolingDown", err)
			}
			if len(f.prompter.Questions)+len(f.server.Shells) != 0 {
				t.Error("a refused call asked the user or connected")
			}
			f.clock.now = f.clock.now.Add(time.Second)
			f.open(t, "one")
		})
	}
}

func TestAnUnreachableHostMayBeTriedAgainAtOnce(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	if err := f.failOpening(t, ssh.ErrUnreachable, 9); err != nil {
		t.Errorf("Open() after an unreachable server error = %v", err)
	}
}

// Cancelling is up to the agent, so it must not be a way around the cooldown.
func TestACallTheAgentCancelledStartsTheCooldownToo(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	f.server.Err = context.Canceled
	if _, err := f.Open(cancelled, "one", savedHostID); err == nil {
		t.Fatal("Open() succeeded with a cancelled context")
	}
	f.server.Err = nil
	if _, err := f.Open(t.Context(), "one", savedHostID); !errors.Is(err, session.ErrHostCoolingDown) {
		t.Errorf("Open() error = %v, want ErrHostCoolingDown", err)
	}
}

func TestSessionsOfTheUserDoNotCountAsTheAgents(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	for range session.MaxAgentSessions {
		if _, err := f.registry.Open(t.Context(), session.Origin{Opener: session.OpenerUser},
			openRequest(session.TypedPassword{Password: "x"})); err != nil {
			t.Fatal(err)
		}
	}
	f.open(t, "one")
}

// The client knows the ID as soon as it can list its sessions, so another call
// of it can close a session that is still being announced (issue #13).
func TestASessionCannotCloseBeforeItWasAnnounced(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	events := []string{}
	f.OnClosed(func(session.ClosedByAgent) { events = append(events, "closed") })
	f.registry.OnOpened(func(entry session.Entry) {
		if err := f.Close(t.Context(), "one", entry.SessionID); !errors.Is(err, session.ErrUnknownSession) {
			t.Errorf("Close() during the announcement error = %v, want ErrUnknownSession", err)
		}
		events = append(events, "opened")
	})
	id := f.open(t, "one")
	if err := f.Close(t.Context(), "one", id); err != nil {
		t.Errorf("Close() error = %v", err)
	}
	if !slices.Equal(events, []string{"opened", "closed"}) {
		t.Errorf("the screen heard %q, want opened and then closed", events)
	}
}

func TestAPasswordTheServerTookIsSavedWhenTheUserAsked(t *testing.T) {
	f := newAgentFixture(t, sessiontest.NewFakeObserver())
	f.prompter.Answers = []session.CredentialAnswer{{Secret: "typed", Save: true}}
	f.open(t, "one")
	if f.secrets.Password != "typed" {
		t.Errorf("saved password = %q, want the typed one", f.secrets.Password)
	}
}
