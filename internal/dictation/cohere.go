package dictation

import (
	"context"
	"strconv"
	"time"
)

// Cohere writes speech down with a Cohere Transcribe 2 model and transcribe.cpp. The
// processor is enough for it: 0.5 to 1 second for a phrase with an Intel i7-1255U. The
// program is build/linux/transcribe/phrase-writer.c.
//
//	cohere := dictation.FindCohere("/usr/bin/pegasus")
type Cohere struct{ program }

// FindCohere looks for the engine of the Pegasus at executable. Every use of one that is
// not there is ErrNoEngine.
//
//	cohere := dictation.FindCohere("/usr/bin/pegasus")
func FindCohere(executable string) *Cohere {
	return &Cohere{findProgram(executable, "transcribe", "phrase-writer")}
}

// Traits tells that a draft is final: the model writes the same with one try each time,
// and has no words that a draft would leave out.
//
//	languages := cohere.Traits().Languages
func (c *Cohere) Traits() Traits {
	return Traits{
		IsInstalled: c.IsInstalled(), IsDraftFinal: true,
		// The model also knows Greek, which Languages does not offer.
		Languages: []Language{"ar", "zh", "nl", "en", "fr", "de", "it", "ja", "ko", "pl", "pt", "es", "vi"},
	}
}

// IsSlow is false: the processor is enough.
//
//	if cohere.IsSlow() { warn() }
func (c *Cohere) IsSlow() bool { return false }

// Transcribe returns what is said in phrase, with the model at modelPath. The model takes
// no hints, so the prompt is left out: see inWriting for the names and commands.
//
//	text, err := cohere.Transcribe(ctx, modelPath, phrase)
func (c *Cohere) Transcribe(ctx context.Context, modelPath string, phrase Phrase) (string, error) {
	return c.run(ctx, phrase.Sound, modelPath, string(phrase.Language), strconv.Itoa(threads()))
}

// PhraseTime measures how long a short phrase takes with the model at modelPath.
//
//	phraseTime, err := cohere.PhraseTime(ctx, modelPath)
func (c *Cohere) PhraseTime(ctx context.Context, modelPath string) (time.Duration, error) {
	return c.timeOf(func(sample Phrase) error {
		_, err := c.Transcribe(ctx, modelPath, sample)
		return err
	})
}
