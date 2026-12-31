package app

import (
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

func sleepPast(limit time.Duration) {
	time.Sleep(limit + time.Millisecond)
	synctest.Wait()
}

func TestOnlyASignatureThatTakesLongIsAnnounced(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var news []bool
		notice := newSigningNotice(func(waiting bool) { news = append(news, waiting) })
		notice.SigningStarted(func() {})()
		sleepPast(signingPatience)
		if len(news) != 0 {
			t.Errorf("announced %v for a quick signature", news)
		}
		first, second := notice.SigningStarted(func() {}), notice.SigningStarted(func() {})
		sleepPast(signingPatience)
		first()
		second()
		if !slices.Equal(news, []bool{true, false}) {
			t.Errorf("announced %v, want one wait and its end", news)
		}
	})
}

func TestCancelGivesUpOnEverySignature(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		notice, cancelled := newSigningNotice(func(bool) {}), 0
		for range 2 {
			var settle func()
			settle = notice.SigningStarted(func() {
				cancelled++
				settle()
			})
		}
		sleepPast(signingPatience)
		NewUserAgentService(FakeHeldKeys{}, notice).CancelSigning()
		if cancelled != 2 || len(notice.waiting) != 0 {
			t.Errorf("cancelled %d with %d left, want 2 and none", cancelled, len(notice.waiting))
		}
	})
}
