package dictation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"
)

const (
	engineName = "whisper-cli"
	// shortSound fits in shortContext. Whisper always works through its whole context,
	// which stands for 30 seconds, so half of it takes about half the time.
	shortSound   = 15 * time.Second
	shortContext = "768"
	// A draft of a beginning gets less, to show the first words soon: 1.1 seconds in place
	// of 1.6 with an Intel Iris Xe. With less than this Whisper repeats itself.
	draftSound    = 4 * time.Second
	draftContext  = "512"
	probePatience = 10 * time.Second
)

// Whisper writes speech down with whisper-cli of whisper.cpp.
//
//	whisper := dictation.FindWhisper("/usr/bin/pegasus")
type Whisper struct {
	program
	// isSlow starts the engine once.
	isSlow func() bool
}

// FindWhisper looks for the engine of the Pegasus at executable. Every use of one that is
// not there is ErrNoEngine.
//
//	whisper := dictation.FindWhisper("/usr/bin/pegasus")
func FindWhisper(executable string) *Whisper {
	whisper := &Whisper{program: findProgram(executable, "whisper", engineName)}
	whisper.isSlow = sync.OnceValue(func() bool { return !whisper.HasGraphicsCard(context.Background()) })
	return whisper
}

// Traits tells that the end is worth writing again: with the whole recording and more
// tries Whisper corrects words of its drafts.
//
//	languages := whisper.Traits().Languages
func (w *Whisper) Traits() Traits {
	return Traits{IsInstalled: w.IsInstalled(), Languages: Languages()}
}

// IsSlow tells whether there is no graphics card that whisper.cpp can use: the processor
// alone needs 10 seconds and more for a phrase.
//
//	if whisper.IsSlow() { warn() }
func (w *Whisper) IsSlow() bool { return w.isSlow() }

var foundCards = regexp.MustCompile(`ggml_vulkan: Found [1-9]\d* Vulkan devices`)

// HasGraphicsCard tells whether the engine finds a graphics card it can use. The
// engine looks for one before it notices that the file it was given is no model.
//
//	isSlow := !whisper.HasGraphicsCard(ctx)
func (w *Whisper) HasGraphicsCard(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, probePatience)
	defer cancel()
	var failed *engineError
	_, err := w.run(ctx, nil, "-m", os.DevNull, "-f", filepath.Join(w.folder, sampleName))
	return errors.As(err, &failed) && foundCards.MatchString(failed.output)
}

// Phrase is what to write down, and what helps to.
//
//	phrase := dictation.Phrase{Sound: wave, Language: "pt", Prompt: "prod-01, prod-02."}
type Phrase struct {
	// Sound is a WAV file.
	Sound    []byte
	Length   time.Duration
	Language Language
	Prompt   string
	// IsDraft tells that time counts more than the last word being right.
	IsDraft bool
}

// audioContext returns how much of its context Whisper works through, or "" for all.
func (p Phrase) audioContext() string {
	switch {
	case p.IsDraft && p.Length <= draftSound:
		return draftContext
	case p.Length <= shortSound:
		return shortContext
	}
	return ""
}

// Transcribe returns what is said in phrase, with the model at modelPath. The sound goes
// to the engine through a pipe and is never on the disk.
//
//	text, err := whisper.Transcribe(ctx, modelPath, phrase)
func (w *Whisper) Transcribe(ctx context.Context, modelPath string, phrase Phrase) (string, error) {
	arguments := []string{
		"-m", modelPath, "-l", string(phrase.Language), "-t", strconv.Itoa(threads()),
		// Text as a file, whose name "-" is the standard output.
		"-nt", "-sns", "-otxt", "-f", "-",
	}
	if context := phrase.audioContext(); context != "" {
		arguments = append(arguments, "-ac", context)
	}
	if phrase.IsDraft {
		// One candidate and one try. With five Whisper sometimes went on after the end of a
		// beginning, up to its limit, which took 2 seconds more.
		arguments = append(arguments, "-nf", "-bs", "1", "-bo", "1")
	}
	if phrase.Prompt != "" {
		arguments = append(arguments, "--prompt", phrase.Prompt)
	}
	return w.run(ctx, phrase.Sound, arguments...)
}

// PhraseTime measures how long a short phrase takes with the model at modelPath.
//
//	phraseTime, err := whisper.PhraseTime(ctx, modelPath)
func (w *Whisper) PhraseTime(ctx context.Context, modelPath string) (time.Duration, error) {
	return w.timeOf(func(sample Phrase) error {
		_, err := w.Transcribe(ctx, modelPath, sample)
		return err
	})
}
