package serveralert

import (
	"cmp"
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/monitoring"
)

const (
	checkPause = time.Minute
	// readLimit is for one server. The others are read at the same time.
	readLimit = 15 * time.Second
)

// ConnectedServer is a server with a live session.
//
//	serveralert.ConnectedServer{Server: server, Name: "web-1", Connection: tunnel}
type ConnectedServer struct {
	Server Server
	// Name is what the alerts of the server call it.
	Name string
	// Connection runs the commands that read it.
	Connection monitoring.Server
}

// Fleet knows which servers are connected, each once.
//
//	for _, connected := range fleet.ConnectedServers() { read(connected.Connection) }
type Fleet interface {
	ConnectedServers() []ConnectedServer
}

// watched is a server and what is known of it.
type watched struct {
	name  string
	gauge *gauge
	// isConnected is false for one that is only remembered.
	isConnected bool
	// isUnreadable is set for a server without Linux, until it is connected again.
	isUnreadable bool
}

// Watcher reads every connected server once a minute and compares it with its limits. It
// reads a new one at once. It is safe for concurrent use.
//
//	watcher := serveralert.NewWatcher(fleet, book, time.Now)
//	watcher.OnChanged(func(untold []serveralert.Alert) { show(watcher.Alerts()) })
//	watcher.Start()
//	defer watcher.Close()
type Watcher struct {
	fleet  Fleet
	limits *LimitBook
	now    func() time.Time
	// onChanged is set before Start.
	onChanged func(untold []Alert)

	mutex   sync.Mutex
	servers map[Server]*watched
	alerts  []Alert

	wake    chan struct{}
	ctx     context.Context
	cancel  context.CancelFunc
	running sync.WaitGroup
}

// NewWatcher returns a watcher that waits for Start.
//
//	watcher := serveralert.NewWatcher(fleet, book, time.Now)
func NewWatcher(fleet Fleet, limits *LimitBook, now func() time.Time) *Watcher {
	ctx, cancel := context.WithCancel(context.Background())
	return &Watcher{
		fleet: fleet, limits: limits, now: now, onChanged: func([]Alert) {},
		servers: map[Server]*watched{}, alerts: []Alert{},
		wake: make(chan struct{}, 1), ctx: ctx, cancel: cancel,
	}
}

// OnChanged has listener told when Alerts changed, with those the user was not told of
// before. Call it before Start.
//
//	watcher.OnChanged(func(untold []serveralert.Alert) { tell(untold) })
func (w *Watcher) OnChanged(listener func(untold []Alert)) { w.onChanged = listener }

// Start reads the servers until Close.
//
//	watcher.Start()
func (w *Watcher) Start() { w.running.Go(w.run) }

// Close waits for what is being read, which it cancels.
//
//	defer watcher.Close()
func (w *Watcher) Close() {
	w.cancel()
	w.running.Wait()
}

// NoteConnections has the watcher look at which servers are connected now. It does not block.
//
//	registry.OnEnded(watcher.NoteConnections)
func (w *Watcher) NoteConnections() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Alerts returns what is above its limit, by the name of the server.
//
//	count := len(watcher.Alerts())
func (w *Watcher) Alerts() []Alert {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return slices.Clone(w.alerts)
}

// NoteLimits compares the last readings with limits that changed.
//
//	watcher.NoteLimits()
func (w *Watcher) NoteLimits() {
	w.mutex.Lock()
	for server, known := range w.servers {
		if !known.isConnected {
			continue
		}
		known.gauge.relimit(w.limits.LimitsOf(server).Limits)
	}
	w.mutex.Unlock()
	w.settle()
}

func (w *Watcher) run() {
	ticker := time.NewTicker(checkPause)
	defer ticker.Stop()
	for {
		// After a change of the connections, only servers that came are read.
		onlyNew := true
		select {
		case <-w.ctx.Done():
			return
		case <-w.wake:
		case <-ticker.C:
			onlyNew = false
		}
		w.check(onlyNew)
	}
}

func (w *Watcher) check(onlyNew bool) {
	due := w.follow(w.fleet.ConnectedServers(), onlyNew)
	// What a server that left had is gone at once, and waits for no other server.
	w.settle()
	var reading sync.WaitGroup
	for _, connected := range due {
		reading.Go(func() { w.read(connected) })
	}
	reading.Wait()
	w.settle()
}

// follow notes who is connected and returns whom to read.
func (w *Watcher) follow(connected []ConnectedServer, onlyNew bool) (due []ConnectedServer) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	live := map[Server]bool{}
	for _, one := range connected {
		live[one.Server] = true
		known := w.watchedOf(one.Server)
		isNew := !known.isConnected
		known.name, known.isConnected = one.Name, true
		if isNew || (!onlyNew && !known.isUnreadable) {
			due = append(due, one)
		}
	}
	for server, known := range w.servers {
		if !live[server] && known.isConnected {
			known.isConnected, known.isUnreadable = false, false
			known.gauge.pause()
		}
	}
	return due
}

// watchedOf returns what is known of a server, nothing at first.
func (w *Watcher) watchedOf(server Server) *watched {
	known := w.servers[server]
	if known == nil {
		known = &watched{gauge: newGauge()}
		w.servers[server] = known
	}
	return known
}

// read keeps what was known when a reading fails: a slow answer makes no disk emptier.
func (w *Watcher) read(connected ConnectedServer) {
	ctx, cancel := context.WithTimeout(w.ctx, readLimit)
	defer cancel()
	reading, err := monitoring.Read(ctx, connected.Connection)
	w.mutex.Lock()
	defer w.mutex.Unlock()
	known := w.servers[connected.Server]
	if err == nil {
		known.gauge.take(reading, w.limits.LimitsOf(connected.Server).Limits, w.now())
		return
	}
	var failure *monitoring.Failure
	known.isUnreadable = errors.As(err, &failure) && failure.Kind == monitoring.NotLinux
	slog.Debug("server_alert_reading_failed", "error", err.Error())
}

// settle tells the listener when the alerts are not what they were.
func (w *Watcher) settle() {
	w.mutex.Lock()
	all, untold := w.collect()
	hasChanged := !slices.Equal(all, w.alerts)
	w.alerts = all
	w.mutex.Unlock()
	if hasChanged {
		w.onChanged(untold)
	}
}

func (w *Watcher) collect() (all, untold []Alert) {
	all = []Alert{}
	for server, known := range w.servers {
		if !known.isConnected {
			continue
		}
		some, news := known.gauge.alerts(w.limits.LimitsOf(server).Limits)
		all = append(all, named(some, server, known.name)...)
		untold = append(untold, named(news, server, known.name)...)
	}
	slices.SortFunc(all, compareAlerts)
	slices.SortFunc(untold, compareAlerts)
	return all, untold
}

func named(alerts []Alert, server Server, name string) []Alert {
	for index := range alerts {
		alerts[index].Server, alerts[index].Name = server, name
	}
	return alerts
}

func compareAlerts(a, b Alert) int {
	return cmp.Or(
		cmp.Compare(a.Name, b.Name), cmp.Compare(a.Server.String(), b.Server.String()),
		cmp.Compare(a.Metric, b.Metric), cmp.Compare(a.MountedOn, b.MountedOn),
	)
}
