package dictation

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"
)

// recording collects what a microphone sends until it is stopped.
type recording struct {
	sound   io.ReadCloser
	onLevel func(level float64)
	// closing ends the recorder once, whoever asks first.
	closing sync.Once
	// ended is closed when nothing more is collected, and samples can be read.
	ended   chan struct{}
	samples []byte
}

// record returns once the first sound arrived.
func record(ctx context.Context, microphone Microphone, onLevel func(level float64)) (*recording, error) {
	sound, err := microphone.Listen(ctx)
	if err != nil {
		return nil, err
	}
	started := &recording{sound: sound, onLevel: onLevel, ended: make(chan struct{})}
	first := make(chan struct{})
	go started.collect(first)
	select {
	case <-first:
		return started, nil
	case <-started.ended:
	case <-ctx.Done():
	case <-time.After(firstSound):
	}
	started.stop()
	if ctx.Err() != nil {
		return nil, ErrCanceled
	}
	return nil, fmt.Errorf("%w: waited %s", ErrNoMicrophone, firstSound)
}

// collect owns samples until it closes ended.
func (r *recording) collect(first chan<- struct{}) {
	defer close(r.ended)
	chunk := make([]byte, chunkBytes)
	limit := int(LongestRecording.Seconds()) * bytesPerSecond
	for len(r.samples) < limit {
		if _, err := io.ReadFull(r.sound, chunk); err != nil {
			slog.Debug("dictation_sound_ended", "error", err.Error())
			return
		}
		if len(r.samples) == 0 {
			close(first)
		}
		r.samples = append(r.samples, chunk...)
		r.onLevel(levelOf(loudness(chunk)))
	}
	r.close()
	r.onLevel(0)
}

func (r *recording) close() {
	r.closing.Do(func() { _ = r.sound.Close() })
}

// stop ends the recorder and returns what it sent.
func (r *recording) stop() []byte {
	r.close()
	<-r.ended
	return r.samples
}
