package host_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func openRepository(t *testing.T, path string) *host.Repository {
	t.Helper()
	database := sqlitedb.New(path, host.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return host.NewRepository(database)
}

func web() host.Details {
	return host.Details{Name: "web-1", Address: "203.0.113.7", Port: 22, User: "deploy", Tags: []host.Tag{"prod", "web"}}
}

func list(t *testing.T, repository *host.Repository) []host.Host {
	t.Helper()
	listed, err := repository.List(context.Background())
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	return listed
}

func TestHostsSurviveARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	saved, err := openRepository(t, path).Create(context.Background(), web())
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := list(t, openRepository(t, path)); !reflect.DeepEqual(got, []host.Host{saved}) {
		t.Errorf("List() after reopening = %+v, want %+v", got, saved)
	}
}

func TestCreateTrimsAndDeduplicatesAndListOrdersByName(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	typed := host.Details{Name: " Zeta ", Address: " example.com ", Port: 2222, User: " root ",
		Tags: []host.Tag{" db ", "", "DB"}}
	for _, details := range []host.Details{typed, {Name: "alpha", Address: "::1", Port: 22, User: "me"}} {
		if _, err := repository.Create(context.Background(), details); err != nil {
			t.Fatalf("Create() error = %v", err)
		}
	}
	got := list(t, repository)
	want := host.Details{Name: "Zeta", Address: "example.com", Port: 2222, User: "root", Tags: []host.Tag{"db"}}
	if len(got) != 2 || got[0].Name != "alpha" || !reflect.DeepEqual(got[1].Details, want) {
		t.Errorf("List() = %+v, want alpha then %+v", got, want)
	}
	if got[0].Tags == nil {
		t.Error("Tags = nil, want an empty list")
	}
}

func TestUpdateAndDelete(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	ctx := context.Background()
	saved, err := repository.Create(ctx, web())
	if err != nil {
		t.Fatal(err)
	}
	changed := web()
	changed.Name, changed.Tags = "web-2", []host.Tag{"staging"}
	updated, err := repository.Update(ctx, saved.ID, changed)
	if err != nil || !reflect.DeepEqual(list(t, repository), []host.Host{updated}) || updated.Name != "web-2" {
		t.Errorf("Update() = %+v, %v; List() = %+v", updated, err, list(t, repository))
	}
	if err := repository.Delete(ctx, saved.ID); err != nil || len(list(t, repository)) != 0 {
		t.Errorf("Delete() = %v, List() = %+v", err, list(t, repository))
	}
	_, updateErr := repository.Update(ctx, saved.ID, changed)
	for _, err := range []error{updateErr, repository.Delete(ctx, saved.ID)} {
		if !errors.Is(err, host.ErrNotFound) {
			t.Errorf("error = %v, want ErrNotFound", err)
		}
	}
}

func TestInvalidHostsNameTheValueAndTheFormat(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	long := strings.Repeat("x", 101)
	cases := []struct {
		code, value string
		change      func(*host.Details)
	}{
		{"hosts.invalid_name", "", func(d *host.Details) { d.Name = "  " }},
		{"hosts.invalid_name", long, func(d *host.Details) { d.Name = long }},
		{"hosts.invalid_address", "root@web", func(d *host.Details) { d.Address = "root@web" }},
		{"hosts.invalid_port", "0", func(d *host.Details) { d.Port = 0 }},
		{"hosts.invalid_port", "70000", func(d *host.Details) { d.Port = 70000 }},
		{"hosts.invalid_user", "", func(d *host.Details) { d.User = " " }},
		{"hosts.invalid_tag", long, func(d *host.Details) { d.Tags = []host.Tag{host.Tag(long)} }},
	}
	for _, tc := range cases {
		details := web()
		tc.change(&details)
		_, err := repository.Create(context.Background(), details)
		var failure *host.Failure
		if !errors.As(err, &failure) || !errors.Is(err, host.ErrInvalidHost) {
			t.Fatalf("Create() error = %v, want *Failure", err)
		}
		if failure.FailureCode() != tc.code || failure.FailureParams()["value"] != tc.value {
			t.Errorf("failure = %s %v, want %s %q", failure.FailureCode(), failure.FailureParams(), tc.code, tc.value)
		}
		if !strings.Contains(err.Error(), "expected") {
			t.Errorf("error %q does not say what was expected", err)
		}
	}
	if got := list(t, repository); len(got) != 0 {
		t.Errorf("List() = %+v, want nothing saved", got)
	}
}

func TestStorageFailureReachesTheCaller(t *testing.T) {
	repository := openRepository(t, "relative.db")
	ctx := context.Background()
	_, listErr := repository.List(ctx)
	_, createErr := repository.Create(ctx, web())
	for _, err := range []error{listErr, createErr, repository.Delete(ctx, "x")} {
		if err == nil {
			t.Error("error = nil, want the database failure")
		}
	}
}

// A host listed between its row and its tags would lose them on the next save.
func TestListNeverSeesAHostWithoutItsTags(t *testing.T) {
	repository := openRepository(t, filepath.Join(t.TempDir(), "a.db"))
	done := make(chan error, 1)
	go func() {
		var failed error
		for range 150 {
			_, err := repository.Create(context.Background(), web())
			failed = errors.Join(failed, err)
		}
		done <- failed
	}()
	for {
		for _, listed := range list(t, repository) {
			if len(listed.Tags) != 2 {
				writing := <-done // let the writer finish before the database closes
				t.Fatalf("List() returned tags %v (writer: %v), want the 2 saved with the host", listed.Tags, writing)
			}
		}
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			return
		default:
		}
	}
}
