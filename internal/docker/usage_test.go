package docker_test

import (
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

const (
	mib = 1 << 20
	gib = 1 << 30
)

func usageRow(id, cpu, memory string) string { return `["` + id + `","` + cpu + `","` + memory + `"]` }

func TestReadUsage(t *testing.T) {
	// What docker 29.10 printed for a server with 4 cores and 15.71 GiB.
	usage, err := docker.ReadUsage(t.Context(), serverThatSays(
		"WARNING: No swap limit support\n"+`["4","16868573184","true"]`,
		usageRow(webID, "101.44%", "41.84MiB / 64MiB")+"\n"+usageRow(jobID, "0.00%", "1.5GiB / 15.71GiB")))
	expect(t, usage, err, docker.Usage{
		Cores: 4, Memory: 16868573184, CountsMemory: true,
		Containers: []docker.ContainerUsage{
			{ID: webID, CPU: 0.2536, Memory: 43872419, Limit: 64 * mib},
			{ID: jobID, Memory: 3 * gib / 2},
		},
	})
}

func TestReadUsageOfAServerThatCountsNoMemory(t *testing.T) {
	usage, err := docker.ReadUsage(t.Context(), serverThatSays(
		`["4","16868573184","false"]`, usageRow(webID, "40.00%", "0B / 0B")))
	expect(t, usage, err, docker.Usage{
		Cores: 4, Memory: 16868573184, Containers: []docker.ContainerUsage{{ID: webID, CPU: 0.1}},
	})
}

// docker stats prints such a row for a container that ends while it measures.
func TestReadUsageLeavesOutAContainerThatEnded(t *testing.T) {
	usage, err := docker.ReadUsage(t.Context(), serverThatSays(`["4","16868573184","true"]`,
		usageRow(webID, "--", "-- / --")+"\n"+usageRow(jobID, "0.00%", "0B / 0B")))
	expect(t, usage, err, docker.Usage{
		Cores: 4, Memory: 16868573184, CountsMemory: true, Containers: []docker.ContainerUsage{},
	})
}

func TestReadUsageFailures(t *testing.T) {
	cases := map[string]struct {
		info, stats said
		want        docker.FailureKind
	}{
		"no permission": {
			said{"permission denied while trying to connect to the docker API at unix:///var/run/docker.sock", 1}, said{"", 1},
			docker.NoPermission,
		},
		"stats refused": {said{`["4","1","true"]`, 0}, said{"context deadline exceeded", 1}, docker.Refused},
		"no cores":      {said{`["0","1","true"]`, 0}, said{}, docker.Unreadable},
		"no info":       {said{}, said{}, docker.Unreadable},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := docker.ReadUsage(t.Context(), &FakeDockerServer{Answers: []said{test.info, test.stats}})
			var failure *docker.Failure
			if !errors.As(err, &failure) || failure.Kind != test.want {
				t.Errorf("ReadUsage() error = %v, want %q", err, test.want)
			}
		})
	}
}
