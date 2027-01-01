package serveralert

import (
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
)

// look is one reading, a number of minutes after the first.
type look struct {
	minute int
	// cpu is how busy the minutes since the last look were, in percent.
	cpu, memory, disk int64
	// shows and tells are the alerts after it, and those the user hears of.
	shows, tells int
}

// takeLook turns shares into what a server counts.
func takeLook(g *gauge, ticks *monitoring.CPU, one look, limits Limits) (all, untold []Alert) {
	ticks.Busy += one.cpu * 10
	ticks.Total += 1000
	g.take(monitoring.Reading{
		CPU: *ticks, Memory: monitoring.Memory{Total: 100, Available: 100 - one.memory},
		Filesystems: []monitoring.Filesystem{{MountedOn: "/", Used: one.disk, Free: 100 - one.disk}},
	}, limits, time.UnixMilli(0).Add(time.Duration(one.minute)*time.Minute))
	return g.alerts(limits)
}

func TestGauge(t *testing.T) {
	cases := map[string][]look{
		"a disk counts at once, and above the limit only": {
			{minute: 0, disk: 90}, {minute: 1, disk: 91, shows: 1, tells: 1}, {minute: 2, disk: 92, shows: 1},
		},
		"a disk around the limit tells once": {
			{minute: 0, disk: 91, shows: 1, tells: 1}, {minute: 1, disk: 90}, {minute: 2, disk: 91, shows: 1},
			{minute: 3, disk: 86}, {minute: 4, disk: 91, shows: 1},
			{minute: 5, disk: 85}, {minute: 6, disk: 91, shows: 1, tells: 1},
		},
		"memory has to stay above for 5 minutes": {
			{minute: 0, memory: 95}, {minute: 4, memory: 95}, {minute: 5, memory: 95, shows: 1, tells: 1}, {minute: 6, memory: 80},
		},
		"a break starts the 5 minutes again": {
			{minute: 0, memory: 95}, {minute: 4, memory: 50}, {minute: 5, memory: 95}, {minute: 9, memory: 95},
			{minute: 10, memory: 95, shows: 1, tells: 1},
		},
		"a look at the CPU counts from the look before": {
			{minute: 0, cpu: 99}, {minute: 1, cpu: 95}, {minute: 4, cpu: 95}, {minute: 5, cpu: 95, shows: 1, tells: 1}, {minute: 6, cpu: 20},
		},
	}
	for name, looks := range cases {
		t.Run(name, func(t *testing.T) {
			g, ticks := newGauge(), &monitoring.CPU{}
			for _, one := range looks {
				all, untold := takeLook(g, ticks, one, DefaultLimits())
				if len(all) != one.shows || len(untold) != one.tells {
					t.Errorf("minute %d: %d alerts and %d news, want %d and %d", one.minute, len(all), len(untold), one.shows, one.tells)
				}
			}
		})
	}
}

func TestAnAlertSaysWhatAndSinceWhen(t *testing.T) {
	g := newGauge()
	takeLook(g, &monitoring.CPU{}, look{minute: 1, disk: 93}, DefaultLimits())
	all, _ := takeLook(g, &monitoring.CPU{}, look{minute: 2, disk: 94}, DefaultLimits())
	want := Alert{Metric: Storage, MountedOn: "/", Percent: 94, Limit: 90, Free: 6, Since: time.Minute.Milliseconds()}
	if len(all) != 1 || all[0] != want {
		t.Errorf("alerts() = %+v, want %+v", all, want)
	}
}

func TestOtherLimitsCountAtOnceAndTellNothing(t *testing.T) {
	g, limits := newGauge(), DefaultLimits()
	takeLook(g, &monitoring.CPU{}, look{disk: 80}, limits)
	limits.Storage.Percent = 70
	g.relimit(limits)
	if all, untold := g.alerts(limits); len(all) != 1 || len(untold) != 0 {
		t.Errorf("below the value: %d alerts and %d news, want 1 and 0", len(all), len(untold))
	}
	limits.Storage.Percent = 82
	g.relimit(limits)
	if all, _ := g.alerts(limits); len(all) != 0 {
		t.Errorf("above the value: %d alerts, want none", len(all))
	}
	if _, untold := takeLook(g, &monitoring.CPU{}, look{minute: 1, disk: 83}, limits); len(untold) != 1 {
		t.Error("passing the new limit told nothing")
	}
	limits.Storage.IsOn = false
	g.relimit(limits)
	if all, _ := g.alerts(limits); len(all) != 0 {
		t.Errorf("a limit that is off leaves %d alerts", len(all))
	}
}

func TestAServerThatStartedOverHasNoPeak(t *testing.T) {
	g := newGauge()
	for minute := range 5 {
		takeLook(g, &monitoring.CPU{Busy: int64(minute) * 1000, Total: int64(minute) * 1000}, look{minute: minute, cpu: 100}, DefaultLimits())
	}
	all, _ := takeLook(g, &monitoring.CPU{}, look{minute: 5, cpu: 100}, DefaultLimits())
	if len(all) != 0 {
		t.Errorf("alerts() = %+v, want none after a restart", all)
	}
}

func TestStorageThatCannotBeReadStaysAndAnUnmountedDiskGoes(t *testing.T) {
	g, limits := newGauge(), DefaultLimits()
	takeLook(g, &monitoring.CPU{}, look{disk: 95}, limits)
	g.take(monitoring.Reading{StorageFailure: "df: not found"}, limits, time.UnixMilli(1))
	if all, _ := g.alerts(limits); len(all) != 1 {
		t.Errorf("%d alerts after a failure, want the one before", len(all))
	}
	g.take(monitoring.Reading{Filesystems: []monitoring.Filesystem{{MountedOn: "/srv", Used: 1, Free: 9}}}, limits, time.UnixMilli(2))
	if all, _ := g.alerts(limits); len(all) != 0 {
		t.Errorf("%d alerts after the disk was unmounted, want none", len(all))
	}
}

func TestALastLookThatComesALittleEarlyStillEndsTheFiveMinutes(t *testing.T) {
	g, start := newGauge(), time.UnixMilli(0)
	full := monitoring.Reading{Memory: monitoring.Memory{Total: 100, Available: 5}}
	g.take(full, DefaultLimits(), start)
	g.take(full, DefaultLimits(), start.Add(lastingPeak-time.Second))
	if all, _ := g.alerts(DefaultLimits()); len(all) != 1 {
		t.Errorf("%d alerts after 5 minutes less a second, want 1", len(all))
	}
}
