package forward_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/forward"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openStores(t *testing.T) (*host.Repository, *forward.Repository, host.ID) {
	t.Helper()
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), host.Migrations(), forward.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	hosts := host.NewRepository(database)
	web, err := hosts.Create(t.Context(), host.Details{Name: "web", Address: "web", Port: 22, User: "me"})
	if err != nil {
		t.Fatal(err)
	}
	return hosts, forward.NewRepository(database), web.ID
}

func db() forward.Details {
	return forward.Details{Label: "db", LocalPort: 15432, RemoteHost: "127.0.0.1", RemotePort: 5432}
}

func TestForwardsAreSavedChangedAndRemoved(t *testing.T) {
	_, forwards, hostID := openStores(t)
	ctx := context.Background()
	typed := db()
	typed.Label, typed.RemoteHost = " db ", " 127.0.0.1 "
	created, err := forwards.Create(ctx, hostID, typed)
	if err != nil || created.Details != db() {
		t.Fatalf("Create() = %+v, %v; want trimmed %+v", created, err, db())
	}
	changed := db()
	changed.LocalPort = 15433
	updated, err := forwards.Update(ctx, created.ID, changed)
	listed, listErr := forwards.List(ctx, hostID)
	if err != nil || listErr != nil || !reflect.DeepEqual(listed, []forward.Forward{updated}) || updated.Details != changed {
		t.Errorf("Update() = %+v, %v; List() = %+v, %v", updated, err, listed, listErr)
	}
	if err := forwards.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	_, getErr := forwards.Get(ctx, created.ID)
	_, updateErr := forwards.Update(ctx, created.ID, db())
	for _, err := range []error{getErr, updateErr, forwards.Delete(ctx, created.ID)} {
		if !errors.Is(err, forward.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestDeletingAHostRemovesItsForwards(t *testing.T) {
	hosts, forwards, hostID := openStores(t)
	if _, err := forwards.Create(t.Context(), hostID, db()); err != nil {
		t.Fatal(err)
	}
	if err := hosts.Delete(t.Context(), hostID); err != nil {
		t.Fatal(err)
	}
	if listed, err := forwards.List(t.Context(), hostID); err != nil || len(listed) != 0 {
		t.Errorf("List() = %+v, %v; want none", listed, err)
	}
}

func TestInvalidForwardsNameTheValue(t *testing.T) {
	_, forwards, hostID := openStores(t)
	cases := []struct {
		code, value string
		change      func(*forward.Details)
	}{
		{"forward.invalid_label", "", func(d *forward.Details) { d.Label = " " }},
		{"forward.invalid_local_port", "0", func(d *forward.Details) { d.LocalPort = 0 }},
		{"forward.invalid_remote_port", "65536", func(d *forward.Details) { d.RemotePort = 65536 }},
		{"forward.invalid_remote_host", "db:5432", func(d *forward.Details) { d.RemoteHost = "db:5432" }},
	}
	for _, tc := range cases {
		details := db()
		tc.change(&details)
		_, err := forwards.Create(t.Context(), hostID, details)
		var failure *forward.Failure
		if !errors.As(err, &failure) || !errors.Is(err, forward.ErrInvalidForward) {
			t.Fatalf("Create() error = %v, want *Failure", err)
		}
		if failure.FailureCode() != tc.code || failure.FailureParams()["value"] != tc.value {
			t.Errorf("failure = %s %v, want %s %q", failure.FailureCode(), failure.FailureParams(), tc.code, tc.value)
		}
	}
}

func TestStorageFailureReachesTheCaller(t *testing.T) {
	database := sqlitedb.New("relative.db", forward.Migrations())
	forwards := forward.NewRepository(database)
	_, listErr := forwards.List(t.Context(), "h")
	_, getErr := forwards.Get(t.Context(), "f")
	for _, err := range []error{listErr, getErr, forwards.Delete(t.Context(), "f")} {
		if err == nil {
			t.Error("error = nil, want the database failure")
		}
	}
}
