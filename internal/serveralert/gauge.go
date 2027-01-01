package serveralert

import (
	"math"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
)

// A short peak of CPU or memory is normal work: only one that lasts is an alert.
const lastingPeak = 5 * time.Minute

// readingJitter is how much less than lastingPeak counts as that long. A server does not
// answer as fast each time, and the minute between two readings is never exact.
const readingJitter = 15 * time.Second

// quietGap is how far below its limit, in points, a value has to get before the user is
// told of it again. One that stays around the limit would tell them all day.
const quietGap = 5

// Alert is something of a server that is above its limit now.
//
//	show(alert.Name, alert.MountedOn, alert.Percent, alert.Limit)
type Alert struct {
	Server Server `json:"server"`
	// Name is the one of the saved host, or what its tabs say.
	Name   string `json:"name"`
	Metric Metric `json:"metric"`
	// MountedOn is the place of the filesystem, for Storage only. The server wrote it.
	MountedOn string `json:"mountedOn"`
	Percent   int    `json:"percent"`
	Limit     int    `json:"limit"`
	// Free is in bytes, for Storage only.
	Free int64 `json:"free"`
	// Since is when it got above the limit, in milliseconds since 1970.
	Since int64 `json:"since"`
}

// gauged is one value that can have an alert.
type gauged struct {
	metric    Metric
	mountedOn string
}

// state is what is known of one value.
type state struct {
	share float64
	free  int64
	// limit is the one that share was compared with.
	limit Limit
	// aboveSince is zero while the value is not above its limit.
	aboveSince time.Time
	// isTold is set from the alert the user heard of until the value is well below the limit.
	isTold bool
}

// gauge follows one server. It is pure: the time and the readings come in.
type gauge struct {
	before *monitoring.CPU
	// readAt is when before was read, and lastAt when anything was.
	readAt time.Time
	lastAt time.Time
	values map[gauged]*state
}

func newGauge() *gauge { return &gauge{values: map[gauged]*state{}} }

// take adds a reading.
func (g *gauge) take(reading monitoring.Reading, limits Limits, at time.Time) {
	g.takeCPU(reading.CPU, limits.CPU, at)
	if memory := reading.Memory; memory.Total > 0 {
		share := percentOf(memory.Total-memory.Available, memory.Total)
		g.valueOf(gauged{metric: Memory}).set(share, limits.Memory, at)
	}
	// Without an answer about storage, what was known of it stays.
	if reading.StorageFailure == "" {
		g.takeStorage(reading.Filesystems, limits.Storage, at)
	}
	g.lastAt = at
}

// takeCPU needs two readings: the share is the average of the time between them, so a
// peak started with the earlier one.
func (g *gauge) takeCPU(cpu monitoring.CPU, limit Limit, at time.Time) {
	before, from := g.before, g.readAt
	g.before, g.readAt = &cpu, at
	if before == nil || cpu.Total == before.Total {
		return
	}
	value := g.valueOf(gauged{metric: CPU})
	if cpu.Total < before.Total || cpu.Busy < before.Busy {
		// The server started over in between.
		value.aboveSince = time.Time{}
		return
	}
	value.set(percentOf(cpu.Busy-before.Busy, cpu.Total-before.Total), limit, from)
}

// takeStorage forgets a filesystem that is not mounted any more.
func (g *gauge) takeStorage(filesystems []monitoring.Filesystem, limit Limit, at time.Time) {
	seen := map[gauged]bool{}
	for _, filesystem := range filesystems {
		key := gauged{metric: Storage, mountedOn: filesystem.MountedOn}
		seen[key] = true
		value := g.valueOf(key)
		value.free = filesystem.Free
		// As df counts it: rounded up, and without what is kept for root.
		value.set(math.Ceil(percentOf(filesystem.Used, filesystem.Used+filesystem.Free)), limit, at)
	}
	for key := range g.values {
		if key.metric == Storage && !seen[key] {
			delete(g.values, key)
		}
	}
}

func (g *gauge) valueOf(key gauged) *state {
	value := g.values[key]
	if value == nil {
		value = &state{}
		g.values[key] = value
	}
	return value
}

// relimit looks at the last values with other limits. The user who changes one sees what
// comes of it, and needs no notice of it.
func (g *gauge) relimit(limits Limits) {
	for key, value := range g.values {
		value.set(value.share, limitOf(limits, key.metric), g.lastAt)
		if g.isAlert(key, value) {
			value.isTold = true
		}
	}
}

// pause is for a server that is not connected any more. What the user was told stays, so
// that a connection that comes and goes tells it once.
func (g *gauge) pause() {
	g.before = nil
	for _, value := range g.values {
		value.aboveSince = time.Time{}
	}
}

// alerts returns what is above its limit, and of that what the user was not told of yet.
// It counts as told then.
func (g *gauge) alerts(limits Limits) (all, untold []Alert) {
	for key, value := range g.values {
		if !g.isAlert(key, value) {
			continue
		}
		alert := Alert{
			Metric: key.metric, MountedOn: key.mountedOn, Percent: int(math.Round(value.share)),
			Limit: limitOf(limits, key.metric).Percent, Free: value.free, Since: value.aboveSince.UnixMilli(),
		}
		all = append(all, alert)
		if !value.isTold {
			untold = append(untold, alert)
		}
		value.isTold = true
	}
	return all, untold
}

func (g *gauge) isAlert(key gauged, value *state) bool {
	if value.aboveSince.IsZero() {
		return false
	}
	return key.metric == Storage || g.lastAt.Sub(value.aboveSince) >= lastingPeak-readingJitter
}

// set notes a share in percent, which the value has had since from.
func (s *state) set(share float64, limit Limit, from time.Time) {
	hasOtherLimit := s.limit != limit
	s.share, s.limit = share, limit
	if !limit.isPassedBy(share) {
		s.aboveSince = time.Time{}
	} else if s.aboveSince.IsZero() {
		s.aboveSince = from
	}
	// Half of it for a limit so low that nothing gets 5 points below. What was told of
	// another limit counts no more, once the value is not above the new one.
	quiet := max(float64(limit.Percent-quietGap), float64(limit.Percent)/2)
	if share <= quiet || (hasOtherLimit && s.aboveSince.IsZero()) {
		s.isTold = false
	}
}

func limitOf(limits Limits, metric Metric) Limit {
	switch metric {
	case CPU:
		return limits.CPU
	case Memory:
		return limits.Memory
	default:
		return limits.Storage
	}
}

func percentOf(part, whole int64) float64 {
	if whole <= 0 {
		return 0
	}
	return float64(part) / float64(whole) * 100
}
