package serveralert_test

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
)

// FakeServer is a server with one disk, in use up to DiskPercent. It fails with Err.
type FakeServer struct {
	mutex sync.Mutex
	disk  int
	said  string
	err   error
	reads int
}

func (f *FakeServer) Exec(context.Context, string) (string, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.reads++
	if f.said != "" || f.err != nil {
		return f.said, f.err
	}
	return fmt.Sprintf("pegasus-section:system\nLinux 6.1 x86_64\npegasus-section:ticks\ncpu 1 0 0 3\ncpu0 1 0 0 3\n"+
		"pegasus-section:memory\nMemTotal: 8 kB\nMemAvailable: 8 kB\npegasus-section:storage\n"+
		"Filesystem Type 1024-blocks Used Available Capacity Mounted on\n/dev/sda1 ext4 100 %d %d 1%% /srv\n", f.disk, 100-f.disk), nil
}

func (f *FakeServer) change(apply func(*FakeServer)) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	apply(f)
}

func (f *FakeServer) readCount() int {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return f.reads
}

// FakeFleet holds the servers that are connected.
type FakeFleet struct {
	mutex     sync.Mutex
	connected []serveralert.ConnectedServer
}

func (f *FakeFleet) ConnectedServers() []serveralert.ConnectedServer {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return slices.Clone(f.connected)
}

func (f *FakeFleet) set(connected ...serveralert.ConnectedServer) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.connected = connected
}

// watchRoom is a watcher over one server, and what it told.
type watchRoom struct {
	server  *FakeServer
	fleet   *FakeFleet
	book    *serveralert.LimitBook
	watcher *serveralert.Watcher
	// told holds the places of each call with news.
	told []string
}

func (r *watchRoom) connect() {
	r.fleet.set(serveralert.ConnectedServer{Server: web, Name: "web-1", Connection: r.server})
	r.look()
}

func (r *watchRoom) look() {
	r.watcher.NoteConnections()
	synctest.Wait()
}

// expect wants that many alerts, and only the first of them told of.
func (r *watchRoom) expect(t *testing.T, alerts int) {
	t.Helper()
	if got := len(r.watcher.Alerts()); got != alerts || len(r.told) != 1 {
		t.Errorf("%d alerts and %d told, want %d and 1", got, len(r.told), alerts)
	}
}

// inWatchRoom runs test with a clock that the test moves by sleeping.
func inWatchRoom(t *testing.T, test func(t *testing.T, room *watchRoom)) {
	t.Helper()
	book := serveralert.NewLimitBook(t.Context(), openAlerts(t, filepath.Join(t.TempDir(), "a.db")))
	synctest.Test(t, func(t *testing.T) {
		room := &watchRoom{server: &FakeServer{disk: 93}, fleet: &FakeFleet{}, book: book}
		room.watcher = serveralert.NewWatcher(room.fleet, book, time.Now)
		room.watcher.OnChanged(func(untold []serveralert.Alert) {
			for _, alert := range untold {
				room.told = append(room.told, alert.Name+" "+alert.MountedOn)
			}
		})
		room.watcher.Start()
		defer room.watcher.Close()
		test(t, room)
	})
}

func TestANewServerIsReadAtOnceAndThenEveryMinute(t *testing.T) {
	inWatchRoom(t, func(t *testing.T, room *watchRoom) {
		room.connect()
		room.expect(t, 1)
		if room.told[0] != "web-1 /srv" {
			t.Errorf("told %q, want the name of the server and the disk", room.told[0])
		}
		room.look()
		if reads := room.server.readCount(); reads != 1 {
			t.Errorf("%d readings, want another connection to cost none", reads)
		}
		room.server.change(func(f *FakeServer) { f.disk = 50 })
		time.Sleep(time.Minute)
		synctest.Wait()
		room.expect(t, 0)
	})
}

func TestAServerThatIsGoneHasNoAlertAndTellsNothingTwice(t *testing.T) {
	inWatchRoom(t, func(t *testing.T, room *watchRoom) {
		room.connect()
		room.fleet.set()
		room.look()
		room.expect(t, 0)
		room.connect()
		room.expect(t, 1)
	})
}

func TestAReadingThatFailsChangesNothing(t *testing.T) {
	inWatchRoom(t, func(t *testing.T, room *watchRoom) {
		room.connect()
		room.server.change(func(f *FakeServer) { f.err = context.DeadlineExceeded })
		time.Sleep(time.Minute)
		synctest.Wait()
		room.expect(t, 1)
	})
}

func TestAServerWithoutLinuxIsNotAskedAgain(t *testing.T) {
	inWatchRoom(t, func(t *testing.T, room *watchRoom) {
		room.server.said = "pegasus-section:system\nDarwin 24 arm64\n"
		room.connect()
		time.Sleep(3 * time.Minute)
		synctest.Wait()
		if reads := room.server.readCount(); reads != 1 {
			t.Errorf("%d readings, want 1", reads)
		}
	})
}

func TestChangedLimitsCountAtOnce(t *testing.T) {
	inWatchRoom(t, func(t *testing.T, room *watchRoom) {
		room.connect()
		if err := room.book.SetOwn(t.Context(), web, storageLimit(95)); err != nil {
			t.Fatal(err)
		}
		room.watcher.NoteLimits()
		room.expect(t, 0)
	})
}
