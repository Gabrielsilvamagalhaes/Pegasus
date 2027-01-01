package update

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

const (
	// firstCheckDelay leaves the start of the application alone.
	firstCheckDelay = 10 * time.Second
	checkInterval   = 24 * time.Hour
	// lookInterval is how often the time of day is compared. A timer of a whole day
	// would stand still while the computer sleeps. It is also when a check that
	// failed is repeated.
	lookInterval = time.Hour
)

// Clock is the time as the updater sees it.
//
//	parts := update.Parts{Clock: update.SystemClock{}}
type Clock interface {
	// Now returns the time of day, which goes on while the computer sleeps.
	Now() time.Time
	// Sleep returns nil after wait, or the error of ctx when that ends first.
	Sleep(ctx context.Context, wait time.Duration) error
}

// SystemClock is the clock of the system.
//
//	parts := update.Parts{Clock: update.SystemClock{}}
type SystemClock struct{}

// Now returns the time without the monotonic part, which would not count the
// time asleep.
//
//	now := update.SystemClock{}.Now()
func (SystemClock) Now() time.Time { return time.Now().Round(0) }

// Sleep implements Clock.
//
//	err := update.SystemClock{}.Sleep(ctx, time.Hour)
func (SystemClock) Sleep(ctx context.Context, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// CheckNow looks for a new version because the user asked, and returns at once.
// The answer, or why there is none, is in Status.
//
//	err := updater.CheckNow()
func (u *Updater) CheckNow() error {
	if !u.build.IsUpdatable() {
		return ErrNotUpdatable
	}
	if u.beginCheck(true) {
		u.launch(func() { _ = u.check() })
	}
	return nil
}

func (u *Updater) checkDaily() {
	u.prune(func(version Version) bool { return version.Compare(u.build.version) > 0 })
	var last time.Time
	wait := firstCheckDelay
	for u.parts.Clock.Sleep(u.running, wait) == nil {
		wait = lookInterval
		isDue := u.parts.Clock.Now().Sub(last) >= checkInterval
		if !isDue || !u.parts.Automatic.Enabled() || !u.beginCheck(false) {
			continue
		}
		if u.check() == nil {
			last = u.parts.Clock.Now()
		}
	}
}

// beginCheck returns whether the caller has to check. A user who asks during an
// automatic check gets the answer of that one.
func (u *Updater) beginCheck(isAsked bool) bool {
	hasBegun := false
	u.change(func(status *Status) bool {
		if status.Phase != PhaseIdle && status.Phase != PhaseChecking {
			return false
		}
		hasBegun = status.Phase == PhaseIdle
		u.isAsked = u.isAsked || isAsked
		if isAsked {
			status.Failure = nil
		}
		status.Phase = PhaseChecking
		return true
	})
	return hasBegun
}

func (u *Updater) check() error {
	ctx, cancel := context.WithTimeout(u.running, checkTimeout)
	defer cancel()
	latest, err := u.parts.Releases.Latest(ctx)
	if errors.Is(err, ErrNoRelease) {
		// The zero version is older than any other.
		latest, err = Release{}, nil
	}
	if err != nil && u.running.Err() == nil {
		slog.Warn("update_check_failed", "error", err.Error())
	}
	news := u.newsUpTo(ctx, latest)
	u.change(func(status *Status) bool {
		u.settleCheck(status, latest, news, err)
		return true
	})
	return err
}

// newsUpTo returns what an update to latest brings. Without it the update is offered all
// the same.
func (u *Updater) newsUpTo(ctx context.Context, latest Release) []VersionNews {
	if latest.Version.Compare(u.build.version) <= 0 {
		return nil
	}
	news, err := u.parts.Releases.News(ctx)
	if err != nil {
		if u.running.Err() == nil {
			slog.Warn("update_news_unread", "error", err.Error())
		}
		return nil
	}
	return newestFirst(news, func(version Version) bool {
		return version.Compare(u.build.version) > 0 && version.Compare(latest.Version) <= 0
	})
}

func (u *Updater) settleCheck(status *Status, latest Release, news []VersionNews, err error) {
	status.Phase = PhaseIdle
	isAsked := u.isAsked
	u.isAsked = false
	if err != nil {
		if isAsked {
			status.Failure = fmt.Errorf("%w: %w", ErrCheck, err)
		}
		return
	}
	status.HasChecked, status.Failure, status.Available, status.News = true, nil, nil, nil
	if latest.Version.Compare(u.build.version) > 0 {
		status.Available, status.News = &latest, news
	}
}
