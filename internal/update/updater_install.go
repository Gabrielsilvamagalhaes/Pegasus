package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
)

// Install downloads the version that Status has as available, checks it and
// installs it. It returns at once: Status tells how it goes.
//
//	err := updater.Install()
func (u *Updater) Install() error {
	if err := u.parts.Installer.Ready(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(u.running)
	release, hasBegun := u.beginInstall(cancel)
	if !hasBegun {
		cancel()
		return ErrNothingToInstall
	}
	u.launch(func() {
		defer cancel()
		u.settleInstall(release, u.bring(ctx, release))
	})
	return nil
}

func (u *Updater) beginInstall(cancel context.CancelFunc) (release Release, hasBegun bool) {
	hasBegun = u.change(func(status *Status) bool {
		if status.Phase != PhaseIdle || status.Available == nil {
			return false
		}
		release, u.cancelDownload = *status.Available, cancel
		status.Phase, status.Received, status.Failure = PhaseDownloading, 0, nil
		return true
	})
	return release, hasBegun
}

// CancelDownload stops the download. Later than that it does nothing: the user
// closes the password question instead.
//
//	updater.CancelDownload()
func (u *Updater) CancelDownload() {
	u.mutex.Lock()
	defer u.mutex.Unlock()
	if u.status.Phase == PhaseDownloading {
		u.cancelDownload()
	}
}

// bring takes release to the system. A package that is still there from an earlier
// attempt, such as one whose password question was closed, is not downloaded again.
func (u *Updater) bring(ctx context.Context, release Release) error {
	if _, err := u.parts.Packages.Verify(release); err != nil {
		if err := u.download(ctx, release); err != nil {
			return fmt.Errorf("%w: %w", ErrDownload, err)
		}
	}
	isInstalling := u.change(func(status *Status) bool {
		if ctx.Err() != nil {
			return false
		}
		status.Phase = PhaseInstalling
		return true
	})
	if !isInstalling {
		return ctx.Err()
	}
	// From the disk once more, right before apt gets it.
	path, err := u.parts.Packages.Verify(release)
	if err != nil {
		return err
	}
	return u.parts.Installer.Install(ctx, path)
}

func (u *Updater) download(ctx context.Context, release Release) error {
	ctx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()
	u.prune(func(version Version) bool { return version == release.Version })
	body, err := u.parts.Releases.Open(ctx, release)
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	return u.parts.Packages.Save(release, body, u.progressOf(release))
}

// progressOf tells of a download once for each percent.
func (u *Updater) progressOf(release Release) func(received int64) {
	told := int64(0)
	return func(received int64) {
		percent := received * 100 / release.Size
		if percent == told {
			return
		}
		told = percent
		u.change(func(status *Status) bool {
			status.Received = min(received, release.Size)
			return true
		})
	}
}

func (u *Updater) settleInstall(release Release, err error) {
	isCanceled := errors.Is(err, context.Canceled)
	if err == nil {
		slog.Info("update_installed", "version", release.Version.String())
	} else if !isCanceled {
		slog.Warn("update_not_installed", "version", release.Version.String(), "error", err.Error())
	}
	u.change(func(status *Status) bool {
		status.Phase = PhaseIdle
		if err == nil {
			status.Phase = PhaseInstalled
		} else if !isCanceled {
			status.Failure = err
		}
		return true
	})
}

// prune frees the disk. A package that stays is no reason to stop.
func (u *Updater) prune(isKept func(Version) bool) {
	if err := u.parts.Packages.Prune(isKept); err != nil {
		slog.Warn("update_packages_not_pruned", "error", err.Error())
	}
}
