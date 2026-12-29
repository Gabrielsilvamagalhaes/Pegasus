package linediff

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
	"time"
)

// told writes a diff as text: "~2" for skipped lines, then sign, numbers and text.
func told(diff Diff) string {
	signs := map[Kind]string{Same: " ", Added: "+", Removed: "-"}
	var text strings.Builder
	for _, hunk := range diff.Hunks {
		fmt.Fprintf(&text, "~%d\n", hunk.Skipped)
		for _, line := range hunk.Lines {
			fmt.Fprintf(&text, "%s%d,%d %s", signs[line.Kind], line.Old, line.New, line.Text)
			if line.NoBreak {
				text.WriteString("$")
			}
			text.WriteString("\n")
		}
	}
	fmt.Fprintf(&text, "~%d", diff.Skipped)
	return text.String()
}

func numbered(from, to int) string {
	var text strings.Builder
	for number := from; number <= to; number++ {
		fmt.Fprintf(&text, "l%d\n", number)
	}
	return text.String()
}

func TestCompare(t *testing.T) {
	cases := map[string]struct {
		before, after string
		want          string
	}{
		"both empty":     {"", "", "~0"},
		"equal":          {"a\nb\n", "a\nb\n", "~2"},
		"new file":       {"", "a\nb\n", "~0\n+0,1 a\n+0,2 b\n~0"},
		"emptied":        {"a\n", "", "~0\n-1,0 a\n~0"},
		"replaced":       {"a\nb\nc\n", "a\nx\nc\n", "~0\n 1,1 a\n-2,0 b\n+0,2 x\n 3,3 c\n~0"},
		"no last break":  {"a\n", "a", "~0\n-1,0 a\n+0,1 a$\n~0"},
		"blank line":     {"a\n", "a\n\n", "~0\n 1,1 a\n+0,2 \n~0"},
		"carriage":       {"a\n", "a\r\n", "~0\n-1,0 a\n+0,1 a\r\n~0"},
		"moved":          {"a\nb\n", "b\na\n", "~0\n-1,0 a\n 2,1 b\n+0,2 a\n~0"},
		"skips the ends": {numbered(1, 9), numbered(1, 4) + numbered(6, 9), "~1\n 2,2 l2\n 3,3 l3\n 4,4 l4\n-5,0 l5\n 6,5 l6\n 7,6 l7\n 8,7 l8\n~1"},
		"joins near changes": {"x\n" + numbered(1, 6) + "y\n", numbered(1, 6),
			"~0\n-1,0 x\n 2,1 l1\n 3,2 l2\n 4,3 l3\n 5,4 l4\n 6,5 l5\n 7,6 l6\n-8,0 y\n~0"},
		"parts far changes": {"x\n" + numbered(1, 8) + "y\n", numbered(1, 8),
			"~0\n-1,0 x\n 2,1 l1\n 3,2 l2\n 4,3 l3\n~2\n 7,6 l6\n 8,7 l7\n 9,8 l8\n-10,0 y\n~0"},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if got := told(Compare(test.before, test.after)); got != test.want {
				t.Errorf("Compare(%q, %q) =\n%s\nwant\n%s", test.before, test.after, got, test.want)
			}
		})
	}
}

// checkPairs fails unless the pairs are lines that both texts have, in order.
func checkPairs(t *testing.T, old, new []string, pairs []pair) {
	t.Helper()
	last := pair{-1, -1}
	for _, next := range pairs {
		if next.old <= last.old || next.new <= last.new || old[next.old] != new[next.new] {
			t.Fatalf("pair %v after %v is not a common line in order", next, last)
		}
		last = next
	}
}

// longestCommon is the textbook table, to compare the search with.
func longestCommon(old, new []string) int {
	table := make([][]int, len(old)+1)
	table[0] = make([]int, len(new)+1)
	for i := range old {
		table[i+1] = make([]int, len(new)+1)
		for j := range new {
			table[i+1][j+1] = max(table[i][j+1], table[i+1][j])
			if old[i] == new[j] {
				table[i+1][j+1] = table[i][j] + 1
			}
		}
	}
	return table[len(old)][len(new)]
}

func TestTheAccountIsTrueAndTheShortest(t *testing.T) {
	random := rand.New(rand.NewPCG(91, 1))
	lines := func() []string {
		picked := make([]string, random.IntN(14))
		for index := range picked {
			picked[index] = string(rune('a' + random.IntN(4)))
		}
		return picked
	}
	for range 5000 {
		old, new := lines(), lines()
		pairs := commonLines(old, new)
		checkPairs(t, old, new, pairs)
		if want := longestCommon(old, new); len(pairs) != want {
			t.Fatalf("commonLines(%v, %v) has %d lines, want %d", old, new, len(pairs), want)
		}
	}
}

func TestTextsWithNothingInCommonAreOneReplacedStretchInTime(t *testing.T) {
	started := time.Now()
	diff := Compare(numbered(1, 60000), numbered(100001, 160000))
	if diff.Added != 60000 || diff.Removed != 60000 || len(diff.Hunks) != 1 {
		t.Errorf("Compare() = +%d -%d in %d hunks, want 60000 of each in 1", diff.Added, diff.Removed, len(diff.Hunks))
	}
	if len(diff.Hunks[0].Lines) != MaxLines || diff.Omitted != 120000-MaxLines {
		t.Errorf("kept %d and omitted %d lines, want %d in all", len(diff.Hunks[0].Lines), diff.Omitted, 120000)
	}
	if took := time.Since(started); took > 20*time.Second {
		t.Errorf("Compare() took %v", took)
	}
}

func TestALongLineIsCutBetweenCharacters(t *testing.T) {
	long := "x" + strings.Repeat("é", MaxLineBytes)
	line := Compare("", long).Hunks[0].Lines[0]
	if len(line.Text) != MaxLineBytes-1 || line.Cut != len(long)-len(line.Text) {
		t.Errorf("kept %d bytes and cut %d of %d", len(line.Text), line.Cut, len(long))
	}
}
