package dictation

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestEachModelRunsWithItsEngine(t *testing.T) {
	executable, folder := installProgram(t, "transcribe", "phrase-writer", `echo "$1 $2" >"$0.args"; cat`)
	engines := FindEngines(executable)
	model := VoiceModel{Engine: TranscribeCpp, Path: "/nano.gguf"}
	text, err := engines.Transcribe(t.Context(), model, Phrase{Sound: []byte("wave"), Language: "pt"})
	if err != nil || text != "wave" {
		t.Errorf("Transcribe() = %q, %v", text, err)
	}
	if arguments, _ := os.ReadFile(filepath.Join(folder, "phrase-writer.args")); string(arguments) != "/nano.gguf pt\n" {
		t.Errorf("the engine got %q", arguments)
	}
	if taken, err := engines.PhraseTime(t.Context(), model); err != nil || taken <= 0 || taken > time.Minute {
		t.Errorf("PhraseTime() = %s, %v", taken, err)
	}
	if _, err := engines.Transcribe(t.Context(), VoiceModel{Engine: WhisperCpp}, Phrase{}); !errors.Is(err, ErrNoEngine) {
		t.Errorf("Transcribe() without whisper.cpp = %v, want ErrNoEngine", err)
	}
}

func TestTheTraitsTellTheEnginesApart(t *testing.T) {
	executable, _ := installProgram(t, "transcribe", "phrase-writer", "")
	engines := FindEngines(executable)
	whisper, cohere := engines.Traits(WhisperCpp), engines.Traits(TranscribeCpp)
	if whisper.IsInstalled || !cohere.IsInstalled || whisper.IsDraftFinal || !cohere.IsDraftFinal {
		t.Errorf("traits = %+v and %+v", whisper, cohere)
	}
	if !engines.IsSlow(WhisperCpp) || engines.IsSlow(TranscribeCpp) {
		t.Error("without a graphics card only Whisper is slow")
	}
	for _, language := range cohere.Languages {
		if err := language.check(); err != nil {
			t.Errorf("a language of Cohere is refused: %v", err)
		}
	}
}

func TestAnUnknownEngineIsRefused(t *testing.T) {
	engines, model := Engines{}, VoiceModel{Engine: "other"}
	if _, err := engines.Transcribe(t.Context(), model, Phrase{}); !errors.Is(err, ErrNoEngine) {
		t.Errorf("Transcribe() = %v, want ErrNoEngine", err)
	}
	if _, err := engines.PhraseTime(t.Context(), model); !errors.Is(err, ErrNoEngine) {
		t.Errorf("PhraseTime() = %v, want ErrNoEngine", err)
	}
	if engines.IsSlow("other") || engines.Traits("other").IsInstalled {
		t.Error("an engine that is not there is slow or installed")
	}
}
