package systemd_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
)

// FakeSystemdServer answers every command with Output or Err, and keeps what it got.
type FakeSystemdServer struct {
	Output   string
	Err      error
	Commands []string
	Inputs   []string
}

func (f *FakeSystemdServer) Exec(_ context.Context, command string) (string, error) {
	f.Commands = append(f.Commands, command)
	return f.Output, f.Err
}

func (f *FakeSystemdServer) ExecInput(ctx context.Context, command, input string) (string, error) {
	f.Inputs = append(f.Inputs, input)
	return f.Exec(ctx, command)
}

const nginxUnit = `Type=forking
MainPID=812
NRestarts=0
ExecMainStatus=0
Result=success
MemoryCurrent=23068672
Id=nginx.service
Description=A high performance web server
LoadState=loaded
ActiveState=active
SubState=running
FragmentPath=/usr/lib/systemd/system/nginx.service
UnitFileState=enabled
StateChangeTimestamp=Fri 2027-01-01 10:00:00 UTC
CanReload=yes`

const workerUnit = `MainPID=0
NRestarts=5
ExecMainStatus=1
Result=exit-code
MemoryCurrent=18446744073709551615
Id=shop-worker.service
Description=Shop jobs
LoadState=loaded
ActiveState=failed
SubState=failed
FragmentPath=/etc/systemd/system/shop-worker.service
UnitFileState=disabled
StateChangeTimestamp=Fri 2027-01-01 10:56:00 UTC
CanReload=no`

// serverWith prints units as a server does on 2027-01-01 at 11:00 UTC.
func serverWith(units ...string) *FakeSystemdServer {
	return &FakeSystemdServer{Output: strings.Join([]string{
		"", "pegasus-part:version", "systemd 255 (255.4-1ubuntu8)",
		"", "pegasus-part:now", "1798801200",
		"", "pegasus-part:root", "yes",
		"", "pegasus-part:units", strings.Join(units, "\n\n"),
		"", "pegasus-part:processes", "812 nginx",
		"", "pegasus-part:log shop-worker.service", " Error: refused", " pegasus-part:end", " ",
		"", "pegasus-part:end", "",
	}, "\n")}
}

func TestReadOverviewReadsEveryService(t *testing.T) {
	overview, err := systemd.ReadOverview(t.Context(), serverWith(workerUnit, nginxUnit, nginxUnit))
	if err != nil {
		t.Fatalf("ReadOverview() error = %v", err)
	}
	want := systemd.Overview{Version: "255", MayAct: true, Services: []systemd.Service{
		{
			Unit: "nginx.service", Description: "A high performance web server", State: systemd.Running,
			SecondsAgo: 3600, MemoryBytes: 23068672, Process: "nginx", Result: "success", Startup: systemd.StartsWithServer,
			File: "/usr/lib/systemd/system/nginx.service", Origin: systemd.FromPackage, CanReload: true,
		},
		{
			Unit: "shop-worker.service", Description: "Shop jobs", State: systemd.Failed, SecondsAgo: 240, Tries: 5,
			Result: "exit-code", ExitStatus: 1, Startup: systemd.StartsByHand,
			File: "/etc/systemd/system/shop-worker.service", Origin: systemd.CreatedHere,
			// A line of a log that looks like a mark stays a line.
			LastLines: []string{"Error: refused", "pegasus-part:end", ""},
		},
	}}
	if !reflect.DeepEqual(overview, want) {
		t.Errorf("ReadOverview() = %+v, want %+v", overview, want)
	}
}

func TestReadOverviewKnowsEveryState(t *testing.T) {
	for _, each := range []struct {
		active, sub string
		want        systemd.State
	}{
		{"active", "running", systemd.Running},
		{"reloading", "reload", systemd.Running},
		{"active", "exited", systemd.Done},
		{"inactive", "dead", systemd.Stopped},
		{"failed", "failed", systemd.Failed},
		{"activating", "auto-restart", systemd.Retrying},
		{"activating", "auto-restart-queued", systemd.Retrying},
		{"activating", "start", systemd.Working},
		{"deactivating", "stop-sigterm", systemd.Working},
		{"something new", "", systemd.Working},
	} {
		unit := strings.NewReplacer("ActiveState=active", "ActiveState="+each.active, "SubState=running", "SubState="+each.sub).Replace(nginxUnit)
		if got := onlyService(t, unit).State; got != each.want {
			t.Errorf("state of %s/%s = %q, want %q", each.active, each.sub, got, each.want)
		}
	}
}

func onlyService(t *testing.T, unit string) systemd.Service {
	t.Helper()
	overview, err := systemd.ReadOverview(t.Context(), serverWith(unit))
	if err != nil || len(overview.Services) != 1 {
		t.Fatalf("ReadOverview() = %+v, %v; want one service", overview, err)
	}
	return overview.Services[0]
}

func TestReadOverviewKnowsWhereAServiceComesFromAndWhatItHolds(t *testing.T) {
	const etc, lib = "/etc/systemd/system/", "/usr/lib/systemd/system/"
	for _, each := range []struct {
		unit, file string
		origin     systemd.Origin
		risk       systemd.Risk
	}{
		{"storefront.service", etc, systemd.CreatedHere, systemd.NoRisk},
		{"job.service", "/run/systemd/transient/", systemd.CreatedHere, systemd.NoRisk},
		{"snap.lxd.daemon.service", etc, systemd.FromPackage, systemd.NoRisk},
		{"postgresql@16-main.service", lib, systemd.FromPackage, systemd.NoRisk},
		{"ssh.service", lib, systemd.FromPackage, systemd.CutsSSH},
		{"sshd.service", lib, systemd.FromPackage, systemd.CutsSSH},
		{"sshguard.service", lib, systemd.FromPackage, systemd.NoRisk},
		{"NetworkManager.service", lib, systemd.FromPackage, systemd.CutsNetwork},
		{"wg-quick@wg0.service", lib, systemd.FromPackage, systemd.CutsNetwork},
		{"systemd-networkd.service", lib, systemd.PartOfSystem, systemd.CutsNetwork},
		{"systemd-journald.service", lib, systemd.PartOfSystem, systemd.HurtsSystem},
		{"getty@tty1.service", lib, systemd.PartOfSystem, systemd.HurtsSystem},
		{"cloud-thing.service", "/run/systemd/generator.late/", systemd.PartOfSystem, systemd.HurtsSystem},
	} {
		service := onlyService(t, strings.NewReplacer("/usr/lib/systemd/system/nginx.service", each.file+each.unit,
			"Id=nginx.service", "Id="+each.unit).Replace(nginxUnit))
		if service.Origin != each.origin || service.Risk != each.risk {
			t.Errorf("%s in %s = %q, %q; want %q, %q", each.unit, each.file, service.Origin, service.Risk, each.origin, each.risk)
		}
	}
}

func TestReadOverviewReadsWhatSystemdDoesNotKnow(t *testing.T) {
	service := onlyService(t, strings.NewReplacer("=23068672", "=[not set]", "=Fri 2027-01-01 10:00:00 UTC", "=", "=enabled", "=static").Replace(nginxUnit))
	if service.MemoryBytes != 0 || service.SecondsAgo != -1 || service.Startup != systemd.StartsWhenNeeded {
		t.Errorf("service = %+v, want no memory, no time and a start when needed", service)
	}
	late := onlyService(t, strings.Replace(nginxUnit, "10:00:00", "11:00:09", 1))
	if late.SecondsAgo != 0 {
		t.Errorf("SecondsAgo of a clock that is ahead = %d, want 0", late.SecondsAgo)
	}
}

func TestReadOverviewLeavesOutWhatCannotRun(t *testing.T) {
	missing := strings.Replace(nginxUnit, "LoadState=loaded", "LoadState=not-found", 1)
	masked := strings.Replace(nginxUnit, "LoadState=loaded", "LoadState=masked", 1)
	overview, err := systemd.ReadOverview(t.Context(), serverWith(missing, masked))
	if err != nil || overview.Services == nil || len(overview.Services) != 0 {
		t.Errorf("ReadOverview() = %+v, %v; want an empty list", overview, err)
	}
}

func expectKind(t *testing.T, err error, want systemd.FailureKind, message string) {
	t.Helper()
	var failure *systemd.Failure
	if !errors.As(err, &failure) || failure.Kind != want || failure.Message != message {
		t.Errorf("error = %v, want %s with %q", err, want, message)
	}
}

func TestReadOverviewFailures(t *testing.T) {
	cut := serverWith(nginxUnit)
	cut.Output = cut.Output[:strings.Index(cut.Output, "pegasus-part:processes")]
	for _, each := range []struct {
		name, output string
		want         systemd.FailureKind
		message      string
	}{
		{"other init", "\npegasus-part:absent\n", systemd.NotSystemd, ""},
		{"no bus", "\npegasus-part:refused\nFailed to list units: Access denied\n", systemd.Refused, "Failed to list units: Access denied"},
		{"cut", cut.Output, systemd.Unreadable, ""},
		{"no clock", "\npegasus-part:end\n", systemd.Unreadable, ""},
		{"no answer", "welcome\n", systemd.Unreadable, ""},
	} {
		t.Run(each.name, func(t *testing.T) {
			_, err := systemd.ReadOverview(t.Context(), &FakeSystemdServer{Output: each.output})
			expectKind(t, err, each.want, each.message)
		})
	}
	lost := errors.New("connection lost")
	if _, err := systemd.ReadOverview(t.Context(), &FakeSystemdServer{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("ReadOverview() error = %v, want the one of the connection", err)
	}
}

func TestQuestionsSurviveTheQuotesOfTheLoginShell(t *testing.T) {
	server := serverWith()
	_, _ = systemd.ReadOverview(t.Context(), server)
	_ = systemd.Act(t.Context(), server, systemd.Stop, "a.service", "")
	_, _ = systemd.Watch(t.Context(), server, "a.service")
	logs, _ := systemd.LogsCommand("a.service")
	for _, command := range append(server.Commands, logs) {
		script, isScript := strings.CutPrefix(command, "sh -c '")
		if _, arguments, isClosed := strings.Cut(script, "'"); !isScript || !isClosed || strings.Count(arguments, "'")%2 != 0 {
			t.Errorf("command %q is not one quoted script", command)
		}
	}
}
