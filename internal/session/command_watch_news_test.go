package session

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"testing/synctest"
	"time"
)

// A listener that is slow for long still ends up with how each session is.
func TestAFullQueueKeepsTheLastNewsOfEachSession(t *testing.T) {
	reached, release, told := make(chan struct{}), make(chan struct{}), []string{}
	done := make(chan struct{})
	lane := &newsLane[string]{
		sessionOf: func(news string) ID { return ID(news[:1]) },
		tell: func(news string) {
			if len(told) == 0 {
				close(reached)
				<-release
			}
			if told = append(told, news); news == "z" {
				close(done)
			}
		},
	}
	lane.post("a first")
	<-reached
	lane.post("b only")
	for round := range 3 * maxQueuedNews {
		lane.post(fmt.Sprintf("c %d", round))
	}
	lane.post("z")
	if len(lane.queued) != maxQueuedNews {
		t.Errorf("%d news wait, want %d", len(lane.queued), maxQueuedNews)
	}
	close(release)
	<-done
	last := fmt.Sprintf("c %d", 3*maxQueuedNews-1)
	if !slices.Equal(told[:2], []string{"a first", "b only"}) || told[len(told)-2] != last {
		t.Errorf("told %q, want the first two, and %q before the end", told, last)
	}
	lane.close(nil)
	lane.post("late")
	if lane.telling != nil || len(lane.queued) != 0 {
		t.Error("news were taken after the end")
	}
}

// How each session is may not get lost, however many there are.
func TestAFullQueueKeepsTheOnlyNewsOfASession(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release, last := make(chan struct{}), map[ID]int{}
		lane := &newsLane[sessionNews]{
			sessionOf: func(news sessionNews) ID { return news.session },
			tell:      func(news sessionNews) { <-release; last[news.session] = news.round },
		}
		const sessions = 2 * maxQueuedNews
		for round := 1; round <= 3; round++ {
			for index := range sessions {
				lane.post(sessionNews{ID(fmt.Sprint(index)), round})
			}
		}
		close(release)
		synctest.Wait()
		maps.DeleteFunc(last, func(_ ID, round int) bool { return round != 3 })
		if len(last) != sessions {
			t.Errorf("%d sessions were told how they are, want %d", len(last), sessions)
		}
	})
}

type sessionNews struct {
	session ID
	round   int
}

func TestTheEndWaitsForAListenerOnlySoLong(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		reached, release := make(chan struct{}), make(chan struct{})
		lane := &newsLane[ID]{sessionOf: func(id ID) ID { return id }, tell: func(ID) { reached <- struct{}{}; <-release }}
		lane.post("a")
		lane.post("b")
		<-reached
		closed, limit := make(chan struct{}), make(chan time.Time)
		go func() { defer close(closed); lane.close(limit) }()
		synctest.Wait()
		if isClosed(closed) {
			t.Error("close() did not wait for the listener")
		}
		close(limit)
		<-closed
		close(release)
		lane.close(nil) // returns once the goroutine ended, which told nothing more
	})
}

func TestTheEndOfTheApplicationEndsTheNews(t *testing.T) {
	sessions := NewService(nil, nil)
	lane := &newsLane[ID]{sessionOf: func(id ID) ID { return id }, tell: func(ID) { t.Error("told after the end") }}
	sessions.addLane(lane)
	sessions.CloseAll()
	lane.post("a")
	if lane.telling != nil {
		t.Error("a goroutine was started after the end")
	}
}

// The bubble fails the test when a goroutine outlives it.
func TestTheEndOfTheApplicationEndsEveryListener(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sessions, release, told := NewService(nil, nil), make(chan struct{}), make(chan ID, 9)
		hung := &newsLane[ID]{sessionOf: func(id ID) ID { return id }, tell: func(id ID) { <-release; told <- id }}
		other := &newsLane[ID]{sessionOf: func(id ID) ID { return id }, tell: func(id ID) { told <- id }}
		for _, lane := range []*newsLane[ID]{hung, other} {
			sessions.addLane(lane)
			lane.post("a")
			lane.post("b")
		}
		synctest.Wait()
		if len(told) != 2 {
			t.Errorf("%d news told, want the 2 of the listener that does not hang", len(told))
		}
		started := time.Now()
		sessions.CloseAll()
		if took := time.Since(started); took != newsPatience {
			t.Errorf("CloseAll() took %s, want %s", took, newsPatience)
		}
		close(release)
		synctest.Wait()
		if hung.telling != nil || other.telling != nil || len(told) != 3 {
			t.Errorf("%d news told, want 3 and no goroutine left", len(told))
		}
	})
}
