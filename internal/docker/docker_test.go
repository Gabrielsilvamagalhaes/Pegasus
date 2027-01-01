package docker_test

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

// said is what one command prints and its exit code.
type said struct {
	output string
	exit   int
}

// FakeDockerServer answers the commands of one question in order and keeps the question.
type FakeDockerServer struct {
	Answers []said
	Err     error
	Asked   string
}

func (f *FakeDockerServer) Exec(_ context.Context, command string) (string, error) {
	f.Asked = command
	var output strings.Builder
	for _, answer := range f.Answers {
		output.WriteString(answer.output + "\npegasus-exit:" + strconv.Itoa(answer.exit) + "\n")
	}
	return output.String(), f.Err
}

func serverThatSays(outputs ...string) *FakeDockerServer {
	server := &FakeDockerServer{}
	for _, output := range outputs {
		server.Answers = append(server.Answers, said{output: output})
	}
	return server
}

func expect[T any](t *testing.T, got T, err error, want T) {
	t.Helper()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, %v; want %+v", got, err, want)
	}
}

const (
	webID = "dff66859a8aa880a5b7ad419fb4a85b164896be1a73f6650cca9515b0cf574bc"
	jobID = "8348af32ce57e3736bf04fc3dbee6df94592a45196b64cd152d2543f7a676502"

	webRow = `["` + webID + `","web","acme/web:1","running","Up 6 days","127.0.0.1:8080->80/tcp, 0.0.0.0:443->443/tcp, ` +
		`[::]:443->443/tcp, 9000/tcp","shop_default","shop_up,/srv/shop","shop","/srv/shop"]`
	jobRow = `["` + jobID + `","job","acme/job:1@sha256:ab","exited","Exited (0) 3 hours ago","","bridge,shop_default","shop_up","",""]`
)

func TestReadOverview(t *testing.T) {
	server := serverThatSays("29.10.2", "v2.32.4", "WARNING: old config\n"+webRow+"\n"+jobRow)
	overview, err := docker.ReadOverview(context.Background(), server)
	expect(t, overview, err, docker.Overview{Engine: "29.10.2", Compose: "2.32.4", Containers: []docker.Container{
		{
			ID: jobID, Name: "job", Image: "acme/job:1", Condition: docker.Stopped, Status: "Exited (0) 3 hours ago",
			Ports: []string{}, Published: []docker.PublishedPort{}, Networks: []string{"bridge", "shop_default"}, Volumes: []string{"shop_up"},
		},
		{
			ID: webID, Name: "web", Image: "acme/web:1", Condition: docker.Running, IsUp: true, Status: "Up 6 days",
			Ports: []string{"127.0.0.1:8080 → 80/tcp", "443 → 443/tcp"}, Networks: []string{"shop_default"},
			Published: []docker.PublishedPort{
				{Text: "127.0.0.1:8080 → 80/tcp", Address: "127.0.0.1", Port: 8080}, {Text: "443 → 443/tcp", Address: "127.0.0.1", Port: 443},
			},
			Volumes: []string{"shop_up", "/srv/shop"}, Project: "shop", Folder: "/srv/shop",
		},
	}})
	if strings.Contains(server.Asked, "sudo") {
		t.Errorf("asked %q, want no sudo", server.Asked)
	}
}

func TestReadOverviewWithoutCompose(t *testing.T) {
	server := &FakeDockerServer{Answers: []said{{"29.10.2", 0}, {"docker: 'compose' is not a docker command.", 1}, {"", 0}}}
	overview, err := docker.ReadOverview(context.Background(), server)
	expect(t, overview, err, docker.Overview{Engine: "29.10.2", Containers: []docker.Container{}})
}

func TestConditionOfAContainer(t *testing.T) {
	cases := map[[2]string]docker.Condition{
		{"running", "Up 2 days"}:                       docker.Running,
		{"running", "Up 2 days (healthy)"}:             docker.Running,
		{"running", "Up 2 days (unhealthy)"}:           docker.Failing,
		{"paused", "Up 2 days (Paused)"}:               docker.Running,
		{"restarting", "Restarting (1) 4 seconds ago"}: docker.Failing,
		{"dead", "Dead"}:                               docker.Failing,
		{"created", "Created"}:                         docker.Stopped,
		{"exited", "Exited (137) 2 minutes ago"}:       docker.Stopped,
		{"removing", "Removal In Progress"}:            docker.Stopped,
	}
	for state, want := range cases {
		row := `["` + webID + `","web","i","` + state[0] + `","` + state[1] + `","","","","",""]`
		overview, err := docker.ReadOverview(context.Background(), serverThatSays("29", "2", row))
		if err != nil || overview.Containers[0].Condition != want {
			t.Errorf("%q = %+v, %v; want %q", state, overview.Containers, err, want)
		}
	}
}

func TestReadImages(t *testing.T) {
	images, err := docker.ReadImages(context.Background(), serverThatSays(
		`["sha256:a","acme/web","1","212MB"]`+"\n"+`["sha256:b","redis","7","41MB"]`,
		"sha256:a\nsha256:a", `["Images","1.18GB"]`+"\n"+`["Containers","2kB"]`))
	expect(t, images, err, docker.Images{Size: "1.18GB", Images: []docker.Image{
		{ID: "sha256:a", Repository: "acme/web", Tag: "1", Size: "212MB", UsedBy: 2},
		{ID: "sha256:b", Repository: "redis", Tag: "7", Size: "41MB"},
	}})
	slow := &FakeDockerServer{Answers: []said{{"", 0}, {"", 0}, {"", 124}}}
	images, err = docker.ReadImages(context.Background(), slow)
	expect(t, images, err, docker.Images{Images: []docker.Image{}})
}

func TestReadVolumes(t *testing.T) {
	volumes, err := docker.ReadVolumes(context.Background(), &FakeDockerServer{Answers: []said{
		{`["old","local","/v/old",""]` + "\n" + `["shop_up","local","/v/up","shop"]` + "\n" + `["nfs","acme","","" ]`, 0},
		{webRow + "\n" + jobRow, 0},
		// One volume went between the commands, and the others are still printed.
		{`["old","2026-11-08T10:00:00Z"]` + "\n" + `["shop_up","2026-03-12T09:30:00+02:00"]` + "\nError response from daemon: no such volume", 1},
		{`["old","1.229GB"]` + "\n\n" + `["shop_up","0B"]` + "\n" + `["nfs","N/A"]`, 0},
	}})
	expect(t, volumes, err, []docker.Volume{
		{Name: "old", Driver: "local", Folder: "/v/old", Created: "2026-11-08T10:00:00Z", Size: 1229000000, UsedBy: []string{}},
		{
			Name: "shop_up", Driver: "local", Folder: "/v/up", Project: "shop", Created: "2026-03-12T09:30:00+02:00",
			UsedBy: []string{"job", "web"},
		},
		{Name: "nfs", Driver: "acme", Size: -1, UsedBy: []string{}},
	})
}

func TestReadVolumesWhenTheSizesTakeTooLong(t *testing.T) {
	volumes, err := docker.ReadVolumes(context.Background(), &FakeDockerServer{Answers: []said{
		{`["old","local","/v/old",""]`, 0}, {"", 0}, {"", 1}, {"", 124},
	}})
	expect(t, volumes, err, []docker.Volume{{Name: "old", Driver: "local", Folder: "/v/old", Size: -1, UsedBy: []string{}}})
}

func TestReadNetworks(t *testing.T) {
	networks, err := docker.ReadNetworks(context.Background(), serverThatSays(
		`["bridge","bridge","172.17.0.0/16,"]`+"\n"+`["shop_default","bridge","172.18.0.0/16,fd00::/64,"]`+"\n"+
			`["host","host",""]`, webRow+"\n"+jobRow))
	expect(t, networks, err, []docker.Network{
		{Name: "shop_default", Driver: "bridge", Subnets: []string{"172.18.0.0/16", "fd00::/64"}, UsedBy: 2},
		{Name: "bridge", Driver: "bridge", Subnets: []string{"172.17.0.0/16"}, IsBuiltIn: true, UsedBy: 1},
		{Name: "host", Driver: "host", Subnets: []string{}, IsBuiltIn: true},
	})
}

func TestReadSwarmOfAManager(t *testing.T) {
	swarm, err := docker.ReadSwarm(context.Background(), serverThatSays(
		`{"LocalNodeState":"active","ControlAvailable":true}`,
		`["n1","web-1","Ready","Active","Leader"]`+"\n"+`["n2","edge","Down","Drain",""]`, `["n1","10.0.4.12"]`,
		`["checkout","acme/c:1","replicated","1/2 (max 1 per node)","*:443->8443/tcp"]`+"\n"+`["agent","acme/a:1","global","2/2",""]`))
	expect(t, swarm, err, docker.Swarm{
		Role: docker.Manager, Managers: []string{},
		Nodes: []docker.Node{
			{Name: "web-1", Address: "10.0.4.12", State: "Ready", Availability: "Active", ManagerStatus: "Leader"},
			{Name: "edge", State: "Down", Availability: "Drain"},
		},
		Services: []docker.SwarmService{
			{Name: "checkout", Image: "acme/c:1", Running: "1", Wanted: "2", Ports: []string{"443 → 8443/tcp"}},
			{Name: "agent", Image: "acme/a:1", IsGlobal: true, Running: "2", Wanted: "2", Ports: []string{}},
		},
	})
}

func TestReadSwarmOfAnotherServer(t *testing.T) {
	refused := said{"Error response from daemon: This node is not a swarm manager.", 1}
	cases := map[string]docker.Swarm{
		`{"LocalNodeState":"inactive"}`: {Role: docker.NoSwarm, Managers: []string{}},
		`{"LocalNodeState":"active","RemoteManagers":[{"Addr":"10.0.4.13:2377"},{"Addr":"10.0.4.12:2377"}]}`: {
			Role: docker.Worker, Managers: []string{"10.0.4.12", "10.0.4.13"},
		},
	}
	for info, want := range cases {
		want.Nodes, want.Services = []docker.Node{}, []docker.SwarmService{}
		server := &FakeDockerServer{Answers: []said{{info, 0}, refused, refused, refused}}
		swarm, err := docker.ReadSwarm(context.Background(), server)
		expect(t, swarm, err, want)
	}
}

func TestWhyDockerCannotBeUsed(t *testing.T) {
	cases := map[string]struct {
		said said
		want docker.Failure
	}{
		"no command": {said{"sh: 1: docker: not found", 127}, docker.Failure{Kind: docker.NotFound}},
		"no permission": {
			said{"permission denied while trying to connect to the docker API at unix:///var/run/docker.sock", 1},
			docker.Failure{Kind: docker.NoPermission},
		},
		"no permission, older": {
			said{"Got permission denied while trying to connect to the Docker daemon socket at unix:///var/run/docker.sock: Get …", 1},
			docker.Failure{Kind: docker.NoPermission},
		},
		"not running": {
			said{"failed to connect to the docker API at unix:///var/run/docker.sock; check if the path is correct", 1},
			docker.Failure{Kind: docker.NotRunning},
		},
		"not running, older": {
			said{"Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?", 1},
			docker.Failure{Kind: docker.NotRunning},
		},
		"another reason": {
			said{"warning\nError response from daemon: port 6379 is already in use\nError: failed to start", 1},
			docker.Failure{Kind: docker.Refused, Message: "port 6379 is already in use"},
		},
		"a reason of the command": {said{"unknown flag: --x\nSee help", 125}, docker.Failure{Kind: docker.Refused, Message: "unknown flag: --x"}},
	}
	for name, test := range cases {
		server := &FakeDockerServer{Answers: []said{test.said}}
		err := docker.Act(context.Background(), server, docker.Start, []string{webID})
		var failure *docker.Failure
		if !errors.As(err, &failure) || *failure != test.want {
			t.Errorf("%s: Act() error = %v, want %+v", name, err, test.want)
		}
	}
}

func TestOutputThatWasCutIsNoAnswer(t *testing.T) {
	var failure *docker.Failure
	_, err := docker.ReadOverview(context.Background(), serverThatSays("29", "2"))
	if !errors.As(err, &failure) || failure.FailureCode() != "docker.unreadable" {
		t.Errorf("ReadOverview() without the last answer error = %v, want unreadable", err)
	}
	_, err = docker.ReadOverview(context.Background(), serverThatSays("29", "2", `["a"]`))
	if !errors.As(err, &failure) || failure.Kind != docker.Unreadable {
		t.Errorf("ReadOverview() of another shape error = %v, want unreadable", err)
	}
	lost := errors.New("connection lost")
	if _, err := docker.ReadSwarm(context.Background(), &FakeDockerServer{Err: lost}); !errors.Is(err, lost) {
		t.Errorf("ReadSwarm() error = %v, want the one of the connection", err)
	}
}

func TestOnlyAnIDGetsIntoACommand(t *testing.T) {
	server := serverThatSays("")
	if err := docker.Act(context.Background(), server, docker.Stop, []string{webID, jobID}); err != nil {
		t.Fatalf("Act() error = %v", err)
	}
	if want := "docker stop " + webID + " " + jobID; !strings.Contains(server.Asked, want) {
		t.Errorf("asked %q, want %q in it", server.Asked, want)
	}
	server.Asked = ""
	for _, ids := range [][]string{nil, {"web"}, {webID, "$(reboot)"}, {"-f"}} {
		var failure *docker.Failure
		if err := docker.Act(context.Background(), server, docker.Stop, ids); !errors.As(err, &failure) || failure.Kind != docker.InvalidID {
			t.Errorf("Act(%q) error = %v, want invalid_id", ids, err)
		}
	}
	if err := docker.Act(context.Background(), server, "kill", []string{webID}); err == nil || server.Asked != "" {
		t.Errorf("Act() of an unknown action = %v, asked %q; want nothing asked", err, server.Asked)
	}
}

func TestProgramCommands(t *testing.T) {
	shell, err := docker.ShellCommand(webID)
	if err != nil || !strings.HasSuffix(shell, "exec docker exec -it "+webID+" sh'") {
		t.Errorf("ShellCommand() = %q, %v", shell, err)
	}
	logs, err := docker.LogsCommand(webID)
	if err != nil || !strings.HasSuffix(logs, "exec docker logs --follow --tail 200 "+webID+"'") {
		t.Errorf("LogsCommand() = %q, %v", logs, err)
	}
	if _, err := docker.ShellCommand("web; reboot"); err == nil {
		t.Error("ShellCommand() of a name error = nil, want an error")
	}
}
