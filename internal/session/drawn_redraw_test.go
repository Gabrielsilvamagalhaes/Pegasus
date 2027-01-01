package session

import (
	"testing"
	"time"
)

func TestAProgramThatDrawsByItselfIsLive(t *testing.T) {
	const ms = time.Millisecond
	for name, tc := range map[string]struct {
		// typed and drawn are when that happened, and asked when somebody wants to know.
		typed, drawn []time.Duration
		asked        time.Duration
		want         bool
		isLog        bool
	}{
		"every second and a half": {nil, []time.Duration{0, 1500 * ms, 3000 * ms}, 3100 * ms, true, false},
		"once so far":             {nil, []time.Duration{0, 1500 * ms}, 1600 * ms, false, false},
		"only answers":            {[]time.Duration{1000 * ms, 3000 * ms}, []time.Duration{0, 1100 * ms, 3100 * ms}, 3200 * ms, false, false},
		"one drawing in pieces":   {nil, []time.Duration{0, 100 * ms, 200 * ms, 1300 * ms, 1400 * ms}, 1500 * ms, false, false},
		"long ago":                {nil, []time.Duration{0, 1500 * ms, 3000 * ms}, 40 * time.Second, false, false},
		"lines before a dialog":   {nil, []time.Duration{0, 1500 * ms, 3000 * ms}, 3100 * ms, false, true},
	} {
		start, watch := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), redrawWatch{}
		watch.noteKeys(start)
		for _, drawn := range tc.drawn {
			for _, typed := range tc.typed {
				if typed < drawn {
					watch.noteKeys(start.Add(typed))
				}
			}
			watch.noteOutput(start.Add(drawn), !tc.isLog && drawn > 0)
		}
		if got := watch.isLive(start.Add(tc.asked)); got != tc.want {
			t.Errorf("%s: isLive() = %t, want %t", name, got, tc.want)
		}
	}
}

func TestHowLongAProgramMayTakeToAnswerAKey(t *testing.T) {
	start := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	watch := redrawWatch{}
	watch.noteKeys(start)
	if got := watch.untilAnswered(start); got != answerTime {
		t.Errorf("untilAnswered() = %s without an answer, want %s", got, answerTime)
	}
	drawn := start.Add(200 * time.Millisecond)
	watch.noteOutput(drawn, true)
	if got := watch.untilAnswered(drawn); got != stillPeriod {
		t.Errorf("untilAnswered() = %s right after one, want %s", got, stillPeriod)
	}
	late := start.Add(stillPatience)
	watch.noteOutput(late, true)
	if got := watch.untilAnswered(late); got > 0 {
		t.Errorf("untilAnswered() = %s for a program without a pause, want none", got)
	}
}
