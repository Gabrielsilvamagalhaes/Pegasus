package app

import (
	"cmp"
	"context"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

// codeServerAlertNotSaved is translated under errors in locales/en/serveralert.json.
const codeServerAlertNotSaved ErrorCode = "serveralert.not_saved"

const (
	// serverAlertsChanged tells that the alerts or the limits are to be read again.
	serverAlertsChanged = "serveralert:changed"
	// serverAlertsRaised carries what the window tells of.
	serverAlertsRaised = "serveralert:raised"
)

// ServerAlertsRaised is the payload of "serveralert:raised": alerts the user hears of for
// the first time, while they look at the window.
//
//	emit("serveralert:raised", ServerAlertsRaised{Alerts: untold})
type ServerAlertsRaised struct {
	Alerts []serveralert.Alert `json:"alerts"`
}

// serverLimitBook is the part of serveralert.LimitBook this service uses.
type serverLimitBook interface {
	LimitsOf(server serveralert.Server) serveralert.ServerLimits
	SetShared(ctx context.Context, limits serveralert.Limits) error
	SetOwn(ctx context.Context, server serveralert.Server, limits serveralert.Limits) error
	DropOwn(ctx context.Context, server serveralert.Server) error
}

// serverWatcher is the part of serveralert.Watcher this service uses.
type serverWatcher interface {
	Alerts() []serveralert.Alert
	NoteLimits()
	Close()
}

// serverAlertNoticeSetting is the part of serveralert.NoticeSetting this package uses.
type serverAlertNoticeSetting interface {
	Enabled() bool
	SetEnabled(ctx context.Context, isEnabled bool) error
}

// ServerAlertService shows the user which connected servers are above their limits, and
// lets them choose the limits. It has no MCP counterpart: no agent reaches it.
//
//	service := NewServerAlertService(watcher, book, setting, emit)
type ServerAlertService struct {
	watcher serverWatcher
	limits  serverLimitBook
	notices serverAlertNoticeSetting
	emit    func(string, ...any) bool
}

// NewServerAlertService returns the service. It closes watcher with the application.
//
//	application.NewService(NewServerAlertService(watcher, book, setting, wails.Event.Emit))
func NewServerAlertService(
	watcher serverWatcher, limits serverLimitBook, notices serverAlertNoticeSetting, emit func(string, ...any) bool,
) *ServerAlertService {
	return &ServerAlertService{watcher: watcher, limits: limits, notices: notices, emit: emit}
}

// composeServerAlerts builds what watches the sessions of the registry from now on.
func composeServerAlerts(
	deps *dependencies, database *sqlitedb.Database, emit func(string, ...any) bool, focus *windowFocus,
) *ServerAlertService {
	book := serveralert.NewLimitBook(context.Background(), database)
	setting := serveralert.NewNoticeSetting(context.Background(), database)
	watcher := serveralert.NewWatcher(sessionFleet{deps.registry}, book, time.Now)
	notices := serverAlertNotices{notifier: deps.notifier, sessions: deps.registry, focus: focus, setting: setting, emit: emit}
	watcher.OnChanged(notices.onChanged)
	deps.registry.OnOpened(func(session.Entry) { watcher.NoteConnections() })
	deps.registry.OnEnded(watcher.NoteConnections)
	watcher.Start()
	return NewServerAlertService(watcher, book, setting, emit)
}

// ServiceShutdown stops reading the servers. Wails calls it.
//
//	err := service.ServiceShutdown()
func (s *ServerAlertService) ServiceShutdown() error {
	s.watcher.Close()
	return nil
}

// ListServerAlerts returns what is above its limit now.
//
//	alerts := service.ListServerAlerts()
func (s *ServerAlertService) ListServerAlerts() []serveralert.Alert { return s.watcher.Alerts() }

// ServerLimits returns the limits that count for a server.
//
//	limits := service.ServerLimits(server)
func (s *ServerAlertService) ServerLimits(server serveralert.Server) serveralert.ServerLimits {
	return s.limits.LimitsOf(server)
}

// SaveSharedLimits saves the limits of every server that has none of its own.
//
//	err := service.SaveSharedLimits(ctx, limits)
func (s *ServerAlertService) SaveSharedLimits(ctx context.Context, limits serveralert.Limits) error {
	return s.noteSaved(s.limits.SetShared(ctx, limits))
}

// SaveOwnLimits saves limits that count for one server only.
//
//	err := service.SaveOwnLimits(ctx, server, limits)
func (s *ServerAlertService) SaveOwnLimits(ctx context.Context, server serveralert.Server, limits serveralert.Limits) error {
	return s.noteSaved(s.limits.SetOwn(ctx, server, limits))
}

// UseSharedLimits has a server follow the limits of every server again.
//
//	err := service.UseSharedLimits(ctx, server)
func (s *ServerAlertService) UseSharedLimits(ctx context.Context, server serveralert.Server) error {
	return s.noteSaved(s.limits.DropOwn(ctx, server))
}

// noteSaved tells every open view, because shared limits count for all of them.
func (s *ServerAlertService) noteSaved(err error) error {
	if err != nil {
		return &CodedError{Code: codeServerAlertNotSaved, Detail: err.Error()}
	}
	s.watcher.NoteLimits()
	s.emit(serverAlertsChanged)
	return nil
}

// ServerAlertNotices tells whether the desktop tells of an alert.
//
//	shown := service.ServerAlertNotices()
func (s *ServerAlertService) ServerAlertNotices() bool { return s.notices.Enabled() }

// SetServerAlertNotices saves whether the desktop tells of an alert.
//
//	err := service.SetServerAlertNotices(ctx, false)
func (s *ServerAlertService) SetServerAlertNotices(ctx context.Context, isEnabled bool) error {
	if err := s.notices.SetEnabled(ctx, isEnabled); err != nil {
		return &CodedError{Code: codeServerAlertNotSaved, Detail: err.Error()}
	}
	slog.Info("server_alert_notices_changed", "enabled", isEnabled)
	return nil
}

// fleetRegistry is the part of session.Registry a sessionFleet uses.
type fleetRegistry interface {
	sessionLister
	Tunnel(id session.ID) (session.Tunnel, error)
}

// sessionFleet is the serveralert.Fleet of the live sessions, whoever opened them.
type sessionFleet struct{ registry fleetRegistry }

// ConnectedServers implements serveralert.Fleet. A server with several sessions is read
// over the oldest one.
//
//	connected := sessionFleet{registry}.ConnectedServers()
func (f sessionFleet) ConnectedServers() []serveralert.ConnectedServer {
	var connected []serveralert.ConnectedServer
	seen := map[serveralert.Server]bool{}
	for _, entry := range f.registry.List() {
		server := serverOf(entry)
		if seen[server] {
			continue
		}
		tunnel, err := f.registry.Tunnel(entry.SessionID)
		if err != nil {
			continue
		}
		seen[server] = true
		connected = append(connected, serveralert.ConnectedServer{
			Server: server, Name: cmp.Or(entry.Label, server.String()), Connection: tunnel,
		})
	}
	return connected
}

func serverOf(entry session.Entry) serveralert.Server {
	return serveralert.Server{User: entry.User, Address: entry.Address, Port: entry.Port}
}
