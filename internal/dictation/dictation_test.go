package dictation

import (
	"bytes"
	"context"
	"errors"
	"io"
	"slices"
	"sync"
	"testing"
	"time"
)

// FakeMicrophone sends Samples and then stays silent until it is closed, or ends at
// once when IsUnplugged.
type FakeMicrophone struct {
	Samples     []byte
	IsUnplugged bool
	Err         error
	Closed      sync.WaitGroup
}

func (f *FakeMicrophone) Listen(ctx context.Context) (io.ReadCloser, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	f.Closed.Add(1)
	reader, writer := io.Pipe()
	stop := context.AfterFunc(ctx, func() { _ = writer.Close() })
	go func() {
		_, _ = writer.Write(f.Samples)
		if f.IsUnplugged {
			_ = writer.Close()
		}
	}()
	return &fakeSound{PipeReader: reader, writer: writer, done: func() { stop(); f.Closed.Done() }}, nil
}

type fakeSound struct {
	*io.PipeReader
	writer *io.PipeWriter
	done   func()
}

func (f *fakeSound) Close() error {
	f.done()
	return errors.Join(f.writer.Close(), f.PipeReader.Close())
}

// FakeTranscriber answers Text, or waits for the end of the context when it IsSlow.
type FakeTranscriber struct {
	Text    string
	Err     error
	IsSlow  bool
	Begun   chan struct{}
	Model   VoiceModel
	Phrases []Phrase
	// Finals is IsDraftFinal of its models.
	Finals bool
}

func (f *FakeTranscriber) Traits(EngineName) Traits { return Traits{IsDraftFinal: f.Finals} }

func (f *FakeTranscriber) Transcribe(ctx context.Context, model VoiceModel, phrase Phrase) (string, error) {
	f.Model, f.Phrases = model, append(f.Phrases, phrase)
	if f.IsSlow {
		close(f.Begun)
		<-ctx.Done()
		return "", ctx.Err()
	}
	return f.Text, f.Err
}

// hearing starts a dictation and waits until all of the sound was heard.
func hearing(t *testing.T, microphone *FakeMicrophone, transcriber *FakeTranscriber) (*Dictation, []float64) {
	t.Helper()
	heard := make(chan float64, 10_000)
	voice := New(microphone, transcriber, func(level float64) { heard <- level })
	t.Cleanup(voice.Cancel)
	if err := voice.Start(); err != nil {
		t.Fatalf("Start() = %v", err)
	}
	levels := []float64{}
	for range len(microphone.Samples) / chunkBytes {
		levels = append(levels, <-heard)
	}
	return voice, levels
}

var portuguese = Request{Model: VoiceModel{Engine: WhisperCpp, Path: "/models/turbo.bin"}, Language: "pt", Names: []string{"prod-01"}}

func TestWhatWasSaidIsWrittenDown(t *testing.T) {
	said := append(tone(0, time.Second/10), tone(0.1, time.Second/10)...)
	microphone, transcriber := &FakeMicrophone{Samples: said}, &FakeTranscriber{Text: " git pull na prod-01\n"}
	voice, levels := hearing(t, microphone, transcriber)
	if levels[0] != 0 || levels[len(levels)-1] < 0.5 {
		t.Errorf("levels = %v, want them to follow the voice", levels)
	}
	text, err := voice.Finish(t.Context(), portuguese)
	if err != nil || text != "git pull na prod-01" {
		t.Errorf("Finish() = %q, %v", text, err)
	}
	microphone.Closed.Wait()
	phrase := transcriber.Phrases[0]
	if transcriber.Model != portuguese.Model || phrase.Language != "pt" || phrase.Length != time.Second/5 {
		t.Errorf("transcribed %+v with %+v", phrase, transcriber.Model)
	}
	if !bytes.Equal(phrase.Sound, waveOf(said)) || phrase.Prompt != promptOf(portuguese.Names) {
		t.Error("the engine did not get the whole sound and the names")
	}
	if _, err := voice.Finish(t.Context(), portuguese); !errors.Is(err, ErrNotListening) {
		t.Errorf("a second Finish() = %v, want ErrNotListening", err)
	}
}

func TestSilenceIsNotGivenToTheEngine(t *testing.T) {
	transcriber := &FakeTranscriber{Text: "Thanks for watching!"}
	voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.001, time.Second)}, transcriber)
	if _, err := voice.Finish(t.Context(), portuguese); !errors.Is(err, ErrHeardNothing) || len(transcriber.Phrases) != 0 {
		t.Errorf("Finish() = %v after %d runs, want ErrHeardNothing after none", err, len(transcriber.Phrases))
	}
}

func TestANoiseThatIsNoSpeechIsNothing(t *testing.T) {
	voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.2, time.Second)}, &FakeTranscriber{Text: "[MUSIC]"})
	if _, err := voice.Finish(t.Context(), portuguese); !errors.Is(err, ErrHeardNothing) {
		t.Errorf("Finish() = %v, want ErrHeardNothing", err)
	}
}

func TestWithoutSoundThereIsNoMicrophone(t *testing.T) {
	voice := New(&FakeMicrophone{IsUnplugged: true}, &FakeTranscriber{}, func(float64) {})
	if err := voice.Start(); !errors.Is(err, ErrNoMicrophone) {
		t.Errorf("Start() = %v, want ErrNoMicrophone", err)
	}
	voice = New(&FakeMicrophone{Err: ErrNoRecorder}, &FakeTranscriber{}, func(float64) {})
	if err := voice.Start(); !errors.Is(err, ErrNoRecorder) {
		t.Errorf("Start() = %v, want ErrNoRecorder", err)
	}
}

func TestAMicrophoneThatIsUnpluggedKeepsWhatWasSaid(t *testing.T) {
	voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.1, time.Second), IsUnplugged: true}, &FakeTranscriber{Text: "ls"})
	if text, err := voice.Finish(t.Context(), portuguese); err != nil || text != "ls" {
		t.Errorf("Finish() = %q, %v; want what was said before", text, err)
	}
}

func TestCancelEndsTheDictationAtAnyStep(t *testing.T) {
	microphone := &FakeMicrophone{Samples: tone(0.1, time.Second)}
	transcriber := &FakeTranscriber{IsSlow: true, Begun: make(chan struct{})}
	voice, _ := hearing(t, microphone, transcriber)
	voice.Cancel()
	microphone.Closed.Wait()
	if _, err := voice.Finish(t.Context(), portuguese); !errors.Is(err, ErrNotListening) {
		t.Errorf("Finish() after Cancel() = %v, want ErrNotListening", err)
	}
	if err := voice.Start(); err != nil {
		t.Fatalf("Start() after Cancel() = %v", err)
	}
	finished := make(chan error)
	go func() {
		_, err := voice.Finish(t.Context(), portuguese)
		finished <- err
	}()
	<-transcriber.Begun
	voice.Cancel()
	if err := <-finished; !errors.Is(err, ErrCanceled) {
		t.Errorf("Finish() = %v, want ErrCanceled", err)
	}
}

func TestStartingAgainDropsTheEarlierRecording(t *testing.T) {
	microphone := &FakeMicrophone{Samples: tone(0.1, time.Second)}
	voice, _ := hearing(t, microphone, &FakeTranscriber{Text: "ls"})
	if err := voice.Start(); err != nil {
		t.Fatalf("a second Start() = %v", err)
	}
	if _, err := voice.Finish(t.Context(), portuguese); err != nil {
		t.Errorf("Finish() = %v", err)
	}
	microphone.Closed.Wait()
}

func TestPegasusStopsToListenAtTheLimit(t *testing.T) {
	said := tone(0.1, LongestRecording+time.Second)
	started, err := record(t.Context(), &FakeMicrophone{Samples: said}, func(float64) {})
	if err != nil {
		t.Fatal(err)
	}
	<-started.ended
	started.stop()
	if got := durationOf(started.heard()); got != LongestRecording {
		t.Errorf("recorded %s, want %s", got, LongestRecording)
	}
}

func TestAnUnknownLanguageIsRefused(t *testing.T) {
	voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.1, time.Second)}, &FakeTranscriber{})
	if _, err := voice.Finish(t.Context(), Request{Language: "--help"}); err == nil {
		t.Error("Finish() with an unknown language = nil, want an error")
	}
	if !slices.Contains(Languages(), "pt") {
		t.Error("Languages() has no Portuguese")
	}
}
