package session

import (
	"fmt"
	"slices"
	"testing"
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

func TestTheEndWaitsForAListenerOnlySoLong(t *testing.T) {
	reached, release := make(chan struct{}), make(chan struct{})
	lane := &newsLane[ID]{sessionOf: func(id ID) ID { return id }, tell: func(ID) { reached <- struct{}{}; <-release }}
	lane.post("a")
	lane.post("b")
	<-reached
	closed, limit := make(chan struct{}), make(chan time.Time)
	go func() { defer close(closed); lane.close(limit) }()
	select {
	case <-closed:
		t.Error("close() did not wait for the listener")
	case <-time.After(20 * time.Millisecond):
	}
	close(limit)
	<-closed
	close(release)
	lane.close(nil) // returns once the goroutine ended, which told nothing more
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
