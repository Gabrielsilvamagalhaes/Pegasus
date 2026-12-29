package sessiontest_test

import (
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
)

func TestAdvanceToAlarmEndsTheShortestWaitOnly(t *testing.T) {
	clock := &sessiontest.FakeCommandClock{}
	started := clock.Now()
	long, short := clock.After(time.Minute), clock.After(15*time.Second)
	clock.AdvanceToAlarm()
	if passed := clock.Now().Sub(started); passed != 15*time.Second || len(short) != 1 || len(long) != 0 {
		t.Errorf("%s passed, with %d short and %d long waits over; want 15s and the short one", passed, len(short), len(long))
	}
	clock.AdvanceToAlarm()
	if passed := clock.Now().Sub(started); passed != time.Minute || len(long) != 1 {
		t.Errorf("%s passed, with %d long waits over; want 1m0s and the long one", passed, len(long))
	}
}

func TestAdvanceToAlarmStandsStillWithoutAWait(t *testing.T) {
	clock := &sessiontest.FakeCommandClock{}
	started := clock.Now()
	clock.AdvanceToAlarm()
	if passed := clock.Now().Sub(started); passed != 0 {
		t.Errorf("%s passed, want none", passed)
	}
}
