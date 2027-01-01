package update

import (
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/releasenotes"
)

func newsOf(t *testing.T, versions ...string) []VersionNews {
	t.Helper()
	var news []VersionNews
	for _, version := range versions {
		news = append(news, VersionNews{Version: releaseWith(t, version, "").Version})
	}
	return news
}

func versionsOf(news []VersionNews) string {
	text := ""
	for _, one := range news {
		text += one.Version.String() + " "
	}
	return text
}

func TestAnUpdateTellsOfEveryVersionOnTheWay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := newBench(t)
		b.releases.Published = newsOf(t, "0.0.9", "0.1.0", "0.1.1", "0.3.0", "0.2.0", "0.1.5")
		b.find(t)
		if got := versionsOf(b.Status().News); got != "0.2.0 0.1.5 0.1.1 " {
			t.Errorf("news of %s, want those after 0.1.0 up to 0.2.0", got)
		}
		b.releases.NewsErr = errors.New("rate limit")
		b.find(t)
		if got := b.Status(); got.News != nil || got.Failure != nil {
			t.Errorf("Status() = %+v, want the version offered without news", got)
		}
	})
}

func TestNewsAreReadFromTheListOfReleases(t *testing.T) {
	const list = `[
		{"tag_name":"v0.3.0","published_at":"2027-01-02T10:00:00Z","body":"## New\n- **A**: a.\n\n## What's Changed\n* feat: x"},
		{"tag_name":"v0.2.9","draft":true,"body":"## New\n- **A**: a."},
		{"tag_name":"v0.2.8","prerelease":true,"body":"## New\n- **A**: a."},
		{"tag_name":"v0.2.0-rc.1","body":"## New\n- **A**: a."},
		{"tag_name":"v0.2.0","body":"## New\nbroken"},
		{"tag_name":"v0.1.0","body":null}]`
	server := &FakeGitHubServer{Pages: map[string]*http.Response{newsURL: page(200, list)}}
	news, err := NewGitHub(server).News(t.Context())
	if err != nil || len(news) != 1 || news[0].Version.String() != "0.3.0" {
		t.Fatalf("News() = %+v, %v, want 0.3.0 alone", news, err)
	}
	if want := (releasenotes.Change{Kind: releasenotes.KindNew, Title: "A", Text: "a."}); news[0].Changes[0] != want {
		t.Errorf("change = %+v, want %+v", news[0].Changes[0], want)
	}
	if news[0].Published.Format(time.DateOnly) != "2027-01-02" {
		t.Errorf("published = %v", news[0].Published)
	}
	for name, server := range map[string]*FakeGitHubServer{
		"offline":    {Err: errors.New("no route to host")},
		"no list":    {Pages: map[string]*http.Response{newsURL: page(200, "{}")}},
		"rate limit": {Pages: map[string]*http.Response{newsURL: page(403, "{}")}},
	} {
		if _, err := NewGitHub(server).News(t.Context()); err == nil {
			t.Errorf("%s: News() succeeded", name)
		}
	}
}

func TestBundledNewsEndAtTheRunningVersion(t *testing.T) {
	if got := BundledNews(NewBuild("0.9.0", InstalledPath)); len(got) != 0 {
		t.Errorf("BundledNews() of 0.9.0 = %s, want none", versionsOf(got))
	}
	if got := BundledNews(NewBuild("0.10.0", InstalledPath)); len(got) == 0 || got[0].Version.String() != "0.10.0" {
		t.Errorf("BundledNews() of 0.10.0 = %s, want its own first", versionsOf(got))
	}
	if got := BundledNews(NewBuild("", "")); len(got) == 0 {
		t.Error("BundledNews() of a development build is empty, want all")
	}
}
