package serveralert_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/serveralert"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

var (
	web     = serveralert.Server{User: "deploy", Address: "203.0.113.7", Port: 22}
	replica = serveralert.Server{User: "deploy", Address: "203.0.113.8", Port: 22}
)

func openAlerts(t *testing.T, path string) *sqlitedb.Database {
	t.Helper()
	database := sqlitedb.New(path, serveralert.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return database
}

func storageLimit(percent int) serveralert.Limits {
	limits := serveralert.DefaultLimits()
	limits.Storage.Percent = percent
	return limits
}

func expectLimits(t *testing.T, book *serveralert.LimitBook, server serveralert.Server, storage int, isOwn bool) {
	t.Helper()
	want := serveralert.ServerLimits{Limits: storageLimit(storage), IsOwn: isOwn}
	if got := book.LimitsOf(server); got != want {
		t.Errorf("LimitsOf(%s) = %+v, want %+v", server.Address, got, want)
	}
}

func TestAServerFollowsTheSharedLimitsUntilItHasItsOwn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	book := serveralert.NewLimitBook(t.Context(), openAlerts(t, path))
	expectLimits(t, book, web, 90, false)
	if err := book.SetOwn(t.Context(), web, storageLimit(95)); err != nil {
		t.Fatal(err)
	}
	if err := book.SetShared(t.Context(), storageLimit(80)); err != nil {
		t.Fatal(err)
	}
	restarted := serveralert.NewLimitBook(t.Context(), openAlerts(t, path))
	for _, each := range []*serveralert.LimitBook{book, restarted} {
		expectLimits(t, each, web, 95, true)
		expectLimits(t, each, replica, 80, false)
	}
	if err := restarted.DropOwn(t.Context(), web); err != nil {
		t.Fatal(err)
	}
	expectLimits(t, restarted, web, 80, false)
}

func TestALimitThatIsNoPercentageIsRefused(t *testing.T) {
	book := serveralert.NewLimitBook(t.Context(), openAlerts(t, filepath.Join(t.TempDir(), "a.db")))
	for _, percent := range []int{-1, 0, 100} {
		if err := book.SetShared(t.Context(), storageLimit(percent)); err == nil {
			t.Errorf("SetShared() with %d%% = nil, want a failure", percent)
		}
	}
	expectLimits(t, book, web, 90, false)
}

func TestWithoutADatabaseTheDefaultsCount(t *testing.T) {
	database := openAlerts(t, "relative.db")
	book := serveralert.NewLimitBook(t.Context(), database)
	if err := book.SetOwn(t.Context(), web, storageLimit(50)); err == nil {
		t.Error("SetOwn() = nil, want a failure")
	}
	expectLimits(t, book, web, 90, false)
	setting := serveralert.NewNoticeSetting(t.Context(), database)
	if err := setting.SetEnabled(t.Context(), false); err == nil || !setting.Enabled() {
		t.Errorf("SetEnabled() = %v and Enabled() = %t, want a failure that changes nothing", err, setting.Enabled())
	}
}

func TestTheDesktopTellsUntilTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	setting := serveralert.NewNoticeSetting(t.Context(), openAlerts(t, path))
	if !setting.Enabled() {
		t.Error("Enabled() = false, want true by default")
	}
	if err := setting.SetEnabled(t.Context(), false); err != nil || setting.Enabled() {
		t.Errorf("SetEnabled(false) = %v and Enabled() = %t", err, setting.Enabled())
	}
	if serveralert.NewNoticeSetting(t.Context(), openAlerts(t, path)).Enabled() {
		t.Error("Enabled() after a restart = true, want what was saved")
	}
}
