package session

import (
	"errors"
	"testing"
	"time"
)

func TestTheProgramChoosesTheFormOfTheArrows(t *testing.T) {
	for name, tc := range map[string]struct {
		output []string
		want   bool
	}{
		"never":               {[]string{"text \x1b[?2004h"}, false},
		"on":                  {[]string{"\x1b[?1h\x1b="}, true},
		"on and off":          {[]string{"\x1b[?1h", "\x1b[?1l"}, false},
		"off and on at once":  {[]string{"\x1b[?1l\x1b[?1h"}, true},
		"in two chunks":       {[]string{"\x1b[?", "1h"}, true},
		"among others":        {[]string{"\x1b[?25;1;7h"}, true},
		"others alone":        {[]string{"\x1b[?1049h\x1b[?12;25h"}, false},
		"after a reset":       {[]string{"\x1b[?1h", "\x1bc"}, false},
		"long before the end": {[]string{"\x1b[?1h", "0123456789012345678901234567890123456789"}, true},
	} {
		watch := inputWatch{}
		for _, chunk := range tc.output {
			watch.note([]byte(chunk))
		}
		if watch.hasCursorKeys != tc.want {
			t.Errorf("%s: hasCursorKeys = %t, want %t", name, watch.hasCursorKeys, tc.want)
		}
	}
}

func TestOutputIsToldOnce(t *testing.T) {
	watch := inputWatch{}
	first := watch.next()
	watch.note(nil)
	if isClosed(first) || watch.revision != 0 {
		t.Error("nothing was shown, and yet it is told")
	}
	watch.note([]byte("a"))
	if !isClosed(first) || watch.revision != 1 || isClosed(watch.next()) {
		t.Error("the output is not told, or told for ever")
	}
}

func TestInterruptsAreTwoSecondsApart(t *testing.T) {
	watch, start := inputWatch{}, time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		after time.Duration
		want  error
	}{{0, nil}, {time.Second, ErrInterruptedJustNow}, {2*time.Second - 1, ErrInterruptedJustNow}, {2 * time.Second, nil}, {3 * time.Second, ErrInterruptedJustNow}} {
		if err := watch.takeInterrupt(start.Add(tc.after)); !errors.Is(err, tc.want) {
			t.Errorf("after %s: takeInterrupt() error = %v, want %v", tc.after, err, tc.want)
		}
	}
}
