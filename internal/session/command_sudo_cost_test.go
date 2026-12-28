package session

import (
	"strings"
	"testing"
)

// endlessLines never leave the line that the user types in. Each part is what a
// program shows again and again after "a" was typed with the echo off.
var endlessLines = map[string]string{
	"carriage return":       "\rba",
	"backspace":             "ba\b\b",
	"to the first column":   "\x1b[1Gba",
	"to the left":           "ba\x1b[2D",
	"the line drawn again":  "\r\x1b[KPassword: a",
	"coloured":              "\r\x1b[1;31mba\x1b[0m",
	"letters of many bytes": "\r\u00fc\u20aca",
	"half a sign":           "\r\xe2\x80",
	"ends of letters":       "\x80",
	"nothing drawn":         "\x1b[1m",
	"a title":               "\x1b]0;ba\x07",
	"an open sequence":      "\x1b[1;1",
	"a sign":                "\r*",
}

// Issue #22: the keys of the user wait while the output of a hostile host is
// filtered. So the work grows with the output alone, and what is kept does not grow.
func TestHidingTheLineOfAPasswordIsCheap(t *testing.T) {
	const most = 8 // bytes touched for each byte of output
	for name, repeated := range endlessLines {
		t.Run(name, func(t *testing.T) {
			filter := sudoFilter{prompt: []byte(promptOfSudo)}
			filter.noteKeys([]byte("a"))
			output := strings.Repeat(repeated, 2*outputChunkSize/len(repeated))
			kept := 0
			for _, char := range []byte(output) {
				filter.readable([]byte{char})
				kept = max(kept, cap(filter.typed.held)+cap(filter.typed.cursor.drawn))
			}
			if kept > 4*maxSecretColumns {
				t.Errorf("keeps %d bytes of %d, want at most %d", kept, len(output), 4*maxSecretColumns)
			}
			if touched := filter.typed.touched; touched > most*len(output) {
				t.Errorf("%d bytes of output touched %d, want at most %d", len(output), touched, most*len(output))
			}
		})
	}
}

// The line after the prompt of sudo itself is hidden without an end too.
func TestTheHiddenLineOfSudoKeepsNothingOfIt(t *testing.T) {
	for name, repeated := range endlessLines {
		filter := sudoFilter{prompt: []byte(promptOfSudo)}
		filter.hide()
		filter.readable([]byte(strings.Repeat(repeated, outputChunkSize/len(repeated))))
		if kept := cap(filter.line.drawn); kept > maxSecretColumns {
			t.Errorf("%s: keeps %d bytes of the line, want at most %d", name, kept, maxSecretColumns)
		}
	}
}

// What is let go of early is what the agent would have got later, and no part of a
// sign goes with it.
func TestALineThatWaitsTooLongIsReadUpToTheFirstSign(t *testing.T) {
	for name, sign := range map[string]string{"star": "*", "bullet": "\u2022", "coloured": "\x1b[31m\u2022"} {
		t.Run(name, func(t *testing.T) {
			for waiting := maxSecretColumns - 9; waiting < maxSecretColumns+9; waiting++ {
				before := strings.Repeat("\rbc", waiting/3) + strings.Repeat("\r", waiting%3)
				want := before + strings.TrimRight(sign, feedbackSigns) + "\n"
				if got := played(t, "<p", before+sign, "<w", "\r"+before+sign+sign, "<\r", "\r\n"); got != want {
					t.Fatalf("readable() = %q after %d bytes, want %q", got, waiting, want)
				}
			}
		})
	}
}
