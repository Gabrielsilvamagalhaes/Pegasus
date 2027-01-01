package releasenotes

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func TestParse(t *testing.T) {
	for name, test := range map[string]struct {
		text string
		want []Change
	}{
		"in the order they are shown": {
			"## Fixed\n- **C**: c.\n## New\n\n- **A**: a: **b**.\n- **B**: b.\n",
			[]Change{{KindNew, "A", "a: **b**."}, {KindNew, "B", "b."}, {KindFixed, "C", "c."}},
		},
		"with the pull requests that GitHub adds, and its line ends": {
			"<!-- 2027-01-02 -->\r\n\r\n## Improved\r\n\r\n- **A**: a.\r\n\r\n## What's Changed\r\n* feat: x by @y in https://z\r\n\r\n**Full Changelog**: https://z",
			[]Change{{KindImproved, "A", "a."}},
		},
		"markup stays text": {
			"## New\n- **<img src=x>**: <script>alert(1)</script>",
			[]Change{{KindNew, "<img src=x>", "<script>alert(1)</script>"}},
		},
	} {
		if got, err := Parse(test.text); err != nil || !slices.Equal(got, test.want) {
			t.Errorf("%s: Parse() = %+v, %v, want %+v", name, got, err, test.want)
		}
	}
}

func TestATextWithoutChangesForUsersIsTold(t *testing.T) {
	for _, text := range []string{"", "## New\n", "## What's Changed\n* feat: x\n## New Contributors\n* @y"} {
		if _, err := Parse(text); !errors.Is(err, ErrNoNotes) {
			t.Errorf("Parse(%q) error = %v, want ErrNoNotes", text, err)
		}
	}
}

func TestAnUnreadableChangeIsRefused(t *testing.T) {
	for name, text := range map[string]string{
		"no title":   "## New\nSomething.",
		"no text":    "## New\n- **Title**",
		"long title": "## New\n- **" + strings.Repeat("x", maxTitle+1) + "**: a.",
		"long text":  "## New\n- **A**: " + strings.Repeat("x", maxText+1),
		"too many":   "## New\n" + strings.Repeat("- **A**: a.\n", maxChanges+1),
	} {
		if got, err := Parse(text); err == nil || errors.Is(err, ErrNoNotes) {
			t.Errorf("%s: Parse() = %+v, %v, want it refused", name, got, err)
		}
	}
}

// The release workflow runs this before it builds a version.
func TestEveryBundledTextCanBeRead(t *testing.T) {
	bundles, err := Bundled()
	if err != nil || len(bundles) == 0 {
		t.Fatalf("Bundled() = %d texts, %v", len(bundles), err)
	}
}

func TestABadTextDoesNotHideTheOthers(t *testing.T) {
	bundles, err := readBundles(fstest.MapFS{
		"notes/0.2.0.md": {Data: []byte("<!-- 2027-01-02 -->\n## New\n- **A**: a.\n")},
		"notes/0.3.0.md": {Data: []byte("## New\n- **A**: a.\n")},
		"notes/0.4.0.md": {Data: []byte("<!-- 2027-01-02 -->\n")},
	})
	if err == nil || !strings.Contains(err.Error(), "0.3.0.md") || !errors.Is(err, ErrNoNotes) {
		t.Errorf("readBundles() error = %v, want both bad texts named", err)
	}
	day := time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC)
	if len(bundles) != 1 || bundles[0].Version != "0.2.0" || !bundles[0].Published.Equal(day) {
		t.Errorf("readBundles() = %+v", bundles)
	}
}
