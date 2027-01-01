package termscreen

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func drawnOn(t *testing.T, columns, rows int, output string) *Screen {
	t.Helper()
	screen := New(columns, rows)
	t.Cleanup(screen.Close)
	if err := screen.Write([]byte(output)); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	return screen
}

func look(t *testing.T, screen *Screen) Picture {
	t.Helper()
	picture, err := screen.Look()
	if err != nil {
		t.Fatalf("Look() error = %v", err)
	}
	return picture
}

func pictured(t *testing.T, output string) Picture {
	t.Helper()
	return look(t, drawnOn(t, 20, 6, output))
}

func recorded(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// The recordings are of the real programs in a terminal of 100 by 30, and the texts are what
// xterm.js, which draws the terminals of the app, makes of them.
func TestRealProgramsReadAsTheAppDrawsThem(t *testing.T) {
	for name, want := range map[string]struct {
		marked      string
		isAlternate bool
	}{
		"htop": {"[Main]\n[I/O]\nPID USER       PRI  NI  VIRT   RES   SHR S  CPU%▽MEM%   TIME+  Command\n" +
			"1 root        20   1 35812 11480  8092 S   0.0  0.1  0:00.01 python3 cap.py fx/htop.raw cd /tm", true},
		"top": {"PID USER      PR  NI    VIRT    RES    SHR S  %CPU  %MEM     TIME+ COMMAND", false},
		"vim": {"listen 80;\nshop.conf                                                                         2,1            All", true},
	} {
		t.Run(name, func(t *testing.T) {
			screen := drawnOn(t, 100, 30, recorded(t, name+".raw"))
			picture := look(t, screen)
			if got, want := picture.Text(), strings.TrimRight(recorded(t, name+".txt"), "\n"); got != want {
				t.Errorf("Text() =\n%s\nwant\n%s", got, want)
			}
			if got := strings.Join(picture.Marked(), "\n"); got != want.marked {
				t.Errorf("Marked() =\n%s\nwant\n%s", got, want.marked)
			}
			if screen.IsAlternate() != want.isAlternate || screen.HasScrolled() {
				t.Errorf("IsAlternate() = %t, HasScrolled() = %t", screen.IsAlternate(), screen.HasScrolled())
			}
		})
	}
}

func TestAScreenTellsALogFromAProgram(t *testing.T) {
	if !drawnOn(t, 10, 2, "a\r\nb\r\nc").HasScrolled() {
		t.Error("HasScrolled() = false after three lines on two rows")
	}
	if drawnOn(t, 10, 2, "\x1b[?1049ha\r\nb\r\nc").HasScrolled() {
		t.Error("HasScrolled() = true on the screen of a program")
	}
	if drawnOn(t, 10, 2, "\x1b[?1049hx\x1b[?1049l").IsAlternate() {
		t.Error("IsAlternate() = true after the program left")
	}
}

func TestASequenceMayComeInPieces(t *testing.T) {
	screen := drawnOn(t, 20, 6, "")
	for _, char := range []byte("\x1b[3;5Hação") {
		if err := screen.Write([]byte{char}); err != nil {
			t.Fatal(err)
		}
	}
	if got := look(t, screen).RowText(3); got != "    ação" {
		t.Errorf("RowText(3) = %q", got)
	}
}

func TestQuestionsToTheTerminalHoldNothingUp(t *testing.T) {
	if got := pictured(t, strings.Repeat("\x1b[6n\x1b[c", 500)+"done").Text(); got != "done" {
		t.Errorf("Text() = %q", got)
	}
}

func TestPicturesAreLeftOut(t *testing.T) {
	screen := drawnOn(t, 20, 6, "\x1b_Ga=T,f=24,s=1,v=1;AAAA\x1b\\\x1bPq#0;2;0;0;0#0~~\x1b\\x")
	if images := screen.emulator.Images(); len(images) != 0 {
		t.Errorf("%d images were kept", len(images))
	}
}

func TestAResizeFollowsTheWindow(t *testing.T) {
	screen := drawnOn(t, 20, 6, "\x1b[?1049h")
	if err := screen.Resize(30, 8); err != nil {
		t.Fatal(err)
	}
	if err := screen.Write([]byte("\x1b[8;25Hlast")); err != nil {
		t.Fatal(err)
	}
	picture := look(t, screen)
	if picture.Columns != 30 || picture.Rows != 8 || !strings.HasSuffix(picture.RowText(8), "last") {
		t.Errorf("the picture is %d by %d, its last row %q", picture.Columns, picture.Rows, picture.RowText(8))
	}
	if odd := look(t, drawnOn(t, 0, -1, "x")); odd.Columns != 1 || odd.Rows != 1 {
		t.Errorf("a screen without a size is %d by %d, want 1 by 1", odd.Columns, odd.Rows)
	}
}

func TestOutputThatCannotBeDrawnBreaksOnlyTheScreen(t *testing.T) {
	screen := drawnOn(t, 20, 6, "x")
	screen.emulator.RegisterCsiHandler('Z', func(ansi.Params) bool { panic("no such place") })
	if err := screen.Write([]byte("\x1b[Z")); !errors.Is(err, ErrBroken) {
		t.Errorf("Write() error = %v, want ErrBroken", err)
	}
	if _, err := screen.Look(); !errors.Is(err, ErrBroken) {
		t.Errorf("Look() error = %v, want ErrBroken", err)
	}
}

// A server prints what it likes, and none of it may end the app.
func FuzzOutputBreaksNothing(f *testing.F) {
	for _, name := range []string{"htop.raw", "top.raw", "vim.raw"} {
		content, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(content)
	}
	f.Add([]byte("\x1b[2147483647;2147483647H\x1b[999999999@\x1b[65535X\x1b[?1049h\x1b[5;2r\x1b[99999L"))
	f.Fuzz(func(t *testing.T, output []byte) {
		screen := New(40, 12)
		defer screen.Close()
		if err := screen.Write(output); err != nil {
			t.Fatal(err)
		}
		if picture, err := screen.Look(); err == nil {
			_, _, _ = picture.Text(), picture.Focus(), picture.Spans()
		}
	})
}
