package sessiontest

import (
	"sync"
	"time"
)

// FakeCommandClock is a session.CommandClock that stands still until Advance. It
// is safe for concurrent use, and the zero value is ready.
//
//	clock := &sessiontest.FakeCommandClock{}
//	sessions := session.NewService(dialer, observer).WithCommandClock(clock)
type FakeCommandClock struct {
	mutex  sync.Mutex
	passed time.Duration
	alarms []fakeAlarm
}

type fakeAlarm struct {
	at     time.Duration
	signal chan time.Time
}

// Now implements session.CommandClock.
//
//	started := clock.Now()
func (f *FakeCommandClock) Now() time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.now()
}

func (f *FakeCommandClock) now() time.Time {
	return time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC).Add(f.passed)
}

// After implements session.CommandClock.
//
//	<-clock.After(time.Second)
func (f *FakeCommandClock) After(wait time.Duration) <-chan time.Time {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	alarm := fakeAlarm{at: f.passed + wait, signal: make(chan time.Time, 1)}
	f.alarms = append(f.alarms, alarm)
	f.ring()
	return alarm.signal
}

// Advance lets time pass, and ends the waits that are over by then.
//
//	clock.Advance(15 * time.Second)
func (f *FakeCommandClock) Advance(passed time.Duration) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.passed += passed
	f.ring()
}

func (f *FakeCommandClock) ring() {
	waiting := []fakeAlarm{}
	for _, alarm := range f.alarms {
		if alarm.at > f.passed {
			waiting = append(waiting, alarm)
			continue
		}
		alarm.signal <- f.now()
	}
	f.alarms = waiting
}
