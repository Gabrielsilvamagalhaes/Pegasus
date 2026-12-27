package app

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh/sshtest"
)

// FakeHostRepository keeps hosts in memory and fails with Err.
type FakeHostRepository struct {
	Err   error
	Saved []host.Host
}

func (f *FakeHostRepository) List(context.Context) ([]host.Host, error) { return f.Saved, f.Err }

func (f *FakeHostRepository) Create(_ context.Context, details host.Details) (host.Host, error) {
	created := host.Host{ID: "fake-host", Details: details}
	if f.Err == nil {
		f.Saved = append(f.Saved, created)
	}
	return created, f.Err
}

func (f *FakeHostRepository) Update(_ context.Context, id host.ID, details host.Details) (host.Host, error) {
	updated := host.Host{ID: id, Details: details}
	if f.Err == nil {
		f.Saved = []host.Host{updated}
	}
	return updated, f.Err
}

func (f *FakeHostRepository) Delete(context.Context, host.ID) error {
	if f.Err == nil {
		f.Saved = nil
	}
	return f.Err
}

func TestHostServiceDrivesTheRepository(t *testing.T) {
	repository := &FakeHostRepository{}
	service := NewHostService(repository)
	ctx := context.Background()
	created, err := service.CreateHost(ctx, host.Details{Name: "a"})
	if err != nil || created.ID != "fake-host" {
		t.Fatalf("CreateHost() = %+v, %v", created, err)
	}
	if _, err := service.UpdateHost(ctx, created.ID, host.Details{Name: "b"}); err != nil {
		t.Fatalf("UpdateHost() error = %v", err)
	}
	if saved, err := service.ListHosts(ctx); err != nil || len(saved) != 1 || saved[0].Name != "b" {
		t.Errorf("ListHosts() = %+v, %v", saved, err)
	}
	if err := service.DeleteHost(ctx, created.ID); err != nil || len(repository.Saved) != 0 {
		t.Errorf("DeleteHost() = %v, saved = %+v", err, repository.Saved)
	}
}

func hostCallErrors(service *HostService) []error {
	ctx := context.Background()
	_, listErr := service.ListHosts(ctx)
	_, createErr := service.CreateHost(ctx, host.Details{})
	_, updateErr := service.UpdateHost(ctx, "x", host.Details{})
	return []error{listErr, createErr, updateErr, service.DeleteHost(ctx, "x")}
}

func TestHostServiceCodesEveryFailure(t *testing.T) {
	for _, err := range hostCallErrors(NewHostService(&FakeHostRepository{Err: errors.New("disk full")})) {
		var coded *CodedError
		if !errors.As(err, &coded) || coded.Code != codeHostStorage {
			t.Errorf("error = %v, want code %s", err, codeHostStorage)
		}
	}
}

func TestHostServiceKeepsTheCodeOfInvalidInput(t *testing.T) {
	invalid := host.Details{Name: "a", Address: "203.0.113.7", Port: 70000, User: "u"}.Validate()
	service := NewHostService(&FakeHostRepository{Err: invalid})
	_, err := service.CreateHost(context.Background(), host.Details{})
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != "hosts.invalid_port" || coded.Params["value"] != "70000" {
		t.Errorf("CreateHost() error = %#v, want hosts.invalid_port with 70000", err)
	}
}

// The seam of issue #4: a saved host and a typed password open a session.
func TestSavedHostOpensASession(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "pegasus.db"), host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	saved, err := NewHostService(host.NewRepository(database)).CreateHost(context.Background(),
		host.Details{Name: "web-1", Address: "203.0.113.7", Port: 2222, User: "deploy"})
	if err != nil {
		t.Fatalf("CreateHost() error = %v", err)
	}
	dialer := &sshtest.FakeSSHDialer{Connection: &sshtest.FakeConnection{Shell: sshtest.NewFakeShell()}}
	sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
	t.Cleanup(sessions.CloseAll)
	terminal := NewTerminalService(sessions, newTerminalRelay(newFakeTerminalEvents()))
	_, err = terminal.OpenWithPassword(context.Background(), PasswordLogin{
		Address: saved.Address, Port: saved.Port, User: saved.User, Password: ssh.Password("typed"),
	})
	if err != nil || len(dialer.Credentials) != 1 || dialer.Credentials[0] != ssh.Password("typed") {
		t.Errorf("OpenWithPassword() = %v after %d dials, want one with the typed password", err, len(dialer.Credentials))
	}
}
