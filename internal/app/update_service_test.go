package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

// FakeUpdater answers Current and records the calls. Err fails the ones that can.
type FakeUpdater struct {
	Current update.Status
	Err     error
	Calls   []string
}

func (f *FakeUpdater) record(call string) error {
	f.Calls = append(f.Calls, call)
	return f.Err
}

func (f *FakeUpdater) Build() update.Build   { return update.NewBuild("0.1.0", update.InstalledPath) }
func (f *FakeUpdater) Status() update.Status { return f.Current }
func (f *FakeUpdater) Start()                { _ = f.record("start") }
func (f *FakeUpdater) CheckNow() error       { return f.record("check") }
func (f *FakeUpdater) Install() error        { return f.record("install") }
func (f *FakeUpdater) CancelDownload()       { _ = f.record("cancel") }
func (f *FakeUpdater) Close()                { _ = f.record("close") }

// FakeCheckSetting keeps the choice in memory, unless Err is set.
type FakeCheckSetting struct {
	On  bool
	Err error
}

func (f *FakeCheckSetting) Enabled() bool { return f.On }

func (f *FakeCheckSetting) SetEnabled(_ context.Context, isEnabled bool) error {
	if f.Err == nil {
		f.On = isEnabled
	}
	return f.Err
}

func updateServiceOver(updater *FakeUpdater, sessions int) (*UpdateService, *FakeClosingWindow) {
	guard, window, _ := guardedWindow(make([]session.Entry, sessions)...)
	return NewUpdateService(updater, &FakeCheckSetting{On: true}, guard.sessions, guard, runningNews{}), window
}

func newerRelease(t *testing.T) *update.Release {
	t.Helper()
	version, err := update.ParseVersion("0.2.0")
	if err != nil {
		t.Fatal(err)
	}
	return &update.Release{Version: version, Size: 10}
}

func TestUpdateStateHasAllThatIsShown(t *testing.T) {
	updater := &FakeUpdater{Current: update.Status{Phase: update.PhaseDownloading, Available: newerRelease(t), Received: 4, HasChecked: true}}
	service, _ := updateServiceOver(updater, 2)
	want := UpdateState{
		Current: "0.1.0", Updatable: true, Phase: update.PhaseDownloading, Available: "0.2.0",
		SizeBytes: 10, ReceivedBytes: 4, Checked: true, Automatic: true, ActiveSessions: 2, News: []VersionNews{},
	}
	if got := service.UpdateState(); !reflect.DeepEqual(got, want) {
		t.Errorf("UpdateState() = %+v, want %+v", got, want)
	}
	updater.Current.NeedsTerminal = true
	if got := service.UpdateState().ManualCommand; got != newerRelease(t).ManualCommand() {
		t.Errorf("ManualCommand = %q", got)
	}
}

func TestEveryUpdateFailureHasACode(t *testing.T) {
	broken := errors.New("broken")
	for _, test := range []struct {
		failure error
		want    ErrorCode
	}{
		{fmt.Errorf("%w: %w", update.ErrCheck, broken), "update.check"},
		{fmt.Errorf("%w: %w", update.ErrCheck, update.ErrInvalidRelease), "update.invalid_release"},
		{fmt.Errorf("%w: %w", update.ErrDownload, broken), "update.download"},
		{fmt.Errorf("%w: %w", update.ErrDownload, update.ErrPackageMismatch), "update.package_mismatch"},
		{update.ErrPasswordDismissed, "update.password_dismissed"},
		{update.ErrNotAuthorized, "update.not_authorized"},
		{update.ErrNoPkexec, "update.no_pkexec"},
		{&update.AptError{ExitCode: 100, Output: "E: held"}, "update.apt_failed"},
		{broken, "update.unknown"},
	} {
		service, _ := updateServiceOver(&FakeUpdater{Current: update.Status{Failure: test.failure}}, 0)
		if got := service.UpdateState().Failure; got == nil || got.Code != test.want {
			t.Errorf("failure of %v = %v, want %s", test.failure, got, test.want)
		}
	}
}

func TestTheUpdaterIsDrivenByTheService(t *testing.T) {
	updater := &FakeUpdater{}
	service, _ := updateServiceOver(updater, 0)
	if err := errors.Join(
		service.ServiceStartup(t.Context(), application.ServiceOptions{}), service.CheckForUpdate(), service.InstallUpdate(),
	); err != nil {
		t.Fatalf("error = %v", err)
	}
	service.CancelUpdateDownload()
	_ = service.ServiceShutdown()
	if want := []string{"start", "check", "install", "cancel", "close"}; !slices.Equal(updater.Calls, want) {
		t.Errorf("calls = %v, want %v", updater.Calls, want)
	}
	updater.Err = update.ErrNothingToInstall
	if coded, isCoded := errors.AsType[*CodedError](service.InstallUpdate()); !isCoded || coded.Code != codeUpdateNothingToInstall {
		t.Errorf("InstallUpdate() error = %v", coded)
	}
}

func TestTheAutomaticSwitchTellsWhenItIsNotSaved(t *testing.T) {
	setting := &FakeCheckSetting{On: true}
	service := NewUpdateService(&FakeUpdater{}, setting, &FakeSessionLister{}, nil, runningNews{})
	if err := service.SetAutomaticUpdateChecks(t.Context(), false); err != nil || service.UpdateState().Automatic {
		t.Errorf("SetAutomaticUpdateChecks() = %v, state %+v", err, service.UpdateState())
	}
	setting.Err = errors.New("disk full")
	err := service.SetAutomaticUpdateChecks(t.Context(), true)
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeUpdateSettingNotSaved {
		t.Errorf("SetAutomaticUpdateChecks() error = %v", err)
	}
}

func TestARestartEndsOnlyTheSessionsTheUserAgreedTo(t *testing.T) {
	service, window := updateServiceOver(&FakeUpdater{Current: update.Status{Phase: update.PhaseInstalled}}, 2)
	coded, isCoded := errors.AsType[*CodedError](service.RestartPegasus(1))
	if !isCoded || coded.Code != codeUpdateMoreSessions || coded.Params["count"] != "2" {
		t.Errorf("RestartPegasus(1) with 2 sessions: error = %v", coded)
	}
	if window.Closed || service.wantsRestart() {
		t.Fatal("a refused restart closed the window or is still pending")
	}
	if err := service.RestartPegasus(2); err != nil || !window.Closed || !service.wantsRestart() {
		t.Errorf("RestartPegasus(2) = %v, closed = %t, restart = %t", err, window.Closed, service.wantsRestart())
	}
}

func TestARestartWaitsForTextThatIsNotSaved(t *testing.T) {
	guard, window, _ := guardedWindow()
	guard.NoteUnsavedFiles(3)
	updater := &FakeUpdater{Current: update.Status{Phase: update.PhaseInstalled}}
	service := NewUpdateService(updater, &FakeCheckSetting{}, &FakeSessionLister{}, guard, runningNews{})
	coded, isCoded := errors.AsType[*CodedError](service.RestartPegasus(0))
	if !isCoded || coded.Code != codeUpdateUnsavedFiles || coded.Params["count"] != "3" || window.Closed {
		t.Errorf("RestartPegasus() error = %v, closed = %t; want it refused", coded, window.Closed)
	}
}

func TestARestartWaitsForChangesOfADatabase(t *testing.T) {
	guard, window, _ := guardedWindow()
	guard.NoteUnappliedChanges(2)
	updater := &FakeUpdater{Current: update.Status{Phase: update.PhaseInstalled}}
	service := NewUpdateService(updater, &FakeCheckSetting{}, &FakeSessionLister{}, guard, runningNews{})
	coded, isCoded := errors.AsType[*CodedError](service.RestartPegasus(0))
	if !isCoded || coded.Code != codeUpdateUnappliedChanges || coded.Params["count"] != "2" || window.Closed {
		t.Errorf("RestartPegasus() error = %v, closed = %t; want it refused", coded, window.Closed)
	}
}

func TestThereIsNoRestartWithoutAnInstalledUpdate(t *testing.T) {
	service, window := updateServiceOver(&FakeUpdater{Current: update.Status{Phase: update.PhaseInstalling}}, 0)
	if err := service.RestartPegasus(0); err == nil || window.Closed || service.wantsRestart() {
		t.Errorf("RestartPegasus() = %v, closed = %t", err, window.Closed)
	}
}

func TestTheInstalledPegasusReplacesTheProcess(t *testing.T) {
	missing := errors.New("no such file")
	var started []string
	err := replaceProcess(func(path string, args, env []string) error {
		started = append(append(started, path), args...)
		if len(env) == 0 {
			t.Error("the new process gets no environment, so it has no display")
		}
		return missing
	})
	if want := []string{update.InstalledPath, update.InstalledPath}; !slices.Equal(started, want) || !errors.Is(err, missing) {
		t.Errorf("started %v, error = %v", started, err)
	}
}

// A development build must not go online, nor must the tests.
func TestComposedUpdatesOfADevelopmentBuildAskNothing(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), update.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	registry := session.NewRegistry(&sessiontest.FakeIntegratedServer{}, sessiontest.NewFakeObserver())
	service := composeUpdates(dependencies{registry: registry}, database, installedBuild("0.1.0"), (&FakeEmitter{}).emit)
	_ = service.ServiceStartup(t.Context(), application.ServiceOptions{})
	defer func() { _ = service.ServiceShutdown() }()
	state := service.UpdateState()
	if state.Current != "0.1.0" || state.Updatable || !state.Automatic || state.Phase != update.PhaseIdle || state.Updated {
		t.Errorf("UpdateState() = %+v, want a development build", state)
	}
	if coded, isCoded := errors.AsType[*CodedError](service.CheckForUpdate()); !isCoded || coded.Code != codeUpdateNotUpdatable {
		t.Errorf("CheckForUpdate() error = %v", coded)
	}
}
