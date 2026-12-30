package dictation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	engineName = "whisper-cli"
	sampleName = "sample.wav"
	// shortSound fits in shortContext. Whisper always works through its whole context,
	// which stands for 30 seconds, so half of it takes about half the time.
	shortSound   = 15 * time.Second
	shortContext = "768"
	// A draft of a beginning gets less, to show the first words soon: 1.1 seconds in place
	// of 1.6 with an Intel Iris Xe. With less than this Whisper repeats itself.
	draftSound   = 4 * time.Second
	draftContext = "512"
	// quickRun is a first run after which a second one is worth its time.
	quickRun       = 10 * time.Second
	probePatience  = 10 * time.Second
	complaintLimit = 2000
)

// ErrNoEngine means that this build of Pegasus came without whisper.cpp.
var ErrNoEngine = errors.New("whisper.cpp is not installed with this Pegasus")

// Whisper writes speech down with whisper-cli of whisper.cpp, a process for each
// phrase: between two of them it takes no memory.
//
//	whisper := dictation.FindWhisper("/usr/bin/pegasus")
type Whisper struct{ folder string }

// FindWhisper looks for the engine of the Pegasus at executable: beside a build, and in
// /usr/lib/pegasus for the package. Every use of one that is not there is ErrNoEngine.
//
//	whisper := dictation.FindWhisper("/usr/bin/pegasus")
func FindWhisper(executable string) *Whisper {
	beside := filepath.Dir(executable)
	for _, folder := range []string{
		filepath.Join(beside, "whisper"), filepath.Join(filepath.Dir(beside), "lib", "pegasus", "whisper"),
	} {
		if info, err := os.Stat(filepath.Join(folder, engineName)); err == nil && info.Mode().IsRegular() {
			return &Whisper{folder: folder}
		}
	}
	return &Whisper{}
}

// IsInstalled tells whether there is an engine.
//
//	if whisper.IsInstalled() { offerModels() }
func (w *Whisper) IsInstalled() bool { return w.folder != "" }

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

// threads leaves half of the processor to everything else.
func threads() int { return min(8, max(2, runtime.NumCPU()/2)) }

// PhraseTime measures how long a short phrase takes with the model at modelPath. The
// first run also prepares the graphics card, so a second one counts, unless the
// computer is so slow that this makes no difference.
//
//	phraseTime, err := whisper.PhraseTime(ctx, modelPath)
func (w *Whisper) PhraseTime(ctx context.Context, modelPath string) (time.Duration, error) {
	sound, err := os.ReadFile(filepath.Join(w.folder, sampleName))
	if err != nil {
		return 0, fmt.Errorf("read the sample to measure with: %w", err)
	}
	phrase := Phrase{Sound: sound, Length: durationOf(sound), Language: "en"}
	taken := time.Duration(0)
	for range 2 {
		start := time.Now()
		if _, err := w.Transcribe(ctx, modelPath, phrase); err != nil {
			return 0, err
		}
		if taken = time.Since(start); taken > quickRun {
			break
		}
	}
	return taken, nil
}

// engineError is a run of the engine that failed, with what it wrote.
type engineError struct {
	reason error
	output string
}

func (e *engineError) Error() string {
	return fmt.Sprintf("run %s: %v: %s", engineName, e.reason, strings.TrimSpace(e.output))
}

func (e *engineError) Unwrap() error { return e.reason }

func (w *Whisper) run(ctx context.Context, input []byte, arguments ...string) (string, error) {
	if !w.IsInstalled() {
		return "", ErrNoEngine
	}
	command := exec.CommandContext(ctx, filepath.Join(w.folder, engineName), arguments...)
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	var text, complaints bytes.Buffer
	command.Stdin, command.Stdout, command.Stderr = bytes.NewReader(input), &text, &complaints
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", &engineError{reason: err, output: endOf(complaints.String())}
	}
	return text.String(), nil
}

func endOf(output string) string { return output[max(0, len(output)-complaintLimit):] }
