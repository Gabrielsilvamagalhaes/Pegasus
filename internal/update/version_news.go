package update

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/releasenotes"
)

// VersionNews is what one version brought the users.
//
//	for _, news := range updater.Status().News { show(news.Version, news.Changes) }
type VersionNews struct {
	Version   Version
	Published time.Time
	Changes   []releasenotes.Change
}

// BundledNews returns what build and the versions before it brought, the newest first,
// from the texts inside the application. A build without a version gets all of them.
//
//	news := update.BundledNews(build)
func BundledNews(build Build) []VersionNews {
	bundles, err := releasenotes.Bundled()
	if err != nil {
		slog.Error("release_notes_unreadable", "error", err.Error())
	}
	var news []VersionNews
	for _, bundle := range bundles {
		version, err := ParseVersion(bundle.Version)
		if err != nil {
			slog.Error("release_notes_unreadable", "error", err.Error())
			continue
		}
		news = append(news, VersionNews{Version: version, Published: bundle.Published, Changes: bundle.Changes})
	}
	return newestFirst(news, func(version Version) bool {
		return !build.hasVersion || version.Compare(build.version) <= 0
	})
}

func newestFirst(news []VersionNews, isWanted func(Version) bool) []VersionNews {
	wanted := slices.DeleteFunc(news, func(one VersionNews) bool { return !isWanted(one.Version) })
	slices.SortFunc(wanted, func(a, b VersionNews) int { return b.Version.Compare(a.Version) })
	return wanted
}

// publishedNotes is what Pegasus reads of each release in the list of GitHub.
type publishedNotes struct {
	TagName     string    `json:"tag_name"`
	Draft       bool      `json:"draft"`
	Prerelease  bool      `json:"prerelease"`
	PublishedAt time.Time `json:"published_at"`
	Body        string    `json:"body"`
}

// readNews leaves out what has no text for users, which is no failure.
func readNews(answer []byte) ([]VersionNews, error) {
	var listed []publishedNotes
	if err := json.Unmarshal(answer, &listed); err != nil {
		return nil, fmt.Errorf("read the list of releases: %w", err)
	}
	var news []VersionNews
	for _, release := range listed {
		version, err := parseReleaseTag(release.TagName)
		if err != nil || release.Draft || release.Prerelease {
			continue
		}
		changes, err := releasenotes.Parse(release.Body)
		if err != nil {
			logUnreadNotes(version, err)
			continue
		}
		news = append(news, VersionNews{Version: version, Published: release.PublishedAt, Changes: changes})
	}
	return news, nil
}

func logUnreadNotes(version Version, err error) {
	if !errors.Is(err, releasenotes.ErrNoNotes) {
		slog.Warn("release_notes_unreadable", "version", version.String(), "error", err.Error())
	}
}
