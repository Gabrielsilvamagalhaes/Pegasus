package docker_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/docker"
)

func TestRemoveVolumes(t *testing.T) {
	server := serverThatSays("shop_mysql\n" + webID)
	if err := docker.RemoveVolumes(t.Context(), server, []string{"shop_mysql", webID}); err != nil {
		t.Errorf("RemoveVolumes() error = %v", err)
	}
	if want := "docker volume rm shop_mysql " + webID + ";"; !strings.Contains(server.Asked, want) {
		t.Errorf("asked %q, want %q", server.Asked, want)
	}
}

func TestRemoveVolumesSaysWhyOneStays(t *testing.T) {
	server := &FakeDockerServer{Answers: []said{
		{"shop_mysql\nError response from daemon: remove data: volume is in use - [8928]", 1},
	}}
	err := docker.RemoveVolumes(t.Context(), server, []string{"data", "shop_mysql"})
	want := docker.Failure{Kind: docker.Refused, Message: "remove data: volume is in use - [8928]"}
	var failure *docker.Failure
	if !errors.As(err, &failure) || *failure != want {
		t.Errorf("RemoveVolumes() error = %v, want %+v", err, want)
	}
}

func TestOnlyTheNameOfAVolumeGetsIntoACommand(t *testing.T) {
	for _, name := range []string{"", "--force", "a b", "a;reboot", "a'", "$HOME", "/srv/app", "a\nb"} {
		server := serverThatSays("")
		var failure *docker.Failure
		err := docker.RemoveVolumes(t.Context(), server, []string{"good", name})
		if !errors.As(err, &failure) || failure.Kind != docker.InvalidVolume || server.Asked != "" {
			t.Errorf("RemoveVolumes(%q) error = %v, asked %q; want invalid_volume and nothing asked", name, err, server.Asked)
		}
	}
	if err := docker.RemoveVolumes(t.Context(), serverThatSays(""), nil); err == nil {
		t.Error("RemoveVolumes(nil) error = nil, want invalid_volume")
	}
}
