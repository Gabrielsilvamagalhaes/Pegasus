package app

import (
	"sync"
	"time"
)

// agentChangesPace is how often the list of changes is read again at most. A folder of
// 2,000 files changes it as often (issue #36).
const agentChangesPace = 250 * time.Millisecond

// pacedNews passes news on at once, and then no more often than its pace. The last news
// always gets through.
//
//	news := newPacedNews(agentChangesPace, func() { emit(agentChangesChanged) })
//	defer news.close()
type pacedNews struct {
	pace time.Duration
	tell func()

	mutex sync.Mutex
	// resting is set while news wait, and hasMore when some came meanwhile.
	resting  *time.Timer
	hasMore  bool
	isClosed bool
}

func newPacedNews(pace time.Duration, tell func()) *pacedNews {
	return &pacedNews{pace: pace, tell: tell}
}

func (p *pacedNews) note() {
	if p.startRest() {
		p.tell()
	}
}

// startRest returns false when the news have to wait.
func (p *pacedNews) startRest() bool {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.isClosed {
		return false
	}
	if p.resting != nil {
		p.hasMore = true
		return false
	}
	p.resting = time.AfterFunc(p.pace, p.endRest)
	return true
}

func (p *pacedNews) endRest() {
	p.mutex.Lock()
	hadMore := p.hasMore
	p.resting, p.hasMore = nil, false
	p.mutex.Unlock()
	if hadMore {
		p.note()
	}
}

func (p *pacedNews) close() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.isClosed = true
	if p.resting != nil {
		p.resting.Stop()
	}
}
