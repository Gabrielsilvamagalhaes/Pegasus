// Package releasenotes reads what a version of Pegasus brings its users. The same text
// is inside the application, for the version that runs, and on the page of the release
// on GitHub, for the one that is offered.
package releasenotes

import (
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const (
	// maxChanges, maxTitle and maxText keep a text from elsewhere from filling the window.
	maxChanges = 60
	maxTitle   = 80
	maxText    = 300
)

// ErrNoNotes means that a text says nothing for users, as the releases up to 0.10.0,
// which only list pull requests.
//
//	if errors.Is(err, releasenotes.ErrNoNotes) { return nil }
var ErrNoNotes = errors.New("no release notes")

// Kind is what a change means to the user.
//
//	if change.Kind == releasenotes.KindFixed { sayFixed(change) }
type Kind string

// Kinds of changes, which are also the headings of a text, capitalized.
const (
	KindNew      Kind = "new"
	KindImproved Kind = "improved"
	KindFixed    Kind = "fixed"
)

// kindOrder is how the changes of a version are shown.
var kindOrder = []Kind{KindNew, KindImproved, KindFixed}

// Change is one thing that is different for the user.
//
//	change := releasenotes.Change{Kind: releasenotes.KindNew, Title: "Copy whole folders", Text: "You approve it once."}
type Change struct {
	Kind  Kind
	Title string
	Text  string
}

var changeForm = regexp.MustCompile(`^- \*\*([^*]+)\*\*: (.+)$`)

// Parse reads the changes under the headings "## New", "## Improved" and "## Fixed",
// each a line "- **Title**: Text.". What is under another heading is for somebody else,
// such as the pull requests that GitHub lists, and is left out.
//
//	changes, err := releasenotes.Parse("## New\n\n- **Copy whole folders**: You approve it once.\n")
func Parse(text string) ([]Change, error) {
	var changes []Change
	var kind Kind
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if heading, isHeading := strings.CutPrefix(line, "## "); isHeading {
			kind = kindOf(heading)
			continue
		}
		if kind == "" || line == "" {
			continue
		}
		change, err := parseChange(kind, line)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return inOrder(changes)
}

// kindOf returns "" for a heading that is not about changes for the user.
func kindOf(heading string) Kind {
	for _, kind := range kindOrder {
		if strings.EqualFold(heading, string(kind)) {
			return kind
		}
	}
	return ""
}

func parseChange(kind Kind, line string) (Change, error) {
	parts := changeForm.FindStringSubmatch(line)
	if parts == nil {
		return Change{}, fmt.Errorf("invalid change %.100q: expected - **Title**: Text", line)
	}
	change := Change{Kind: kind, Title: parts[1], Text: parts[2]}
	if len(change.Title) > maxTitle || len(change.Text) > maxText {
		return Change{}, fmt.Errorf("change %.100q has a title of %d and a text of %d bytes: expected at most %d and %d",
			change.Title, len(change.Title), len(change.Text), maxTitle, maxText)
	}
	return change, nil
}

func inOrder(changes []Change) ([]Change, error) {
	if len(changes) == 0 {
		return nil, ErrNoNotes
	}
	if len(changes) > maxChanges {
		return nil, fmt.Errorf("%d changes: expected at most %d", len(changes), maxChanges)
	}
	slices.SortStableFunc(changes, func(a, b Change) int {
		return cmp.Compare(slices.Index(kindOrder, a.Kind), slices.Index(kindOrder, b.Kind))
	})
	return changes, nil
}
