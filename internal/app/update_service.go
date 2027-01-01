package app

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync/atomic"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

// updateChanged says that UpdateState would answer something else. It has no data:
// the frontend asks again, so no answer can be older than the last change.
const updateChanged = "update:changed"

// UpdateState is what the interface shows about updates.
//
//	UpdateState{Current: "0.1.0", Updatable: true, Phase: update.PhaseIdle, Available: "0.2.0"}
type UpdateState struct {
	// Current is the running version, or empty in a development build.
	Current string `json:"current"`
	// Updatable tells whether a release can replace this build.
	Updatable bool         `json:"updatable"`
	Phase     update.Phase `json:"phase"`
	// Available is the newer version, or empty when none is known.
	Available     string `json:"available"`
	SizeBytes     int64  `json:"sizeBytes"`
	ReceivedBytes int64  `json:"receivedBytes"`
	// Checked tells whether GitHub answered since Pegasus started.
	Checked bool        `json:"checked"`
	Failure *CodedError `json:"failure"`
	// Automatic tells whether Pegasus looks for updates by itself.
	Automatic bool `json:"automatic"`
	// ActiveSessions is how many sessions a restart ends.
	ActiveSessions int `json:"activeSessions"`
	// ManualCommand installs the version in a terminal. It is empty where Pegasus
	// can do that itself.
	ManualCommand string `json:"manualCommand"`
	// News is what the offered version brings, with those skipped on the way to it, or
	// else what the running one and those before it brought. The newest is first.
	News []VersionNews `json:"news"`
	// Updated tells that this version runs for the first time, in place of an older one.
	Updated bool `json:"updated"`
	// Previous is that older version, or empty when it is not known.
	Previous string `json:"previous"`
}

// releaseUpdater is the part of update.Updater this service uses.
type releaseUpdater interface {
	Build() update.Build
	Status() update.Status
	Start()
	CheckNow() error
	Install() error
	CancelDownload()
	Close()
}

// automaticCheckSetting is the part of update.AutomaticChecks this service uses.
type automaticCheckSetting interface {
	Enabled() bool
	SetEnabled(ctx context.Context, isEnabled bool) error
}

// confirmedClosing closes the window without another question. *WindowCloseGuard
// implements it.
type confirmedClosing interface {
	ConfirmClose()
	UnsavedFiles() int
	UnappliedChanges() int
}

// UpdateService is the frontend's access to updates of Pegasus. Only the interface
// calls it: no tool of the agent reaches it.
//
//	service := NewUpdateService(updater, automatic, deps.registry, deps.closeGuard, running)
type UpdateService struct {
	updater   releaseUpdater
	automatic automaticCheckSetting
	sessions  sessionLister
	window    confirmedClosing
	running   runningNews
	// isRestarting is read by Run once the window closed.
	isRestarting atomic.Bool
}

// NewUpdateService returns the service over updater. It starts and stops it with
// the application.
//
//	application.NewService(NewUpdateService(updater, automatic, deps.registry, deps.closeGuard, running))
func NewUpdateService(
	updater releaseUpdater, automatic automaticCheckSetting, sessions sessionLister, window confirmedClosing,
	running runningNews,
) *UpdateService {
	return &UpdateService{updater: updater, automatic: automatic, sessions: sessions, window: window, running: running}
}

// composeUpdates needs the registry and the close guard. emit is
// (*application.EventManager).Emit, whose data is untyped.
func composeUpdates(
	deps dependencies, database update.Database, build update.Build, emit func(name string, data ...any) bool,
) *UpdateService {
	automatic := update.NewAutomaticChecks(context.Background(), database)
	updater := update.NewUpdater(build, update.Parts{
		Releases:  update.NewGitHub(update.NewTransport()),
		Packages:  update.NewPackageFolder(update.DefaultPackagePath()),
		Installer: update.NewInstaller(update.ExecRunner{}),
		Automatic: automatic, Clock: update.SystemClock{},
	})
	updater.OnChanged(func() { emit(updateChanged) })
	return NewUpdateService(updater, automatic, deps.registry, deps.closeGuard, newsOfRunning(context.Background(), database, build))
}

// installedBuild describes this process. Go reads the path of the executable at
// the start, so an update that replaces the file does not change the answer.
func installedBuild(version string) update.Build {
	return update.NewBuild(version, executablePath())
}

// executablePath returns "" when the system does not tell it.
func executablePath() string {
	executable, err := os.Executable()
	if err != nil {
		slog.Warn("executable_unknown", "error", err.Error())
	}
	return executable
}

// ServiceStartup lets the updater look for updates. Wails calls it.
//
//	err := service.ServiceStartup(ctx, options)
func (u *UpdateService) ServiceStartup(context.Context, application.ServiceOptions) error {
	u.updater.Start()
	return nil
}

// ServiceShutdown ends what the updater is doing. Wails calls it.
//
//	err := service.ServiceShutdown()
func (u *UpdateService) ServiceShutdown() error {
	u.updater.Close()
	return nil
}

// UpdateState returns what there is to show now. An "update:changed" event follows
// every change but the one of ActiveSessions.
//
//	state := service.UpdateState()
func (u *UpdateService) UpdateState() UpdateState {
	build, status := u.updater.Build(), u.updater.Status()
	state := UpdateState{
		Current: build.Version(), Updatable: build.IsUpdatable(), Phase: status.Phase,
		ReceivedBytes: status.Received, Checked: status.HasChecked, Automatic: u.automatic.Enabled(),
		ActiveSessions: len(u.sessions.List()), News: u.running.news,
		Updated: u.running.replaced.IsUpdate, Previous: u.running.replaced.Previous,
	}
	if status.Failure != nil {
		state.Failure = codeError(status.Failure, updateFailureCode)
	}
	if release := status.Available; release != nil {
		state.Available, state.SizeBytes, state.News = release.Version.String(), release.Size, describeNews(status.News)
		if status.NeedsTerminal {
			state.ManualCommand = release.ManualCommand()
		}
	}
	return state
}

// CheckForUpdate asks GitHub for a newer version. It returns at once, and
// UpdateState has the answer or the failure.
//
//	err := service.CheckForUpdate()
func (u *UpdateService) CheckForUpdate() error { return codedUpdateError(u.updater.CheckNow()) }

// InstallUpdate downloads the available version and installs it. It returns at
// once, and UpdateState tells how it goes.
//
//	err := service.InstallUpdate()
func (u *UpdateService) InstallUpdate() error { return codedUpdateError(u.updater.Install()) }

// CancelUpdateDownload stops the download. It does nothing after that.
//
//	service.CancelUpdateDownload()
func (u *UpdateService) CancelUpdateDownload() { u.updater.CancelDownload() }

// SetAutomaticUpdateChecks saves whether Pegasus looks for updates by itself.
//
//	err := service.SetAutomaticUpdateChecks(ctx, false)
func (u *UpdateService) SetAutomaticUpdateChecks(ctx context.Context, isEnabled bool) error {
	if err := u.automatic.SetEnabled(ctx, isEnabled); err != nil {
		return &CodedError{Code: codeUpdateSettingNotSaved, Detail: err.Error()}
	}
	slog.Info("update_automatic_checks_changed", "enabled", isEnabled)
	return nil
}

func codedUpdateError(err error) error {
	if err == nil {
		return nil
	}
	return codeError(err, updateFailureCode)
}

// Failures of an update, translated under errors in locales/en/update.json. One of
// apt brings its own code, update.apt_failed.
const (
	codeUpdateCheck             ErrorCode = "update.check"
	codeUpdateDownload          ErrorCode = "update.download"
	codeUpdateMismatch          ErrorCode = "update.package_mismatch"
	codeUpdateInvalidRelease    ErrorCode = "update.invalid_release"
	codeUpdatePasswordDismissed ErrorCode = "update.password_dismissed"
	codeUpdateNotAuthorized     ErrorCode = "update.not_authorized"
	codeUpdateNoPkexec          ErrorCode = "update.no_pkexec"
	codeUpdateNotUpdatable      ErrorCode = "update.not_updatable"
	codeUpdateNothingToInstall  ErrorCode = "update.nothing_to_install"
	codeUpdateNotInstalled      ErrorCode = "update.not_installed"
	codeUpdateMoreSessions      ErrorCode = "update.more_sessions"
	codeUpdateUnsavedFiles      ErrorCode = "update.unsaved_files"
	codeUpdateUnappliedChanges  ErrorCode = "update.unapplied_changes"
	codeUpdateSettingNotSaved   ErrorCode = "update.setting_not_saved"
	codeUpdateFailure           ErrorCode = "update.unknown"
)

// updateFailureCode goes from the most to the least precise: a package that is not
// the published one is a failed download too, and an unusable release a failed check.
func updateFailureCode(err error) ErrorCode {
	for _, known := range []struct {
		reason error
		code   ErrorCode
	}{
		{update.ErrPackageMismatch, codeUpdateMismatch},
		{update.ErrInvalidRelease, codeUpdateInvalidRelease},
		{update.ErrCheck, codeUpdateCheck},
		{update.ErrDownload, codeUpdateDownload},
		{update.ErrPasswordDismissed, codeUpdatePasswordDismissed},
		{update.ErrNotAuthorized, codeUpdateNotAuthorized},
		{update.ErrNoPkexec, codeUpdateNoPkexec},
		{update.ErrNotUpdatable, codeUpdateNotUpdatable},
		{update.ErrNothingToInstall, codeUpdateNothingToInstall},
	} {
		if errors.Is(err, known.reason) {
			return known.code
		}
	}
	return codeUpdateFailure
}
