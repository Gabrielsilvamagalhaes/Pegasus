package app

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/releasenotes"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

func TestTheNewsAreOfTheOfferedVersionOrElseOfTheRunningOne(t *testing.T) {
	release := newerRelease(t)
	updater := &FakeUpdater{}
	running := runningNews{replaced: update.Replaced{IsUpdate: true, Previous: "0.0.9"}, news: []VersionNews{{Version: "0.1.0"}}}
	service := NewUpdateService(updater, &FakeCheckSetting{}, &FakeSessionLister{}, nil, running)
	if got := service.UpdateState(); !got.Updated || got.Previous != "0.0.9" || got.News[0].Version != "0.1.0" {
		t.Errorf("UpdateState() = %+v, want the news of the running version", got)
	}
	updater.Current = update.Status{Available: release, News: []update.VersionNews{{
		Version: release.Version, Published: time.Date(2027, 1, 2, 10, 0, 0, 0, time.UTC),
		Changes: []releasenotes.Change{{Kind: releasenotes.KindFixed, Title: "A", Text: "a."}},
	}}}
	want := []VersionNews{{Version: "0.2.0", Published: "2027-01-02", Changes: []VersionChange{{Kind: "fixed", Title: "A", Text: "a."}}}}
	if got := service.UpdateState().News; !reflect.DeepEqual(got, want) {
		t.Errorf("News = %+v, want %+v", got, want)
	}
}

func TestAnUpdateIsToldOnlyWhenTheVersionSaysWhatItBrought(t *testing.T) {
	for version, isTold := range map[string]bool{"0.10.0": true, "0.10.1-rc.1": false} {
		database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), update.Migrations())
		t.Cleanup(func() { _ = database.Close() })
		newsOfRunning(t.Context(), database, update.NewBuild("0.9.0", update.InstalledPath))
		got := newsOfRunning(t.Context(), database, update.NewBuild(version, update.InstalledPath))
		if got.replaced.IsUpdate != isTold || got.news[0].Version != "0.10.0" {
			t.Errorf("newsOfRunning(%s) = %+v, want told = %t", version, got, isTold)
		}
	}
}
