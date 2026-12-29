package host_test

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

func withKey(name, address string) host.Import {
	details := host.Details{Name: name, Address: address, Port: 22, User: "deploy", Tags: []host.Tag{}}
	return host.Import{Details: details, Authentication: host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/" + name}}
}

func TestImportSavesHostsWithTheirKeys(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	db := withKey("db", "10.0.0.2")
	db.Authentication = host.Authentication{Method: host.PasswordAuth}
	saved, err := repository.Import(t.Context(), []host.Import{withKey("web", " 10.0.0.1 "), db})
	if err != nil || len(saved) != 2 || saved[0].Address != "10.0.0.1" {
		t.Fatalf("Import() = %+v, %v, want both, trimmed", saved, err)
	}
	if listed := list(t, repository); !reflect.DeepEqual(listed, []host.Host{saved[1], saved[0]}) {
		t.Errorf("List() = %+v, want what Import() returned", listed)
	}
	for i, want := range []host.Authentication{{Method: host.KeyAuth, KeyPath: "~/.ssh/web"}, {Method: host.PasswordAuth}} {
		if got, err := repository.Authentication(t.Context(), saved[i].ID); err != nil || got != want {
			t.Errorf("Authentication(%s) = %+v, %v, want %+v", saved[i].Name, got, err, want)
		}
	}
}

func TestImportSavesNothingWhenOneHostIsInvalid(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	relative := withKey("db", "10.0.0.2")
	relative.Authentication.KeyPath = "id_rsa"
	cases := map[error]host.Import{
		host.ErrInvalidHost: withKey("db", "root@10.0.0.2"), host.ErrInvalidAuthentication: relative,
	}
	for want, invalid := range cases {
		if _, err := repository.Import(t.Context(), []host.Import{withKey("web", "10.0.0.1"), invalid}); !errors.Is(err, want) {
			t.Errorf("Import() error = %v, want %v", err, want)
		}
	}
	if listed := list(t, repository); len(listed) != 0 {
		t.Errorf("List() = %+v, want nothing saved", listed)
	}
}

func TestSameLogin(t *testing.T) {
	saved := host.Details{Name: "web", Address: "web.example.com", Port: 22, User: "deploy"}
	cases := map[string]struct {
		other host.Details
		want  bool
	}{
		"other name and case": {host.Details{Name: "x", Address: "WEB.example.com", Port: 22, User: "deploy"}, true},
		"other address":       {host.Details{Address: "db.example.com", Port: 22, User: "deploy"}, false},
		"other port":          {host.Details{Address: "web.example.com", Port: 2222, User: "deploy"}, false},
		"other user":          {host.Details{Address: "web.example.com", Port: 22, User: "root"}, false},
	}
	for name, test := range cases {
		if got := saved.SameLogin(test.other); got != test.want {
			t.Errorf("%s: SameLogin() = %t, want %t", name, got, test.want)
		}
	}
}
