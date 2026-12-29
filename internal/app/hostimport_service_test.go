package app

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sshconfig"
)

// FakeSSHConfig offers Found, or fails with Err.
type FakeSSHConfig struct {
	Found []sshconfig.Entry
	Err   error
}

func (f FakeSSHConfig) Path() string { return "/home/ana/.ssh/config" }

func (f FakeSSHConfig) Entries(context.Context) ([]sshconfig.Entry, error) { return f.Found, f.Err }

// FakeImportedHosts keeps hosts in memory, or fails with Err.
type FakeImportedHosts struct {
	Saved []host.Host
	Err   error
}

func (f *FakeImportedHosts) List(context.Context) ([]host.Host, error) { return f.Saved, f.Err }

func (f *FakeImportedHosts) Import(_ context.Context, found []host.Import) ([]host.Host, error) {
	if f.Err != nil {
		return nil, f.Err
	}
	for _, imported := range found {
		f.Saved = append(f.Saved, host.Host{ID: host.ID(imported.Name), Details: imported.Details})
	}
	return f.Saved, nil
}

func TestImportableHostsSayWhatStandsInTheirWay(t *testing.T) {
	config := FakeSSHConfig{Found: []sshconfig.Entry{
		{Alias: "web", Address: "10.0.0.1", Port: 22, User: "ana", IdentityFile: "~/.ssh/web"},
		{Alias: "db", Address: "10.0.0.2", Port: 22, User: "ana", Proxy: "bastion"},
		{Alias: "broken", Address: "10.0.0.3", Port: 0, User: "ana"},
		{Alias: "relative", Address: "10.0.0.4", Port: 22, User: "ana", IdentityFile: "id_rsa"},
	}}
	saved := &FakeImportedHosts{Saved: []host.Host{
		{ID: "a", Details: host.Details{Name: "production", Address: "10.0.0.1", Port: 22, User: "ana"}},
	}}
	importable, err := NewHostImportService(config, saved).ListImportableHosts(t.Context())
	if err != nil || importable.Path != config.Path() || len(importable.Hosts) != 4 {
		t.Fatalf("ListImportableHosts() = %+v, %v, want four hosts", importable, err)
	}
	web, db := importable.Hosts[0], importable.Hosts[1]
	key := host.Authentication{Method: host.KeyAuth, KeyPath: "~/.ssh/web"}
	if web.SavedAs != "production" || web.Problem != nil || web.Authentication != key {
		t.Errorf("web = %+v, want it saved as production, with its key", web)
	}
	if db.SavedAs != "" || db.Proxy != "bastion" || db.Problem != nil || db.Authentication.Method != host.PasswordAuth {
		t.Errorf("db = %+v, want it behind bastion, with a password", db)
	}
	for i, code := range map[int]ErrorCode{2: "hosts.invalid_port", 3: "keyauth.path_relative"} {
		if problem := importable.Hosts[i].Problem; problem == nil || problem.Code != code {
			t.Errorf("problem of %s = %v, want %s", importable.Hosts[i].Name, problem, code)
		}
	}
}

func TestImportHostsSavesWhatWasPicked(t *testing.T) {
	hosts := &FakeImportedHosts{}
	picked := importOf(sshconfig.Entry{Alias: "web", Address: "10.0.0.1", Port: 22, User: "ana"})
	saved, err := NewHostImportService(FakeSSHConfig{}, hosts).ImportHosts(t.Context(), []host.Import{picked})
	if err != nil || len(saved) != 1 || saved[0].Name != "web" {
		t.Errorf("ImportHosts() = %+v, %v, want web", saved, err)
	}
}

func TestImportFailuresAreCoded(t *testing.T) {
	broken := errors.New("disk full")
	none := fmt.Errorf("%w: here", sshconfig.ErrNoConfig)
	list := func(service *HostImportService) error {
		_, err := service.ListImportableHosts(t.Context())
		return err
	}
	_, importErr := NewHostImportService(FakeSSHConfig{}, &FakeImportedHosts{Err: broken}).ImportHosts(t.Context(), nil)
	cases := map[ErrorCode]error{
		"hostimport.no_config":  list(NewHostImportService(FakeSSHConfig{Err: none}, &FakeImportedHosts{})),
		"hostimport.unreadable": list(NewHostImportService(FakeSSHConfig{Err: broken}, &FakeImportedHosts{})),
		"hosts.storage":         importErr,
	}
	for code, err := range cases {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != code {
			t.Errorf("error = %v, want code %s", err, code)
		}
	}
}
