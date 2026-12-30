// Package dictation turns what the user says into text on this computer: it records the
// microphone and runs a speech engine. The sound stays in memory and is dropped once it is
// written down.
//
//	dictation := dictation.New(dictation.SystemMicrophone{}, engines, showLevel)
//	err := dictation.Start()
//	text, err := dictation.Finish(ctx, dictation.Request{Model: model, Language: "pt"})
package dictation

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"
	"unicode"
)

const (
	// LongestRecording is where Pegasus stops to listen. What was said until then
	// counts.
	LongestRecording = 2 * time.Minute
	// firstSound is how long a microphone may take to send something.
	firstSound = 3 * time.Second
)

var (
	// ErrNoMicrophone means that no sound came from a microphone.
	ErrNoMicrophone = errors.New("no sound came from a microphone")
	// ErrHeardNothing means that nobody spoke, or too quietly.
	ErrHeardNothing = errors.New("no speech in the recording")
	// ErrNotListening means that there is no recording to finish.
	ErrNotListening = errors.New("nothing is being recorded")
	// ErrCanceled means that the user canceled the dictation.
	ErrCanceled = errors.New("the dictation was canceled")
)

// Microphone gives raw sound: 16-bit little-endian samples, 16,000 a second, one
// channel. *SystemMicrophone implements it.
//
//	sound, err := microphone.Listen(ctx)
type Microphone interface {
	Listen(ctx context.Context) (io.ReadCloser, error)
}

// Transcriber writes speech down. Engines implements it.
//
//	text, err := transcriber.Transcribe(ctx, model, phrase)
type Transcriber interface {
	Transcribe(ctx context.Context, model VoiceModel, phrase Phrase) (string, error)
	Traits(engine EngineName) Traits
}

// Request is how to write down what was recorded. Names are the servers of the user.
//
//	request := dictation.Request{Model: model, Language: "pt", Names: []string{"prod-01"}}
type Request struct {
	Model    VoiceModel
	Language Language
	Names    []string
	// isDraft is set for a text that is written again when more was said.
	isDraft bool
}

// Dictation is one microphone and what is being said into it. There is one dictation at
// a time. It is safe for concurrent use.
//
//	dictation := dictation.New(dictation.SystemMicrophone{}, engines, showLevel)
//	defer dictation.Cancel()
type Dictation struct {
	microphone  Microphone
	transcriber Transcriber
	onLevel     func(level float64)

	mutex     sync.Mutex
	recording *recording
	// cancel ends the current dictation, whichever step it is at.
	cancel context.CancelFunc
}

// New returns a dictation that is not listening. onLevel hears how loud the voice is,
// from 0 to 1, about twenty times a second.
//
//	dictation := dictation.New(dictation.SystemMicrophone{}, engines, showLevel)
func New(microphone Microphone, transcriber Transcriber, onLevel func(level float64)) *Dictation {
	return &Dictation{microphone: microphone, transcriber: transcriber, onLevel: onLevel, cancel: func() {}}
}

// Start listens, in place of an earlier dictation. It returns once sound arrives, so
// that no word is lost after it.
//
//	err := dictation.Start()
func (d *Dictation) Start() error {
	ctx, cancel := context.WithCancel(context.Background())
	d.replace(cancel, nil)
	started, err := record(ctx, d.microphone, d.onLevel)
	if err != nil {
		cancel()
		return err
	}
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if ctx.Err() != nil {
		started.stop()
		return ErrCanceled
	}
	d.recording = started
	return nil
}

// replace ends the current dictation and makes cancel the way to end the next one.
func (d *Dictation) replace(cancel context.CancelFunc, next *recording) {
	d.mutex.Lock()
	endCurrent, current := d.cancel, d.recording
	d.cancel, d.recording = cancel, next
	d.mutex.Unlock()
	endCurrent()
	if current != nil {
		current.stop()
	}
}

// Finish stops to listen and returns what was said.
//
//	text, err := dictation.Finish(ctx, request)
func (d *Dictation) Finish(ctx context.Context, request Request) (string, error) {
	if err := request.Language.check(); err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ended, err := d.endRecording(cancel)
	if err != nil {
		return "", err
	}
	if !d.transcriber.Traits(request.Model.Engine).IsDraftFinal {
		return d.writeDown(ctx, ended.heard(), request)
	}
	text, err := ended.draft.finish(ctx, ended.heard(), d.pieceWriter(request))
	if err == nil && text == "" {
		return "", ErrHeardNothing
	}
	return text, err
}

// SoFar returns what was said until now, while the dictation goes on listening. The last
// words may change the next time. It ends with ErrCanceled when Finish or Cancel does not
// wait for it.
//
//	text, err := dictation.SoFar(ctx, request)
func (d *Dictation) SoFar(ctx context.Context, request Request) (string, error) {
	if err := request.Language.check(); err != nil {
		return "", err
	}
	d.mutex.Lock()
	current := d.recording
	d.mutex.Unlock()
	if current == nil {
		return "", ErrNotListening
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(current.listening, cancel)()
	request.isDraft = true
	return current.draft.update(ctx, current.heard(), d.pieceWriter(request))
}

// pieceWriter writes pieces of a draft down, where silence is no failure.
func (d *Dictation) pieceWriter(request Request) writer {
	return func(ctx context.Context, samples []byte) (string, error) {
		text, err := d.writeDown(ctx, samples, request)
		if errors.Is(err, ErrHeardNothing) {
			return "", nil
		}
		return text, err
	}
}

func (d *Dictation) writeDown(ctx context.Context, samples []byte, request Request) (string, error) {
	if !hasSpeech(samples) {
		return "", ErrHeardNothing
	}
	output, err := d.transcriber.Transcribe(ctx, request.Model, Phrase{
		Sound: waveOf(samples), Length: durationOf(samples), Language: request.Language, Prompt: promptOf(request.Names),
		IsDraft: request.isDraft,
	})
	if errors.Is(err, context.Canceled) {
		return "", ErrCanceled
	}
	if err != nil {
		return "", fmt.Errorf("write down what was said: %w", err)
	}
	if text := spokenText(output); text != "" {
		return inWriting(text, request.Names), nil
	}
	return "", ErrHeardNothing
}

// endRecording stops to listen. From then on Cancel calls cancel.
func (d *Dictation) endRecording(cancel context.CancelFunc) (*recording, error) {
	d.mutex.Lock()
	current, stopListening := d.recording, d.cancel
	if current == nil {
		d.mutex.Unlock()
		return nil, ErrNotListening
	}
	d.recording, d.cancel = nil, cancel
	d.mutex.Unlock()
	current.stop()
	stopListening()
	current.draft.close()
	return current, nil
}

// Cancel ends the dictation at any step and drops what was said.
//
//	dictation.Cancel()
func (d *Dictation) Cancel() { d.replace(func() {}, nil) }

func isWordRune(letter rune) bool { return unicode.IsLetter(letter) || unicode.IsDigit(letter) }
