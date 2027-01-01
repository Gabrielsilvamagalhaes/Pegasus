package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// Failure codes of this service, translated under errors in locales/en/systemd.json. The
// others come from package systemd.
const (
	codeSystemdSessionEnded ErrorCode = "systemd.session_ended"
	codeSystemdUnknown      ErrorCode = "systemd.unknown"
)

// serviceLogsProgram is the tab that follows the log of a service.
const serviceLogsProgram session.ProgramKind = "service-logs"

const (
	systemdReadLimit = 30 * time.Second
	// systemdActionLimit is above the 90 seconds that systemd gives a service to stop, and
	// then again to start.
	systemdActionLimit = 5 * time.Minute
)

// systemdServers finds the server of a session, and the host and login it is of.
type systemdServers interface {
	systemdServer(id session.ID) (systemd.Server, error)
	entry(id session.ID) (session.Entry, error)
}

func (s sessionServers) systemdServer(id session.ID) (systemd.Server, error) {
	return s.registry.Tunnel(id)
}

// rootPasswords is the part of savedSudoPasswords that an action on a service uses.
type rootPasswords interface {
	SudoPassword(ctx context.Context, id host.ID, login ssh.Target) (vault.Secret, error)
	NoteRefused(id host.ID)
	save(ctx context.Context, id host.ID, password vault.Secret) error
}

// SystemdService is the user's access to the services of a server, over the connection of
// a live session. It has no MCP counterpart: no agent reaches it.
//
//	service := NewSystemdService(servers, deps.sudo.passwords, registry, agentSessions)
type SystemdService struct {
	servers   systemdServers
	passwords rootPasswords
	programs  programOpener
	privacy   privacyKeeper
}

// NewSystemdService returns the service.
//
//	application.NewService(NewSystemdService(servers, deps.sudo.passwords, deps.registry, deps.agentSessions))
func NewSystemdService(
	servers systemdServers, passwords rootPasswords, programs programOpener, privacy privacyKeeper,
) *SystemdService {
	return &SystemdService{servers: servers, passwords: passwords, programs: programs, privacy: privacy}
}

// SystemdOverview reads the services of a server.
//
//	overview, err := service.SystemdOverview(ctx, id)
func (s *SystemdService) SystemdOverview(ctx context.Context, id session.ID) (systemd.Overview, error) {
	ctx, cancel := context.WithTimeout(ctx, systemdReadLimit)
	defer cancel()
	server, err := s.servers.systemdServer(id)
	if err != nil {
		return systemd.Overview{}, codeError(err, systemdFailureCode)
	}
	overview, err := systemd.ReadOverview(ctx, server)
	if err != nil {
		return systemd.Overview{}, codeError(err, systemdFailureCode)
	}
	return overview, nil
}

// SystemdChange is what the user asked to do with a service.
//
//	change := SystemdChange{Action: systemd.Restart, Unit: "nginx.service"}
type SystemdChange struct {
	Action systemd.Action   `json:"action"`
	Unit   systemd.UnitName `json:"unit"`
	// Password is the one of sudo that the user typed. It is empty the first time: most
	// servers then ask for it with systemd.NeedsPassword.
	Password vault.Secret `json:"password"`
	// KeepPassword saves the password with the host once sudo took it.
	KeepPassword bool `json:"keepPassword"`
}

// SystemdOutcome is what became of a change that systemd made.
//
//	if outcome.Aftermath.HasFailed { show(outcome.Aftermath.Seconds) }
type SystemdOutcome struct {
	Aftermath systemd.Aftermath `json:"aftermath"`
	// KeepFailure is why the password was not saved. The service changed all the same.
	KeepFailure ErrorCode `json:"keepFailure"`
}

// ChangeSystemdService starts, stops, restarts or reloads a service. After a start it also
// looks whether the service stays up. Where sudo wants a password it uses the saved one of
// the host, and fails with systemd.NeedsPassword without any.
//
//	outcome, err := service.ChangeSystemdService(ctx, id, change)
func (s *SystemdService) ChangeSystemdService(
	ctx context.Context, id session.ID, change SystemdChange,
) (SystemdOutcome, error) {
	ctx, cancel := context.WithTimeout(ctx, systemdActionLimit)
	defer cancel()
	outcome, err := s.change(ctx, id, change)
	slog.Info("systemd_service_changed", "session_id", id, "action", change.Action, "ok", err == nil)
	if err != nil {
		return SystemdOutcome{}, codeError(err, systemdFailureCode)
	}
	return outcome, nil
}

func (s *SystemdService) change(ctx context.Context, id session.ID, change SystemdChange) (SystemdOutcome, error) {
	server, err := s.servers.systemdServer(id)
	if err != nil {
		return SystemdOutcome{}, err
	}
	entry, err := s.servers.entry(id)
	if err != nil {
		return SystemdOutcome{}, err
	}
	if err := s.act(ctx, server, entry, change); err != nil {
		return SystemdOutcome{}, err
	}
	outcome := SystemdOutcome{KeepFailure: s.keep(ctx, entry, change)}
	if change.Action == systemd.Start || change.Action == systemd.Restart {
		outcome.Aftermath, err = systemd.Watch(ctx, server, change.Unit)
	}
	return outcome, err
}

// act gives sudo at most one password for a click of the user: several wrong ones can lock
// the account.
func (s *SystemdService) act(
	ctx context.Context, server systemd.Server, entry session.Entry, change SystemdChange,
) error {
	if change.Password != "" {
		if err := checkSudoPassword(change.Password); err != nil {
			return err
		}
		return systemd.Act(ctx, server, change.Action, change.Unit, change.Password)
	}
	err := systemd.Act(ctx, server, change.Action, change.Unit, "")
	if entry.HostID == "" || !isSystemdFailure(err, systemd.NeedsPassword) {
		return err
	}
	return s.actWithSaved(ctx, server, entry, change, err)
}

// actWithSaved returns needsPassword where the user has to type the password after all.
func (s *SystemdService) actWithSaved(
	ctx context.Context, server systemd.Server, entry session.Entry, change SystemdChange, needsPassword error,
) error {
	saved, err := s.passwords.SudoPassword(ctx, entry.HostID, loginOf(entry))
	if err != nil {
		return needsPassword
	}
	err = systemd.Act(ctx, server, change.Action, change.Unit, saved)
	if isSystemdFailure(err, systemd.WrongPassword) {
		s.passwords.NoteRefused(entry.HostID)
		return needsPassword
	}
	return err
}

func (s *SystemdService) keep(ctx context.Context, entry session.Entry, change SystemdChange) ErrorCode {
	if !change.KeepPassword || change.Password == "" || entry.HostID == "" {
		return ""
	}
	if err := s.passwords.save(ctx, entry.HostID, change.Password); err != nil {
		return codeError(err, sudoFailureCode).Code
	}
	return ""
}

// FollowSystemdLogs opens the log of a service in a tab of its own, which no agent can use
// until the user says so. name is the title of the tab.
//
//	opened, err := service.FollowSystemdLogs(ctx, id, "nginx.service", "nginx", size)
func (s *SystemdService) FollowSystemdLogs(
	ctx context.Context, id session.ID, unit systemd.UnitName, name string, size TerminalSize,
) (session.ID, error) {
	ctx, cancel := context.WithTimeout(ctx, systemdReadLimit)
	defer cancel()
	command, err := systemd.LogsCommand(unit)
	if err != nil {
		return "", codeError(err, systemdFailureCode)
	}
	program := session.Program{Kind: serviceLogsProgram, Name: name}
	opened, err := s.programs.OpenProgram(ctx, id, program, command, ssh.WindowSize(size))
	if err != nil {
		return "", codeError(err, systemdFailureCode)
	}
	s.privacy.KeepPrivacy(opened)
	return opened, nil
}

func isSystemdFailure(err error, kind systemd.FailureKind) bool {
	var failure *systemd.Failure
	return errors.As(err, &failure) && failure.Kind == kind
}

// systemdFailureCode covers what carries no code of its own.
func systemdFailureCode(err error) ErrorCode {
	if errors.Is(err, session.ErrUnknownSession) || errors.Is(err, ssh.ErrConnectionLost) {
		return codeSystemdSessionEnded
	}
	return codeSystemdUnknown
}
