package dictation

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestTheFirstRecorderThatIsInstalledRecords(t *testing.T) {
	programs := t.TempDir()
	t.Setenv("PATH", programs)
	if _, err := (SystemMicrophone{}).Listen(t.Context()); !errors.Is(err, ErrNoRecorder) {
		t.Errorf("Listen() without a recorder = %v, want ErrNoRecorder", err)
	}
	for _, recorder := range []string{"arecord", "parec"} {
		script := "#!/bin/sh\nprintf " + recorder + "\nexec /bin/sleep 60\n"
		if err := os.WriteFile(filepath.Join(programs, recorder), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		sound, err := SystemMicrophone{}.Listen(t.Context())
		if err != nil {
			t.Fatalf("Listen() = %v", err)
		}
		heard := make([]byte, len(recorder))
		if _, err := io.ReadFull(sound, heard); err != nil || string(heard) != recorder {
			t.Errorf("heard %q, %v; want %q", heard, err, recorder)
		}
		if err := sound.Close(); err != nil {
			t.Errorf("Close() = %v", err)
		}
	}
}
