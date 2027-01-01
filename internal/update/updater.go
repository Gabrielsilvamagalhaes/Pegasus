package update

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"time"
)

const (
	checkTimeout    = 20 * time.Second
	downloadTimeout = 30 * time.Minute
	// closeGrace is how long Close waits. Only apt takes longer, which nothing of
	// the user can stop.
	closeGrace = 2 * time.Second
)

// Reasons why a step did not start or did not succeed.
var (
	// ErrNotUpdatable means that this build is no installed release.
	ErrNotUpdatable = errors.New("this Pegasus was not installed from a release")
	// ErrNothingToInstall means that no newer version is known, or that a step is
	// already in progress.
	ErrNothingToInstall = errors.New("nothing to install now")
	// ErrCheck is in every failure to learn what the latest version is.
	ErrCheck = errors.New("look for a new version")
	// ErrDownload is in every failure to get the package.
	ErrDownload = errors.New("download the package")
)

// Phase is what the updater is doing.
//
//	if status.Phase == update.PhaseInstalled { offerRestart() }
type Phase string

// Phases of an update.
const (
	PhaseIdle        Phase = "idle"
	PhaseChecking    Phase = "checking"
	PhaseDownloading Phase = "downloading"
	// PhaseInstalling includes the question for the administrator password.
	PhaseInstalling Phase = "installing"
	// PhaseInstalled lasts until Pegasus restarts: what runs is the old version.
	PhaseInstalled Phase = "installed"
)

// Status is what there is to show about updates.
//
//	status := updater.Status()
type Status struct {
	Phase Phase
	// Available is the newer version, or nil when none is known.
	Available *Release
	// News is what Available and the versions skipped on the way to it bring, the newest
	// first. It is empty when they do not say, or when GitHub did not answer.
	News []VersionNews
	// Received is how many bytes of it arrived.
	Received int64
	// HasChecked tells whether GitHub answered since Pegasus started.
	HasChecked bool
	// Failure is why the last step that the user asked for failed, or nil. What
	// fails in an automatic check is only logged.
	Failure error
	// NeedsTerminal tells that the user has to install Available by hand.
	NeedsTerminal bool
}

// Releases tells what was published. *GitHub implements it.
//
//	var releases update.Releases = update.NewGitHub(update.NewTransport())
type Releases interface {
	Latest(ctx context.Context) (Release, error)
	News(ctx context.Context) ([]VersionNews, error)
	Open(ctx context.Context, release Release) (io.ReadCloser, error)
}

// Packages keeps what was downloaded. *PackageFolder implements it.
//
//	var packages update.Packages = update.NewPackageFolder(update.DefaultPackagePath())
type Packages interface {
	Save(release Release, body io.Reader, onReceived func(received int64)) error
	Verify(release Release) (string, error)
	Prune(isKept func(Version) bool) error
}

// PackageInstaller installs a package. *Installer implements it.
//
//	var installer update.PackageInstaller = update.NewInstaller(update.ExecRunner{})
type PackageInstaller interface {
	Ready() error
	Install(ctx context.Context, path string) error
}

// CheckSwitch tells whether to look for updates without being asked.
// *AutomaticChecks implements it.
//
//	var automatic update.CheckSwitch = update.NewAutomaticChecks(ctx, database)
type CheckSwitch interface{ Enabled() bool }

// Parts are what an Updater works with.
//
//	parts := update.Parts{Releases: github, Packages: folder, Installer: installer, Automatic: automatic, Clock: update.SystemClock{}}
type Parts struct {
	Releases  Releases
	Packages  Packages
	Installer PackageInstaller
	Automatic CheckSwitch
	Clock     Clock
}

// Updater takes the application from one release to the next, one step at a time.
// It is safe for concurrent use.
//
//	updater := update.NewUpdater(build, parts)
//	updater.OnChanged(announce)
//	updater.Start()
//	defer updater.Close()
type Updater struct {
	build Build
	parts Parts
	// onChanged is set before there is anything to tell.
	onChanged func()

	running context.Context
	stop    context.CancelFunc
	working sync.WaitGroup

	// announcing keeps the listener in the order of the changes.
	announcing sync.Mutex
	mutex      sync.Mutex
	status     Status
	// isAsked tells that the user waits for the check in progress.
	isAsked bool
	// cancelDownload ends the download in progress.
	cancelDownload context.CancelFunc
}

// NewUpdater returns an updater for build that does nothing until Start.
//
//	updater := update.NewUpdater(build, parts)
func NewUpdater(build Build, parts Parts) *Updater {
	running, stop := context.WithCancel(context.Background())
	return &Updater{
		build: build, parts: parts, onChanged: func() {},
		running: running, stop: stop, status: Status{Phase: PhaseIdle},
	}
}

// OnChanged has listener told after every change of Status. Call it before
// Start.
//
//	updater.OnChanged(func() { show(updater.Status()) })
func (u *Updater) OnChanged(listener func()) { u.onChanged = listener }

// Build returns the Pegasus that runs.
//
//	shown := updater.Build().Version()
func (u *Updater) Build() Build { return u.build }

// Status returns what there is to show now.
//
//	status := updater.Status()
func (u *Updater) Status() Status {
	u.mutex.Lock()
	status := u.status
	u.mutex.Unlock()
	status.NeedsTerminal = status.Available != nil && u.parts.Installer.Ready() != nil
	return status
}

// Start looks for updates shortly after and then once a day, for as long as the
// user lets it. It does nothing in a build that no release can replace.
//
//	updater.Start()
func (u *Updater) Start() {
	if u.build.IsUpdatable() {
		u.launch(u.checkDaily)
	}
}

// Close ends the step in progress and waits for it. An installation that apt
// already began goes on without Pegasus.
//
//	defer updater.Close()
func (u *Updater) Close() {
	u.mutex.Lock()
	u.stop()
	u.mutex.Unlock()
	finished := make(chan struct{})
	go func() {
		u.working.Wait()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(closeGrace):
		slog.Warn("update_left_running")
	}
}

// launch runs work in a goroutine that Close waits for, unless Close came first.
func (u *Updater) launch(work func()) {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if u.running.Err() == nil {
		u.working.Go(work)
	}
}

// change lets edit alter the status and tells the listener. An edit that returns
// false altered nothing. It runs with the mutex held.
func (u *Updater) change(edit func(status *Status) bool) bool {
	u.announcing.Lock()
	defer u.announcing.Unlock()
	u.mutex.Lock()
	hasChanged := edit(&u.status)
	u.mutex.Unlock()
	if hasChanged {
		u.onChanged()
	}
	return hasChanged
}
