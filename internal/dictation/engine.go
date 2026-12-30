package dictation

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
)

const (
	sampleName = "sample.wav"
	// quickRun is a first run after which a second one is worth its time.
	quickRun       = 10 * time.Second
	complaintLimit = 2000
)

// ErrNoEngine means that this build of Pegasus came without the program a model needs.
var ErrNoEngine = errors.New("the speech engine is not installed with this Pegasus")

// EngineName is the program that runs a voice model.
//
//	engine := engines[dictation.WhisperCpp]
type EngineName string

// Engines that Pegasus comes with.
const (
	WhisperCpp    EngineName = "whisper.cpp"
	TranscribeCpp EngineName = "transcribe.cpp"
)

// VoiceModel is a file on this computer and the engine that can read it.
//
//	model := dictation.VoiceModel{Engine: dictation.WhisperCpp, Path: path}
type VoiceModel struct {
	Engine EngineName
	Path   string
}

// Traits are what sets the models of an engine apart.
//
//	languages := whisper.Traits().Languages
type Traits struct {
	IsInstalled bool
	// IsDraftFinal tells that a draft is as good as the text of the whole recording, so
	// that nothing is written again at the end.
	IsDraftFinal bool
	Languages    []Language
}

// Engine writes speech down with the model at modelPath. *Whisper and *Cohere implement it.
//
//	text, err := engine.Transcribe(ctx, modelPath, phrase)
type Engine interface {
	Transcribe(ctx context.Context, modelPath string, phrase Phrase) (string, error)
	PhraseTime(ctx context.Context, modelPath string) (time.Duration, error)
	Traits() Traits
	// IsSlow tells that this computer lacks what the engine needs to keep up with a voice.
	IsSlow() bool
}

// Engines finds the engine of a model. It implements Transcriber.
//
//	engines := dictation.FindEngines("/usr/bin/pegasus")
type Engines map[EngineName]Engine

// FindEngines looks for the engines of the Pegasus at executable: beside a build, and in
// /usr/lib/pegasus for the package.
//
//	engines := dictation.FindEngines("/usr/bin/pegasus")
func FindEngines(executable string) Engines {
	return Engines{WhisperCpp: FindWhisper(executable), TranscribeCpp: FindCohere(executable)}
}

// Transcribe returns what is said in phrase.
//
//	text, err := engines.Transcribe(ctx, model, phrase)
func (e Engines) Transcribe(ctx context.Context, model VoiceModel, phrase Phrase) (string, error) {
	engine, isKnown := e[model.Engine]
	if !isKnown {
		return "", e.unknown(model.Engine)
	}
	return engine.Transcribe(ctx, model.Path, phrase)
}

// PhraseTime measures how long a short phrase takes with model.
//
//	phraseTime, err := engines.PhraseTime(ctx, model)
func (e Engines) PhraseTime(ctx context.Context, model VoiceModel) (time.Duration, error) {
	engine, isKnown := e[model.Engine]
	if !isKnown {
		return 0, e.unknown(model.Engine)
	}
	return engine.PhraseTime(ctx, model.Path)
}

// Traits returns those of an engine, which are empty for one that is not there.
//
//	languages := engines.Traits(dictation.TranscribeCpp).Languages
func (e Engines) Traits(name EngineName) Traits {
	if engine, isKnown := e[name]; isKnown {
		return engine.Traits()
	}
	return Traits{}
}

// IsSlow tells whether an engine cannot keep up with a voice on this computer. The first
// call may start the engine to find out.
//
//	if engines.IsSlow(dictation.WhisperCpp) { warn() }
func (e Engines) IsSlow(name EngineName) bool {
	engine, isKnown := e[name]
	return isKnown && engine.IsSlow()
}

func (e Engines) unknown(name EngineName) error {
	return fmt.Errorf("%w: got %q, expected %s or %s", ErrNoEngine, name, WhisperCpp, TranscribeCpp)
}

// program is an engine in a folder of its own, a process for each phrase: between two of
// them it takes no memory.
type program struct{ folder, name string }

// findProgram returns a program without a folder when there is none. Every use of it is
// ErrNoEngine.
func findProgram(executable, folderName, name string) program {
	beside := filepath.Dir(executable)
	for _, folder := range []string{
		filepath.Join(beside, folderName), filepath.Join(filepath.Dir(beside), "lib", "pegasus", folderName),
	} {
		if info, err := os.Stat(filepath.Join(folder, name)); err == nil && info.Mode().IsRegular() {
			return program{folder: folder, name: name}
		}
	}
	return program{name: name}
}

// IsInstalled tells whether there is an engine.
//
//	if whisper.IsInstalled() { offerModels() }
func (p program) IsInstalled() bool { return p.folder != "" }

// threads leaves half of the processor to everything else.
func threads() int { return min(8, max(2, runtime.NumCPU()/2)) }

// timeOf measures transcribe with the sample. The first run also reads the model from the
// disk and prepares the graphics card, so a second one counts, unless the computer is so
// slow that this makes no difference.
func (p program) timeOf(transcribe func(sample Phrase) error) (time.Duration, error) {
	sound, err := os.ReadFile(filepath.Join(p.folder, sampleName))
	if err != nil {
		return 0, fmt.Errorf("read the sample to measure with: %w", err)
	}
	taken := time.Duration(0)
	for range 2 {
		start := time.Now()
		if err := transcribe(Phrase{Sound: sound, Length: durationOf(sound), Language: "en"}); err != nil {
			return 0, err
		}
		if taken = time.Since(start); taken > quickRun {
			break
		}
	}
	return taken, nil
}

// engineError is a run of an engine that failed, with what it wrote.
type engineError struct {
	name   string
	reason error
	output string
}

func (e *engineError) Error() string {
	return fmt.Sprintf("run %s: %v: %s", e.name, e.reason, strings.TrimSpace(e.output))
}

func (e *engineError) Unwrap() error { return e.reason }

func (p program) run(ctx context.Context, input []byte, arguments ...string) (string, error) {
	if !p.IsInstalled() {
		return "", ErrNoEngine
	}
	command := exec.CommandContext(ctx, filepath.Join(p.folder, p.name), arguments...)
	command.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	var text, complaints bytes.Buffer
	command.Stdin, command.Stdout, command.Stderr = bytes.NewReader(input), &text, &complaints
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return "", &engineError{name: p.name, reason: err, output: endOf(complaints.String())}
	}
	return text.String(), nil
}

func endOf(output string) string { return output[max(0, len(output)-complaintLimit):] }
