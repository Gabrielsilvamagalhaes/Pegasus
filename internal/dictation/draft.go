package dictation

import (
	"context"
	"math"
	"strings"
	"sync"
	"time"
)

const (
	// shortestPiece is the least that Whisper makes sense of. From less it often writes a
	// word that nobody said.
	shortestPiece = 1500 * time.Millisecond
	// longestPiece fits in shortContext, so a draft takes the same time however long the
	// user has been speaking.
	longestPiece = 14 * time.Second
	// earliestCut keeps enough in a piece for Whisper to understand it.
	earliestCut = 7 * time.Second
	// pauseLength is how much sound is compared to find where the user paused.
	pauseLength = bytesPerSecond / 5
)

// writer writes samples down, or returns "" when nobody speaks in them.
type writer func(ctx context.Context, samples []byte) (string, error)

// draft is what was written of a recording that still goes on. Whisper changes its mind
// about the last words as it hears more, so the end is written again each time. What is
// further back is settled.
type draft struct {
	// mutex is held while the engine runs: two of them would share the graphics card.
	mutex   sync.Mutex
	isOver  bool
	settled []string
	// text is what is said between start and end, places in the samples.
	text       string
	start, end int
}

// update returns what is said in samples, which begin as those of the last time.
func (d *draft) update(ctx context.Context, samples []byte, write writer) (string, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.isOver {
		return "", ErrCanceled
	}
	return d.write(ctx, samples, shortestPiece, write)
}

// finish returns what is said in all of samples. It writes only what the draft has not
// heard, so it takes no time when the user was silent at the end.
func (d *draft) finish(ctx context.Context, samples []byte, write writer) (string, error) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return d.write(ctx, samples, 0, write)
}

func (d *draft) write(ctx context.Context, samples []byte, shortest time.Duration, write writer) (string, error) {
	for durationOf(samples[d.start:]) > longestPiece {
		if err := d.settle(ctx, samples, write); err != nil {
			return "", err
		}
	}
	if err := d.rewriteEnd(ctx, samples, shortest, write); err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.Join(append(d.settled[:len(d.settled):len(d.settled)], d.text), " ")), nil
}

// settle writes the oldest piece for the last time.
func (d *draft) settle(ctx context.Context, samples []byte, write writer) error {
	cut := d.start + quietestMoment(samples[d.start:d.start+bytesOf(longestPiece)], bytesOf(earliestCut))
	text, err := write(ctx, samples[d.start:cut])
	if err != nil {
		return err
	}
	if text != "" {
		d.settled = append(d.settled, text)
	}
	d.text, d.start, d.end = "", cut, cut
	return nil
}

// rewriteEnd leaves the text as it is while the user is silent.
func (d *draft) rewriteEnd(ctx context.Context, samples []byte, shortest time.Duration, write writer) error {
	if durationOf(samples[d.start:]) < shortest || !hasSpeech(samples[d.end:]) {
		return nil
	}
	text, err := write(ctx, samples[d.start:])
	if err != nil {
		return err
	}
	d.text, d.end = text, len(samples)
	return nil
}

// close waits until the engine is free. After it only finish writes.
func (d *draft) close() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.isOver = true
}

func bytesOf(length time.Duration) int { return int(length.Seconds() * bytesPerSecond) }

// quietestMoment returns the middle of the quietest part of samples behind from, where a
// cut is least likely to go through a word.
func quietestMoment(samples []byte, from int) int {
	quietest, least := len(samples), math.Inf(1)
	for start := from; start+pauseLength <= len(samples); start += chunkBytes {
		if found := loudness(samples[start : start+pauseLength]); found < least {
			quietest, least = start+pauseLength/2, found
		}
	}
	return quietest
}
