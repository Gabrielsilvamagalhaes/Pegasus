package update

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// FakeReleases publishes Release with Content as its package. Err fails both
// calls, and Hold makes the body wait for the end of the download.
type FakeReleases struct {
	Release Release
	Content string
	Err     error
	Hold    bool
	Asked   atomic.Int32
	// Published is the answer of News, unless NewsErr is set.
	Published []VersionNews
	NewsErr   error
}

func (f *FakeReleases) News(context.Context) ([]VersionNews, error) {
	return slices.Clone(f.Published), f.NewsErr
}

func (f *FakeReleases) Latest(context.Context) (Release, error) {
	f.Asked.Add(1)
	return f.Release, f.Err
}

func (f *FakeReleases) Open(ctx context.Context, _ Release) (io.ReadCloser, error) {
	if f.Hold {
		return io.NopCloser(&heldBody{ctx: ctx}), nil
	}
	return io.NopCloser(strings.NewReader(f.Content)), f.Err
}

type heldBody struct{ ctx context.Context }

func (h *heldBody) Read([]byte) (int, error) {
	<-h.ctx.Done()
	return 0, h.ctx.Err()
}

// FakePackages keeps packages in memory, by version.
type FakePackages struct {
	Saved  map[Version]string
	Spoilt bool
}

func (f *FakePackages) Save(release Release, body io.Reader, onReceived func(int64)) error {
	content, err := io.ReadAll(io.TeeReader(body, &receivedCounter{onReceived: onReceived}))
	if err != nil {
		return err
	}
	f.Saved[release.Version] = string(content)
	return nil
}

func (f *FakePackages) Verify(release Release) (string, error) {
	if _, isSaved := f.Saved[release.Version]; !isSaved {
		return "", fs.ErrNotExist
	}
	if f.Spoilt {
		return "", ErrPackageMismatch
	}
	return "/cache/" + release.FileName(), nil
}

func (f *FakePackages) Prune(isKept func(Version) bool) error {
	for version := range f.Saved {
		if !isKept(version) {
			delete(f.Saved, version)
		}
	}
	return nil
}

// FakeInstaller records the packages and answers Err. Stubborn makes it go on
// for a minute, whatever its context says, as apt does.
type FakeInstaller struct {
	NotReady  error
	Err       error
	Stubborn  bool
	Installed []string
}

func (f *FakeInstaller) Ready() error { return f.NotReady }

func (f *FakeInstaller) Install(_ context.Context, path string) error {
	if f.Stubborn {
		time.Sleep(time.Minute)
	}
	f.Installed = append(f.Installed, path)
	return f.Err
}

// FakeCheckSwitch is on or off.
type FakeCheckSwitch struct{ On atomic.Bool }

func (f *FakeCheckSwitch) Enabled() bool { return f.On.Load() }

// StatusLog records every status the updater told of.
type StatusLog struct {
	mutex sync.Mutex
	Told  []Status
}

func (l *StatusLog) phases() []Phase {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	phases := []Phase{}
	for _, status := range l.Told {
		phases = append(phases, status.Phase)
	}
	return slices.Compact(phases)
}

type bench struct {
	*Updater
	releases  *FakeReleases
	packages  *FakePackages
	installer *FakeInstaller
	automatic *FakeCheckSwitch
	log       *StatusLog
}

// newBench runs 0.1.0 while 0.2.0 is published. Its clock is the one of synctest.
func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{
		releases:  &FakeReleases{Release: releaseWith(t, "0.2.0", "package"), Content: "package"},
		packages:  &FakePackages{Saved: map[Version]string{}},
		installer: &FakeInstaller{}, automatic: &FakeCheckSwitch{}, log: &StatusLog{},
	}
	b.automatic.On.Store(true)
	b.Updater = NewUpdater(NewBuild("0.1.0", InstalledPath), Parts{
		Releases: b.releases, Packages: b.packages, Installer: b.installer, Automatic: b.automatic, Clock: SystemClock{},
	})
	b.OnChanged(func() {
		status := b.Status()
		b.log.mutex.Lock()
		defer b.log.mutex.Unlock()
		b.log.Told = append(b.log.Told, status)
	})
	t.Cleanup(b.Close)
	return b
}

// find has the updater know of 0.2.0.
func (b *bench) find(t *testing.T) {
	t.Helper()
	if err := b.CheckNow(); err != nil {
		t.Fatalf("CheckNow() error = %v", err)
	}
	synctest.Wait()
	if b.Status().Available == nil {
		t.Fatal("the new version was not found")
	}
}

func TestAnUpdateGoesFromTheCheckToTheInstallation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.packages.Saved[releaseWith(t, "0.1.5", "").Version] = "old"
		b.find(t)
		if err := b.Install(); err != nil {
			t.Fatalf("Install() error = %v", err)
		}
		synctest.Wait()
		want := []Phase{PhaseChecking, PhaseIdle, PhaseDownloading, PhaseInstalling, PhaseInstalled}
		if got := b.log.phases(); !slices.Equal(got, want) {
			t.Errorf("phases = %v, want %v", got, want)
		}
		if got := b.Status(); got.Received != 7 || got.Failure != nil || !got.HasChecked {
			t.Errorf("Status() = %+v", got)
		}
		if !slices.Equal(b.installer.Installed, []string{"/cache/pegasus_0.2.0_amd64.deb"}) || len(b.packages.Saved) != 1 {
			t.Errorf("installed %v and kept %v", b.installer.Installed, b.packages.Saved)
		}
		if b.CheckNow() != nil || !errors.Is(b.Install(), ErrNothingToInstall) || b.Status().Phase != PhaseInstalled {
			t.Error("something started between the installation and the restart")
		}
	})
}

func TestOnlyANewerVersionIsOffered(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for version, isOffered := range map[string]bool{"0.0.9": false, "0.1.0": false, "0.1.1": true} {
			b := newBench(t)
			b.releases.Release = releaseWith(t, version, "package")
			_ = b.CheckNow()
			synctest.Wait()
			if got := b.Status(); (got.Available != nil) != isOffered || !got.HasChecked {
				t.Errorf("Status() with %s published = %+v, want offered = %t", version, got, isOffered)
			}
		}
	})
}

func TestNoReleaseYetIsNoFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.releases.Err = ErrNoRelease
		_ = b.CheckNow()
		synctest.Wait()
		if got := b.Status(); got.Failure != nil || !got.HasChecked || got.Available != nil {
			t.Errorf("Status() = %+v, want nothing new", got)
		}
	})
}

func TestTheAutomaticCheckRunsOnceADay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.Start()
		for _, step := range []struct {
			wait  time.Duration
			on    bool
			asked int
		}{
			{firstCheckDelay - time.Second, true, 0}, {2 * time.Second, true, 1}, {23 * time.Hour, true, 1},
			{2 * time.Hour, true, 2}, {72 * time.Hour, false, 2}, {time.Hour, true, 3},
		} {
			b.automatic.On.Store(step.on)
			time.Sleep(step.wait)
			synctest.Wait()
			if int(b.releases.Asked.Load()) != step.asked {
				t.Fatalf("asked %d times after %v more, want %d", b.releases.Asked.Load(), step.wait, step.asked)
			}
		}
	})
}

func TestAnAutomaticCheckThatFailsIsQuietAndRepeated(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.releases.Err = errors.New("offline")
		b.Start()
		time.Sleep(firstCheckDelay + lookInterval + time.Minute)
		synctest.Wait()
		if got := b.Status(); b.releases.Asked.Load() != 2 || got.Failure != nil || got.HasChecked {
			t.Errorf("asked %d times, Status() = %+v, want two quiet attempts", b.releases.Asked.Load(), got)
		}
		_ = b.CheckNow()
		synctest.Wait()
		if !errors.Is(b.Status().Failure, ErrCheck) {
			t.Error("the check that the user asked for failed without a word")
		}
	})
}

func TestAUserWhoAsksDuringAnAutomaticCheckHearsItsFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.releases.Err = errors.New("offline")
		if !b.beginCheck(false) || b.CheckNow() != nil || b.releases.Asked.Load() != 0 {
			t.Fatal("the user started a second check")
		}
		_ = b.check()
		if b.Status().Failure == nil {
			t.Error("the failure was not shown")
		}
	})
}

func TestABuildThatNoReleaseReplacesAsksNothing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.build = NewBuild("", InstalledPath)
		b.Start()
		time.Sleep(48 * time.Hour)
		if err := b.CheckNow(); !errors.Is(err, ErrNotUpdatable) || b.releases.Asked.Load() != 0 {
			t.Errorf("CheckNow() = %v after %d questions", err, b.releases.Asked.Load())
		}
	})
}

func TestACancelledDownloadIsNoFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.find(t)
		b.CancelDownload()
		b.releases.Hold = true
		_ = b.Install()
		synctest.Wait()
		if b.Status().Phase != PhaseDownloading {
			t.Fatalf("Status() = %+v, want a download", b.Status())
		}
		b.CancelDownload()
		synctest.Wait()
		if got := b.Status(); got.Phase != PhaseIdle || got.Failure != nil || got.Available == nil || len(b.installer.Installed) != 0 {
			t.Errorf("Status() = %+v, want the version still offered", got)
		}
	})
}

func TestAFailedStepIsShownAndCanBeRepeated(t *testing.T) {
	offline := errors.New("offline")
	for name, test := range map[string]struct {
		spoil func(b *bench)
		want  error
	}{
		"download":  {func(b *bench) { b.releases.Err = offline }, ErrDownload},
		"changed":   {func(b *bench) { b.packages.Spoilt = true }, ErrPackageMismatch},
		"dismissed": {func(b *bench) { b.installer.Err = ErrPasswordDismissed }, ErrPasswordDismissed},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				b := newBench(t)
				b.find(t)
				test.spoil(b)
				_ = b.Install()
				synctest.Wait()
				if got := b.Status(); got.Phase != PhaseIdle || !errors.Is(got.Failure, test.want) {
					t.Fatalf("Status() = %+v, want %v", got, test.want)
				}
				b.releases.Err, b.packages.Spoilt, b.installer.Err = nil, false, nil
				_ = b.Install()
				synctest.Wait()
				if got := b.Status(); got.Phase != PhaseInstalled || got.Failure != nil {
					t.Errorf("Status() after another attempt = %+v", got)
				}
			})
		})
	}
}

func TestAPackageIsNotDownloadedTwice(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.find(t)
		b.packages.Saved[b.releases.Release.Version] = "package"
		b.releases.Err = errors.New("offline")
		_ = b.Install()
		synctest.Wait()
		if b.Status().Phase != PhaseInstalled {
			t.Errorf("Status() = %+v, want it installed from the disk", b.Status())
		}
	})
}

func TestWithoutPkexecTheUserInstallsByHand(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.installer.NotReady = ErrNoPkexec
		if b.Status().NeedsTerminal {
			t.Error("a command is offered without a new version")
		}
		b.find(t)
		if err := b.Install(); !errors.Is(err, ErrNoPkexec) || !b.Status().NeedsTerminal || b.Status().Phase != PhaseIdle {
			t.Errorf("Install() = %v, Status() = %+v", err, b.Status())
		}
	})
}

func TestProgressIsToldOncePerPercent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.releases.Release = releaseWith(t, "0.2.0", strings.Repeat("x", 5000))
		onReceived := b.progressOf(b.releases.Release)
		for received := int64(1); received <= 5001; received++ {
			onReceived(received)
		}
		if told := len(b.log.Told); told != 100 || b.Status().Received != 5000 {
			t.Errorf("told %d times, last %d", told, b.Status().Received)
		}
	})
}

func TestCloseEndsADownloadAndLeavesAptAlone(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.find(t)
		b.releases.Hold = true
		_ = b.Install()
		synctest.Wait()
		begun := time.Now()
		b.Close()
		if waited := time.Since(begun); waited != 0 || b.Status().Phase != PhaseIdle {
			t.Errorf("Close() took %v and left %+v", waited, b.Status())
		}
		_ = b.CheckNow()
		synctest.Wait()
		if b.releases.Asked.Load() != 1 {
			t.Error("a check started after Close()")
		}
	})
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.find(t)
		b.installer.Stubborn = true
		_ = b.Install()
		synctest.Wait()
		begun := time.Now()
		b.Close()
		if waited := time.Since(begun); waited != closeGrace {
			t.Errorf("Close() waited %v for apt, want %v", waited, closeGrace)
		}
		time.Sleep(time.Minute)
	})
}
