package app

import (
	"context"
	"log/slog"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

// VersionNews is what one version brought, as the interface shows it. Its texts come from
// GitHub too, and are shown as text alone.
//
//	VersionNews{Version: "0.11.0", Published: "2027-01-02", Changes: changes}
type VersionNews struct {
	Version string `json:"version"`
	// Published is the day, as 2027-01-02.
	Published string          `json:"published"`
	Changes   []VersionChange `json:"changes"`
}

// VersionChange is one thing that is different for the user.
//
//	VersionChange{Kind: "new", Title: "Copy whole folders", Text: "You approve it once."}
type VersionChange struct {
	// Kind is "new", "improved" or "fixed".
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// runningNews is what there is to tell about the running version. It stays the same until
// Pegasus restarts.
type runningNews struct {
	replaced update.Replaced
	news     []VersionNews
}

// newsOfRunning tells of an update only when the running version says what it brought.
func newsOfRunning(ctx context.Context, database update.Database, build update.Build) runningNews {
	replaced, err := update.NewSeenVersion(database).Replace(ctx, build)
	if err != nil {
		slog.Error("seen_version_unusable", "error", err.Error())
	}
	news := describeNews(update.BundledNews(build))
	if len(news) == 0 || news[0].Version != build.Version() {
		replaced = update.Replaced{}
	}
	return runningNews{replaced: replaced, news: news}
}

// describeNews never returns nil, which the frontend would get as null.
func describeNews(news []update.VersionNews) []VersionNews {
	described := make([]VersionNews, 0, len(news))
	for _, one := range news {
		changes := make([]VersionChange, 0, len(one.Changes))
		for _, change := range one.Changes {
			changes = append(changes, VersionChange{Kind: string(change.Kind), Title: change.Title, Text: change.Text})
		}
		described = append(described, VersionNews{
			Version: one.Version.String(), Published: one.Published.Format(time.DateOnly), Changes: changes,
		})
	}
	return described
}
