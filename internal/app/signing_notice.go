package app

import (
	"sync"
	"time"
)

// signingPatience is how long ssh-agent signs before the user is told. An agent that
// asks nobody answers far sooner.
const signingPatience = time.Second

// signingChanged is the event that carries a SigningChanged.
const signingChanged = "useragent:signing"

// SigningChanged tells whether a connection waits for ssh-agent, which may wait for the
// user: to touch a security key, or to accept in the window of a password manager.
//
//	emit(signingChanged, SigningChanged{Waiting: true})
type SigningChanged struct {
	Waiting bool `json:"waiting"`
}

// signingNotice announces signatures that take long. It implements ssh.SigningWatcher.
type signingNotice struct {
	announce func(waiting bool)
	patience time.Duration

	mu   sync.Mutex
	last int
	// waiting has the way to give up on each signature that was announced.
	waiting map[int]func()
}

func newSigningNotice(announce func(waiting bool)) *signingNotice {
	return &signingNotice{announce: announce, patience: signingPatience, waiting: map[int]func(){}}
}

// SigningStarted implements ssh.SigningWatcher.
func (s *signingNotice) SigningStarted(cancel func()) (settled func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last++
	id, isSettled := s.last, false
	timer := time.AfterFunc(s.patience, func() {
		s.change(func() {
			if !isSettled {
				s.waiting[id] = cancel
			}
		})
	})
	return func() {
		timer.Stop()
		s.change(func() {
			isSettled = true
			delete(s.waiting, id)
		})
	}
}

// change announces under the lock, so that the news arrive in order.
func (s *signingNotice) change(apply func()) {
	s.mu.Lock()
	defer s.mu.Unlock()
	was := len(s.waiting) > 0
	apply()
	if is := len(s.waiting) > 0; is != was {
		s.announce(is)
	}
}

// cancelAll gives up on every signature that was announced.
func (s *signingNotice) cancelAll() {
	s.mu.Lock()
	cancels := make([]func(), 0, len(s.waiting))
	for _, cancel := range s.waiting {
		cancels = append(cancels, cancel)
	}
	s.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
}
