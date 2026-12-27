package session

import (
	"log/slog"
	"sync"
	"time"
)

const (
	// maxQueuedNews is how many news wait for a slow listener. Beyond it only the
	// last of each session is kept, so more wait only when more sessions have some.
	maxQueuedNews = 64
	// newsPatience is how long the end of the application waits for a listener.
	newsPatience = time.Second
)

// newsLane brings news to one listener, in order and from a goroutine of its own,
// because no terminal may wait for the interface or the desktop: with a desktop
// that hung, no key of the user reached the shell (issue #20). The goroutine runs
// while there is something to tell, and close ends it.
type newsLane[News any] struct {
	sessionOf func(News) ID
	tell      func(News)

	mutex  sync.Mutex
	queued []News
	// telling is closed when the goroutine ended, and nil while there is none.
	telling  chan struct{}
	isClosed bool
}

// post returns at once.
func (n *newsLane[News]) post(news News) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.isClosed {
		return
	}
	n.queued = append(n.queued, news)
	if len(n.queued) > maxQueuedNews {
		n.dropReplaced()
	}
	if n.telling == nil {
		n.telling = make(chan struct{})
		go n.deliver(n.telling)
	}
}

// dropReplaced drops the oldest news that later ones of the same session replace.
// The last news of a session stay: they are how it is, and nothing tells it again.
func (n *newsLane[News]) dropReplaced() {
	latest := map[ID]int{}
	for index, news := range n.queued {
		latest[n.sessionOf(news)] = index
	}
	for index, news := range n.queued {
		if latest[n.sessionOf(news)] != index {
			n.queued = append(n.queued[:index:index], n.queued[index+1:]...)
			return
		}
	}
}

func (n *newsLane[News]) deliver(done chan struct{}) {
	defer close(done)
	for {
		news, isLeft := n.next()
		if !isLeft {
			return
		}
		n.tell(news)
	}
}

func (n *newsLane[News]) next() (news News, isLeft bool) {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	if n.isClosed || len(n.queued) == 0 {
		n.queued, n.telling = nil, nil
		return news, false
	}
	news, n.queued = n.queued[0], n.queued[1:]
	return news, true
}

// close drops what was not told and waits for the listener until limit. One that
// hangs is left behind: nothing can stop it, and the application must quit.
func (n *newsLane[News]) close(limit <-chan time.Time) {
	n.mutex.Lock()
	n.isClosed = true
	telling := n.telling
	n.mutex.Unlock()
	if telling == nil {
		return
	}
	select {
	case <-telling:
	case <-limit:
		slog.Warn("session_listener_hangs")
	}
}

// closableLane is a newsLane of any news.
type closableLane interface{ close(limit <-chan time.Time) }

// addLane has CloseAll close the lane.
func (s *Service) addLane(lane closableLane) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.lanes = append(s.lanes, lane)
}

// closeLanes gives all of them the same second.
func (s *Service) closeLanes() {
	s.mutex.Lock()
	lanes := s.lanes
	s.mutex.Unlock()
	over := make(chan time.Time)
	defer time.AfterFunc(newsPatience, func() { close(over) }).Stop()
	for _, lane := range lanes {
		lane.close(over)
	}
}
