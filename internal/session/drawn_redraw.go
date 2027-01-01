package session

import "time"

const (
	// redrawGap is between two times that a program draws, and answerTime how long what it
	// draws can be the answer to a key.
	redrawGap  = 300 * time.Millisecond
	answerTime = time.Second
	// redrawMemory is within which a program that drew twice by itself is taken to go on with
	// it. top draws every three seconds.
	redrawMemory = 30 * time.Second
)

// redrawWatch tells a program that draws new figures by itself, such as htop, from one that
// waits for a key, such as vim (issue #35). The mutex of the terminal guards it.
type redrawWatch struct {
	// drawn is when it last drew, and typed when it last got keys.
	drawn, typed time.Time
	// before and last are the last two times that it drew by itself.
	before, last time.Time
}

// noteOutput takes whether the program had the whole screen before: what it printed until then,
// and its first drawing, are no redraws.
func (w *redrawWatch) noteOutput(now time.Time, hadScreen bool) {
	if hadScreen && now.Sub(w.drawn) >= redrawGap && now.Sub(w.typed) >= answerTime {
		w.before, w.last = w.last, now
	}
	w.drawn = now
}

func (w *redrawWatch) noteKeys(now time.Time) { w.typed = now }

// noteRestless is for a program that did not stand still for long although it got no key.
func (w *redrawWatch) noteRestless(now time.Time) { w.before, w.last = now, now }

func (w *redrawWatch) isLive(now time.Time) bool {
	return !w.before.IsZero() && now.Sub(w.before) < redrawMemory
}

// untilAnswered returns how long to wait for what a full-screen program draws after a key. It
// has answered once it drew something and then stood still.
func (w *redrawWatch) untilAnswered(now time.Time) time.Duration {
	if !w.drawn.After(w.typed) {
		return w.typed.Add(answerTime).Sub(now)
	}
	return min(w.drawn.Add(stillPeriod).Sub(now), w.typed.Add(stillPatience).Sub(now))
}
