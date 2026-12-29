package linediff

import "testing"

func known(content string) File {
	return File{Exists: true, Size: int64(len(content)), Content: []byte(content)}
}

func TestCompareFiles(t *testing.T) {
	cases := map[string]struct {
		before, after         File
		want                  Outcome
		beforeSize, afterSize int64
		added, removed        int
	}{
		"text":          {known("a\n"), known("b\nc\n"), Lines, 2, 4, 2, 1},
		"created":       {File{}, known("a\n"), Lines, -1, 2, 1, 0},
		"removed":       {known("a\n"), File{}, Lines, 2, -1, 0, 1},
		"empty":         {File{Exists: true}, known("a\n"), Lines, 0, 2, 1, 0},
		"binary":        {known("a\x00"), known("a\n"), NotText, 2, 2, 0, 0},
		"not UTF-8":     {known("a\n"), known("\xff\n"), NotText, 2, 2, 0, 0},
		"not kept":      {File{Exists: true, Size: 9}, known("a\n"), NotKept, 9, 2, 0, 0},
		"created large": {File{}, File{Exists: true, Size: 9}, NotKept, -1, 9, 0, 0},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			got := CompareFiles(test.before, test.after)
			if got.Outcome != test.want || got.BeforeSize != test.beforeSize || got.AfterSize != test.afterSize ||
				got.Diff.Added != test.added || got.Diff.Removed != test.removed || got.Diff.Hunks == nil {
				t.Errorf("CompareFiles() = %+v", got)
			}
		})
	}
}
