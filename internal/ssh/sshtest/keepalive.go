package sshtest

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

// Probe answers at once, as a healthy server does.
//
//	err := connection.Probe()
func (f *FakeConnection) Probe() error { return nil }

// FakeClock beats only when the test says so.
//
//	clock := sshtest.NewFakeClock()
//	keepalive := ssh.Keepalive{Clock: clock}
//	clock.Advance()
type FakeClock struct {
	ticks chan time.Time

	mutex     sync.Mutex
	intervals []time.Duration
	stopped   int
}

// NewFakeClock returns a clock that has not beaten yet.
//
//	clock := sshtest.NewFakeClock()
func NewFakeClock() *FakeClock { return &FakeClock{ticks: make(chan time.Time)} }

// Every records the interval and returns the beats of Advance.
//
//	ticks, stop := clock.Every(time.Second)
func (f *FakeClock) Every(interval time.Duration) (<-chan time.Time, func()) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.intervals = append(f.intervals, interval)
	return f.ticks, func() {
		f.mutex.Lock()
		defer f.mutex.Unlock()
		f.stopped++
	}
}

// Advance delivers one beat and returns once it was received.
//
//	clock.Advance()
func (f *FakeClock) Advance() { f.ticks <- time.Time{} }

// Intervals returns what was asked of Every, in order.
//
//	if clock.Intervals()[0] != ssh.KeepaliveInterval { t.Error("wrong interval") }
func (f *FakeClock) Intervals() []time.Duration {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]time.Duration(nil), f.intervals...)
}

// Stopped counts the beats that were stopped.
//
//	if clock.Stopped() != 1 { t.Error("ticker leaked") }
func (f *FakeClock) Stopped() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.stopped
}

// ProbedConnection is a FakeConnection whose probes wait for the test. Without
// an answer it is a server that went silent.
//
//	connection := sshtest.NewProbedConnection(sshtest.NewFakeShell())
//	connection.Answers <- nil // the server replies to the pending probe
type ProbedConnection struct {
	*FakeConnection
	// Answers settles one pending probe with what is sent.
	Answers chan error

	hungUp chan struct{}
	hangUp sync.Once
	mutex  sync.Mutex
	probes int

	received atomic.Uint64
}

// NewProbedConnection returns a silent connection that hands out shell.
//
//	connection := sshtest.NewProbedConnection(sshtest.NewFakeShell())
func NewProbedConnection(shell *FakeShell) *ProbedConnection {
	return &ProbedConnection{
		FakeConnection: &FakeConnection{Shell: shell},
		Answers:        make(chan error),
		hungUp:         make(chan struct{}),
	}
}

// Probe waits for an answer or for Close.
//
//	err := connection.Probe()
func (p *ProbedConnection) Probe() error {
	p.mutex.Lock()
	p.probes++
	p.mutex.Unlock()
	select {
	case err := <-p.Answers:
		return err
	case <-p.hungUp:
		return errors.New("fake connection closed")
	}
}

// Probes counts the probes sent.
//
//	if connection.Probes() != 1 { t.Error("no keepalive sent") }
func (p *ProbedConnection) Probes() int {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.probes
}

// HungUp says whether Close was called.
//
//	if !connection.HungUp() { t.Error("dead connection left open") }
func (p *ProbedConnection) HungUp() bool {
	select {
	case <-p.hungUp:
		return true
	default:
		return false
	}
}

// Close releases the pending probes and drops the shell.
//
//	err := connection.Close()
func (p *ProbedConnection) Close() error {
	p.hangUp.Do(func() { close(p.hungUp) })
	return p.FakeConnection.Close()
}

// BytesReceived is always zero: a FakeConnection hears nothing.
//
//	silent := connection.BytesReceived() == 0
func (f *FakeConnection) BytesReceived() uint64 { return 0 }

// Receive plays data arriving from the server.
//
//	connection.Receive(32 * 1024)
func (p *ProbedConnection) Receive(bytes uint64) { p.received.Add(bytes) }

// BytesReceived is what Receive added up.
//
//	heard := connection.BytesReceived()
func (p *ProbedConnection) BytesReceived() uint64 { return p.received.Load() }
