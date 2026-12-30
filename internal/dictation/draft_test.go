package dictation

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

// pieces notes how much sound each run gets and answers the texts in turn.
type pieces struct {
	lengths []time.Duration
	texts   []string
	err     error
}

func (p *pieces) write(_ context.Context, samples []byte) (string, error) {
	p.lengths = append(p.lengths, durationOf(samples))
	if p.err != nil {
		return "", p.err
	}
	text := p.texts[0]
	p.texts = p.texts[1:]
	return text, nil
}

func (p *pieces) check(t *testing.T, soFar *draft, samples []byte, want string, lengths ...time.Duration) {
	t.Helper()
	p.lengths = nil
	text, err := soFar.update(t.Context(), samples, p.write)
	if err != nil || text != want || !slices.Equal(p.lengths, lengths) {
		t.Errorf("update() = %q, %v from pieces of %v; want %q from %v", text, err, p.lengths, want, lengths)
	}
}

func TestTheDraftIsWrittenAgainWhileTheUserSpeaks(t *testing.T) {
	engine, soFar := &pieces{texts: []string{"git pool", "git pull na prod-01"}}, &draft{}
	voice, silence := tone(0.1, 3*time.Second), tone(0, time.Second)
	engine.check(t, soFar, voice[:bytesOf(time.Second/2)], "")
	engine.check(t, soFar, voice[:bytesOf(2*time.Second)], "git pool", 2*time.Second)
	engine.check(t, soFar, voice, "git pull na prod-01", 3*time.Second)
	engine.check(t, soFar, append(voice, silence...), "git pull na prod-01")
}

func TestALongDraftIsSettledWhereTheUserPaused(t *testing.T) {
	engine, soFar := &pieces{texts: []string{"first", "second", "second and third"}}, &draft{}
	said := slices.Concat(tone(0.1, 9*time.Second), tone(0, 200*time.Millisecond), tone(0.1, 10*time.Second))
	cut := 9100 * time.Millisecond
	engine.check(t, soFar, said[:bytesOf(16*time.Second)], "first second", cut, 16*time.Second-cut)
	engine.check(t, soFar, said, "first second and third", durationOf(said)-cut)
}

func TestAFailedRunKeepsTheDraft(t *testing.T) {
	engine, soFar := &pieces{texts: []string{"first", "second"}}, &draft{}
	said := tone(0.1, 20*time.Second)
	engine.err = errors.New("no memory")
	if _, err := soFar.update(t.Context(), said, engine.write); !errors.Is(err, engine.err) {
		t.Errorf("update() = %v, want %v", err, engine.err)
	}
	engine.err = nil
	engine.check(t, soFar, said, "first second", 7100*time.Millisecond, 12900*time.Millisecond)
}

func TestNothingIsWrittenBehindAClosedDraft(t *testing.T) {
	engine, soFar := &pieces{}, &draft{}
	soFar.close()
	if _, err := soFar.update(t.Context(), tone(0.1, 2*time.Second), engine.write); !errors.Is(err, ErrCanceled) || len(engine.lengths) != 0 {
		t.Errorf("update() = %v after %d runs, want ErrCanceled after none", err, len(engine.lengths))
	}
}

func TestWhatWasSaidSoFarIsReadWhileListening(t *testing.T) {
	said, transcriber := tone(0.1, 2*time.Second), &FakeTranscriber{Text: " git pull\n"}
	voice, _ := hearing(t, &FakeMicrophone{Samples: said}, transcriber)
	if text, err := voice.SoFar(t.Context(), portuguese); err != nil || text != "git pull" {
		t.Errorf("SoFar() = %q, %v", text, err)
	}
	if text, err := voice.Finish(t.Context(), portuguese); err != nil || text != "git pull" {
		t.Errorf("Finish() = %q, %v", text, err)
	}
	if draft, final := transcriber.Phrases[0], transcriber.Phrases[1]; !draft.IsDraft || final.IsDraft {
		t.Errorf("draft = %t then %t, want only the first one", draft.IsDraft, final.IsDraft)
	}
	if _, err := voice.SoFar(t.Context(), portuguese); !errors.Is(err, ErrNotListening) {
		t.Errorf("SoFar() after Finish() = %v, want ErrNotListening", err)
	}
	if _, err := voice.SoFar(t.Context(), Request{Language: "--help"}); err == nil {
		t.Error("SoFar() with an unknown language = nil, want an error")
	}
}

func TestASoundThatIsNoSpeechIsAnEmptyDraft(t *testing.T) {
	voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.1, 2*time.Second)}, &FakeTranscriber{Text: "[MUSIC]"})
	if text, err := voice.SoFar(t.Context(), portuguese); err != nil || text != "" {
		t.Errorf("SoFar() = %q, %v; want nothing", text, err)
	}
}

// A model whose drafts are as good as its final text writes only what is new.
func TestFinishTakesTheDraftOfAModelThatNeedsNoSecondLook(t *testing.T) {
	said, transcriber := tone(0.1, 2*time.Second), &FakeTranscriber{Text: "git pull", Finals: true}
	voice, _ := hearing(t, &FakeMicrophone{Samples: said}, transcriber)
	if _, err := voice.SoFar(t.Context(), portuguese); err != nil {
		t.Fatal(err)
	}
	if text, err := voice.Finish(t.Context(), portuguese); err != nil || text != "git pull" || len(transcriber.Phrases) != 1 {
		t.Errorf("Finish() = %q, %v after %d runs, want the draft after one", text, err, len(transcriber.Phrases))
	}
}

func TestFinishWritesAPhraseThatWasTooShortForADraft(t *testing.T) {
	for _, c := range []struct {
		loudness float64
		want     error
	}{{0.1, nil}, {0, ErrHeardNothing}} {
		voice, _ := hearing(t, &FakeMicrophone{Samples: tone(c.loudness, time.Second)}, &FakeTranscriber{Text: "ls", Finals: true})
		if text, err := voice.Finish(t.Context(), portuguese); !errors.Is(err, c.want) || (err == nil && text != "ls") {
			t.Errorf("Finish() of loudness %v = %q, %v; want %v", c.loudness, text, err, c.want)
		}
	}
}

// The final text must not wait for a draft that nobody needs any more.
func TestFinishAndCancelEndTheDraftThatIsBeingWritten(t *testing.T) {
	for name, end := range map[string]func(*Dictation){
		"Cancel": (*Dictation).Cancel,
		"Finish": func(voice *Dictation) { _, _ = voice.endRecording(func() {}) },
	} {
		transcriber := &FakeTranscriber{IsSlow: true, Begun: make(chan struct{})}
		voice, _ := hearing(t, &FakeMicrophone{Samples: tone(0.1, 2*time.Second)}, transcriber)
		ended := make(chan error)
		go func() {
			_, err := voice.SoFar(t.Context(), portuguese)
			ended <- err
		}()
		<-transcriber.Begun
		go end(voice)
		if err := <-ended; !errors.Is(err, ErrCanceled) {
			t.Errorf("%s: SoFar() = %v, want ErrCanceled", name, err)
		}
	}
}
