package dictation

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// installEngine puts a script in place of whisper-cli: see installProgram.
func installEngine(t *testing.T, script string) (executable, folder string) {
	t.Helper()
	return installProgram(t, "whisper", engineName, script)
}

// installProgram puts a script in place of an engine, in the layout of the package, and
// returns the path of its Pegasus and the folder of the engine.
func installProgram(t *testing.T, folderName, name, script string) (executable, folder string) {
	t.Helper()
	root := t.TempDir()
	folder = filepath.Join(root, "lib", "pegasus", folderName)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{name: "#!/bin/sh\n" + script, sampleName: "sample"} {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return filepath.Join(root, "bin", "pegasus"), folder
}

func TestTheEngineGetsThePhraseThroughAPipe(t *testing.T) {
	executable, folder := installEngine(t, `printf '%s\n' "$@" >"$0.args"; cat >"$0.input"; echo "git pull"`)
	whisper := FindWhisper(executable)
	for _, c := range []struct {
		length  time.Duration
		isShort bool
	}{{shortSound, true}, {shortSound + time.Second, false}} {
		text, err := whisper.Transcribe(t.Context(), "/m.bin", Phrase{Sound: []byte("wave"), Length: c.length, Language: "pt", Prompt: "prod-01."})
		if err != nil || text != "git pull\n" {
			t.Fatalf("Transcribe() = %q, %v", text, err)
		}
		input, _ := os.ReadFile(filepath.Join(folder, engineName+".input"))
		arguments, _ := os.ReadFile(filepath.Join(folder, engineName+".args"))
		given := strings.Split(string(arguments), "\n")
		if string(input) != "wave" || !slices.Contains(given, "prod-01.") || !slices.Contains(given, "pt") {
			t.Errorf("the engine got %q with %q", input, given)
		}
		if got := slices.Contains(given, "-ac"); got != c.isShort {
			t.Errorf("%s: short context = %t, want %t", c.length, got, c.isShort)
		}
	}
}

func TestADraftOfABeginningTakesLessContext(t *testing.T) {
	for _, c := range []struct {
		phrase Phrase
		want   string
	}{
		{Phrase{Length: draftSound, IsDraft: true}, draftContext},
		{Phrase{Length: draftSound + time.Second, IsDraft: true}, shortContext},
		{Phrase{Length: draftSound}, shortContext},
		{Phrase{Length: shortSound + time.Second, IsDraft: true}, ""},
	} {
		if got := c.phrase.audioContext(); got != c.want {
			t.Errorf("audioContext() of %+v = %q, want %q", c.phrase, got, c.want)
		}
	}
}

func TestOnlyADraftGetsASingleTry(t *testing.T) {
	executable, _ := installEngine(t, `echo "$@"`)
	for _, isDraft := range []bool{true, false} {
		given, err := FindWhisper(executable).Transcribe(t.Context(), "/m.bin", Phrase{Language: "pt", IsDraft: isDraft})
		if err != nil || slices.Contains(strings.Fields(given), "-nf") != isDraft {
			t.Errorf("draft %t: the engine got %q, %v", isDraft, given, err)
		}
	}
}

func TestAFailedRunTellsWhatTheEngineSaid(t *testing.T) {
	executable, _ := installEngine(t, "echo 'error: bad model' >&2; exit 3")
	_, err := FindWhisper(executable).Transcribe(t.Context(), "/m.bin", Phrase{Language: "pt"})
	if err == nil || !strings.Contains(err.Error(), "bad model") {
		t.Errorf("Transcribe() = %v, want the words of the engine", err)
	}
	if _, err := FindWhisper(executable).PhraseTime(t.Context(), "/m.bin"); err == nil {
		t.Error("PhraseTime() = nil, want an error")
	}
}

func TestACanceledRunIsKilled(t *testing.T) {
	executable, _ := installEngine(t, "exec sleep 60")
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := FindWhisper(executable).Transcribe(ctx, "/m.bin", Phrase{Language: "pt"})
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 10*time.Second {
		t.Errorf("Transcribe() = %v after %s", err, time.Since(start))
	}
}

func TestTheGraphicsCardIsRead(t *testing.T) {
	for output, want := range map[string]bool{
		"ggml_vulkan: Found 1 Vulkan devices:": true,
		"ggml_vulkan: No devices found.":       false,
		"":                                     false,
	} {
		executable, _ := installEngine(t, "echo '"+output+"' >&2; exit 3")
		if got := FindWhisper(executable).HasGraphicsCard(t.Context()); got != want {
			t.Errorf("HasGraphicsCard() with %q = %t, want %t", output, got, want)
		}
		if got := FindWhisper(executable).IsSlow(); got == want {
			t.Errorf("IsSlow() with %q = %t, want %t", output, got, !want)
		}
	}
}

func TestTheSpeedIsMeasuredWithTheSecondRun(t *testing.T) {
	executable, folder := installEngine(t, `echo run >>"$0.runs"`)
	if _, err := FindWhisper(executable).PhraseTime(t.Context(), "/m.bin"); err != nil {
		t.Fatalf("PhraseTime() = %v", err)
	}
	if runs, _ := os.ReadFile(filepath.Join(folder, engineName+".runs")); strings.Count(string(runs), "run") != 2 {
		t.Errorf("the engine ran %d times, want 2", strings.Count(string(runs), "run"))
	}
}

func TestABuildWithoutTheEngineSaysSo(t *testing.T) {
	whisper := FindWhisper(filepath.Join(t.TempDir(), "bin", "pegasus"))
	if whisper.IsInstalled() || whisper.HasGraphicsCard(t.Context()) {
		t.Error("an engine that is not there is installed")
	}
	if _, err := whisper.Transcribe(t.Context(), "/m.bin", Phrase{}); !errors.Is(err, ErrNoEngine) {
		t.Errorf("Transcribe() = %v, want ErrNoEngine", err)
	}
}
