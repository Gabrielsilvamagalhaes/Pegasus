package app

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

// FakeServerWatcher holds the alerts and counts what it is told.
type FakeServerWatcher struct {
	Found  []serveralert.Alert
	Noted  int
	Closed bool
}

func (f *FakeServerWatcher) Alerts() []serveralert.Alert { return f.Found }
func (f *FakeServerWatcher) NoteLimits()                 { f.Noted++ }
func (f *FakeServerWatcher) Close()                      { f.Closed = true }

// FakeLimitBook keeps limits in memory and fails to save with Err.
type FakeLimitBook struct {
	Shared serveralert.Limits
	Own    map[serveralert.Server]serveralert.Limits
	Err    error
}

func (f *FakeLimitBook) LimitsOf(server serveralert.Server) serveralert.ServerLimits {
	if own, isOwn := f.Own[server]; isOwn {
		return serveralert.ServerLimits{Limits: own, IsOwn: true}
	}
	return serveralert.ServerLimits{Limits: f.Shared}
}

func (f *FakeLimitBook) SetShared(_ context.Context, limits serveralert.Limits) error {
	if f.Err == nil {
		f.Shared = limits
	}
	return f.Err
}

func (f *FakeLimitBook) SetOwn(_ context.Context, server serveralert.Server, limits serveralert.Limits) error {
	if f.Err == nil {
		f.Own[server] = limits
	}
	return f.Err
}

func (f *FakeLimitBook) DropOwn(_ context.Context, server serveralert.Server) error {
	if f.Err == nil {
		delete(f.Own, server)
	}
	return f.Err
}

// FakeFleetRegistry has a tunnel for every session but those in Ended.
type FakeFleetRegistry struct {
	FakeSessionLister
	Ended []session.ID
}

func (f *FakeFleetRegistry) Tunnel(id session.ID) (session.Tunnel, error) {
	if slices.Contains(f.Ended, id) {
		return session.Tunnel{}, session.ErrUnknownSession
	}
	return session.Tunnel{}, nil
}

var (
	savedServer = serveralert.Server{User: "deploy", Address: "203.0.113.7", Port: 22}
	typedServer = serveralert.Server{User: "root", Address: "203.0.113.8", Port: 22}
)

func alertSessions() []session.Entry {
	return []session.Entry{
		{SessionID: "typed", Address: "203.0.113.8", Port: 22, User: "root"},
		{SessionID: "ended", HostID: "h", Label: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"},
		{SessionID: "first", HostID: "h", Label: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"},
		{SessionID: "second", HostID: "h", Label: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy"},
	}
}

func TestEachConnectedServerIsWatchedOnce(t *testing.T) {
	registry := &FakeFleetRegistry{FakeSessionLister{Entries: alertSessions()}, []session.ID{"ended"}}
	var names []string
	for _, connected := range (sessionFleet{registry}).ConnectedServers() {
		names = append(names, connected.Name)
	}
	if want := []string{"root@203.0.113.8:22", "web-1"}; !slices.Equal(names, want) {
		t.Errorf("ConnectedServers() = %q, want %q", names, want)
	}
}

func TestSavedLimitsAreComparedAtOnceAndTold(t *testing.T) {
	watcher, book := &FakeServerWatcher{}, &FakeLimitBook{Own: map[serveralert.Server]serveralert.Limits{}}
	var events []string
	service := NewServerAlertService(watcher, book, &FakeNoticeSetting{}, func(name string, _ ...any) bool {
		events = append(events, name)
		return true
	})
	limits := serveralert.DefaultLimits()
	if err := service.SaveOwnLimits(t.Context(), savedServer, limits); err != nil || !service.ServerLimits(savedServer).IsOwn {
		t.Errorf("SaveOwnLimits() = %v, and the server has none of its own", err)
	}
	if err := service.UseSharedLimits(t.Context(), savedServer); err != nil || service.ServerLimits(savedServer).IsOwn {
		t.Errorf("UseSharedLimits() = %v, and the server keeps its own", err)
	}
	if err := service.SaveSharedLimits(t.Context(), limits); err != nil || service.ServerLimits(typedServer).Limits != limits {
		t.Errorf("SaveSharedLimits() = %v, and another server does not follow", err)
	}
	if watcher.Noted != 3 || len(events) != 3 {
		t.Errorf("%d comparisons and events %q, want 3 of each", watcher.Noted, events)
	}
	book.Err = errors.New("disk full")
	expectCode(t, service.SaveSharedLimits(t.Context(), limits), codeServerAlertNotSaved)
	if err := service.ServiceShutdown(); err != nil || !watcher.Closed || watcher.Noted != 3 {
		t.Error("a failure was noted as a change, or the watcher goes on")
	}
}

func TestTheUserTurnsNoticesOfServersOff(t *testing.T) {
	setting := &FakeNoticeSetting{}
	service := NewServerAlertService(&FakeServerWatcher{}, nil, setting, nil)
	if err := service.SetServerAlertNotices(t.Context(), false); err != nil || service.ServerAlertNotices() {
		t.Errorf("SetServerAlertNotices(false) = %v and it is %t", err, service.ServerAlertNotices())
	}
	setting.Err = errors.New("disk full")
	expectCode(t, service.SetServerAlertNotices(t.Context(), true), codeServerAlertNotSaved)
}

func TestAnAlertIsToldWhereTheUserIs(t *testing.T) {
	disk := serveralert.Alert{Server: savedServer, Metric: serveralert.Storage, MountedOn: "/srv", Percent: 93, Limit: 90}
	cpu := serveralert.Alert{Server: savedServer, Metric: serveralert.CPU, Percent: 96, Limit: 90}
	memory := serveralert.Alert{Server: typedServer, Metric: serveralert.Memory, Percent: 96, Limit: 80}
	onDesktop := []string{
		"web-1: The CPU has been above 90% for 5 minutes. /srv is 93% full.",
		"A connected server: Memory has been above 80% for 5 minutes.",
	}
	for name, c := range map[string]struct {
		isFocused, isOff bool
		shown, events    []string
	}{
		"away":             {shown: onDesktop, events: []string{serverAlertsChanged}},
		"in the window":    {isFocused: true, events: []string{serverAlertsChanged, serverAlertsRaised}},
		"away, turned off": {isOff: true, events: []string{serverAlertsChanged, serverAlertsRaised}},
	} {
		t.Run(name, func(t *testing.T) {
			notifier, focus, setting := &FakeNotifier{Shown: make(chan string, 9)}, &windowFocus{}, &FakeNoticeSetting{}
			focus.hasFocus.Store(c.isFocused)
			setting.Off.Store(c.isOff)
			var events []string
			notices := serverAlertNotices{
				notifier: notifier, sessions: &FakeSessionLister{Entries: alertSessions()}, focus: focus, setting: setting,
				emit: func(name string, _ ...any) bool { events = append(events, name); return true },
			}
			notices.onChanged([]serveralert.Alert{cpu, disk, memory})
			close(notifier.Shown)
			var shown []string
			for text := range notifier.Shown {
				shown = append(shown, text)
			}
			if !slices.Equal(shown, c.shown) || !slices.Equal(events, c.events) {
				t.Errorf("shown %q with events %q, want %q with %q", shown, events, c.shown, c.events)
			}
		})
	}
}

// The server writes where a disk is, and a desktop may read markup.
func TestANoticeNamesOnlyAPlainPlace(t *testing.T) {
	for place, want := range map[string]string{
		"/srv/my files": "/srv/my files", "/a<b>x</b>": "A disk", "/a\nb": "A disk", "/" + string(make([]byte, 99)): "A disk",
	} {
		if got := noticePlace(place); got != want {
			t.Errorf("noticePlace(%q) = %q, want %q", place, got, want)
		}
	}
}
