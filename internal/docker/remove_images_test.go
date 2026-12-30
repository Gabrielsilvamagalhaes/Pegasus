package docker_test

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

const (
	oldImage = "sha256:" + webID
	newImage = "sha256:" + jobID
)

// standInDocker has the image oldImage as acme/web:1 and newImage as acme/web:latest, and
// prints what it is asked to remove. busy:1 is in use.
const standInDocker = `docker() {
	case "$1 $2" in
	"image inspect")
		case "$5" in
		acme/web:1 | busy:1 | sha256:*) echo ` + oldImage + ` ;;
		acme/web:latest) echo ` + newImage + ` ;;
		*) echo "Error response from daemon: No such image: $5" >&2; return 1 ;;
		esac ;;
	"rmi busy:1") echo "Error response from daemon: conflict: container 8928 is using it" >&2; return 1 ;;
	rmi*) echo "removed $2" >> "$REMOVED" ;;
	esac
}
`

// ShellDockerServer runs the commands in a real sh, with standInDocker as docker.
type ShellDockerServer struct{ removed string }

func (s ShellDockerServer) Exec(ctx context.Context, command string) (string, error) {
	inner := strings.Replace(command, "sh -c '", "sh -c '"+strings.ReplaceAll(standInDocker, "'", `'\''`), 1)
	run := exec.CommandContext(ctx, "sh", "-c", inner)
	run.Env = append(run.Environ(), "REMOVED="+s.removed)
	output, err := run.Output()
	return string(output), err
}

func TestRemoveImages(t *testing.T) {
	named := func(id, repository, tag string) docker.ImageName {
		return docker.ImageName{ID: id, Repository: repository, Tag: tag}
	}
	cases := map[string]struct {
		images  []docker.ImageName
		removed string
		want    docker.Failure
	}{
		"by its tag":      {[]docker.ImageName{named(oldImage, "acme/web", "1")}, "acme/web:1", docker.Failure{}},
		"without a name":  {[]docker.ImageName{named(oldImage, "<none>", "<none>")}, oldImage, docker.Failure{}},
		"without a tag":   {[]docker.ImageName{named(oldImage, "acme/web", "<none>")}, oldImage, docker.Failure{}},
		"twice the same":  {[]docker.ImageName{named(oldImage, "a", "<none>"), named(oldImage, "b", "<none>")}, oldImage, docker.Failure{}},
		"a tag that went": {[]docker.ImageName{named(oldImage, "acme/web", "latest")}, "", docker.Failure{Kind: docker.ImageChanged}},
		"already gone": {
			[]docker.ImageName{named(oldImage, "acme/web", "0")}, "",
			docker.Failure{Kind: docker.Refused, Message: "No such image: acme/web:0"},
		},
		"goes on after one in use": {
			[]docker.ImageName{named(oldImage, "busy", "1"), named(oldImage, "acme/web", "1")}, "acme/web:1",
			docker.Failure{Kind: docker.Refused, Message: "conflict: container 8928 is using it"},
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			server := ShellDockerServer{removed: t.TempDir() + "/removed"}
			err := docker.RemoveImages(t.Context(), server, test.images)
			var failure *docker.Failure
			if errors.As(err, &failure) != (test.want.Kind != "") || failure != nil && *failure != test.want {
				t.Errorf("RemoveImages() error = %v, want %+v", err, test.want)
			}
			if got := removedNames(t, server.removed); got != test.removed {
				t.Errorf("removed %q, want %q", got, test.removed)
			}
		})
	}
}

func removedNames(t *testing.T, path string) string {
	t.Helper()
	printed, err := exec.CommandContext(t.Context(), "sh", "-c", `cat "$0" 2>/dev/null; true`, path).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimPrefix(strings.TrimSpace(string(printed)), "removed ")
}

func TestOnlyTheNameOfAnImageGetsIntoACommand(t *testing.T) {
	server := serverThatSays("")
	for _, image := range []docker.ImageName{
		{},
		{ID: "web", Repository: "web", Tag: "1"},
		{ID: oldImage, Repository: "--force", Tag: "1"},
		{ID: oldImage, Repository: "web", Tag: "1'; reboot; '"},
		{ID: oldImage + "; reboot", Repository: "<none>", Tag: "<none>"},
	} {
		var failure *docker.Failure
		err := docker.RemoveImages(t.Context(), server, []docker.ImageName{image})
		if !errors.As(err, &failure) || failure.Kind != docker.InvalidImage || server.Asked != "" {
			t.Errorf("RemoveImages(%+v) error = %v, asked %q; want invalid_image and nothing asked", image, err, server.Asked)
		}
	}
}
