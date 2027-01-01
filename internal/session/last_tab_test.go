package session

import (
	"strings"
	"testing"
)

func TestEncodedDirectoryIsSafeInTheScript(t *testing.T) {
	cases := map[string]struct{ directory, want string }{
		"plain":      {"/srv/store-front_2", "/srv/store-front_2"},
		"a space":    {"/srv/my shop", `/srv/my\0040shop`},
		"a quote":    {"/srv/it's", `/srv/it\0047s`},
		"a comma":    {"/srv/a,b", `/srv/a\0054b`},
		"a command":  {"/$(id)", `/\0044\0050id\0051`},
		"a line end": {"/a\nb", `/a\0012b`},
		"no folder":  {"", ""},
		"relative":   {"srv", ""},
		"the home":   {"~/shop", ""},
		"too long":   {"/" + strings.Repeat("a", maxDirectoryLine), ""},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if got := encodedDirectory(test.directory); got != test.want {
				t.Errorf("encodedDirectory(%q) = %q, want %q", test.directory, got, test.want)
			}
		})
	}
}

// A comma ends the script for the loader, and a line of a terminal holds 4095 bytes.
func TestTheScriptStaysWholeWithAnyDirectory(t *testing.T) {
	script := integrationScript("KEY", "sudo: ", "/"+strings.Repeat(",", maxDirectoryLine/5-1))
	if strings.Count(script, ",") != 1 || !strings.Contains(script, `\0054`) {
		t.Error("the script has another comma than the one of its end, or lost the directory")
	}
	for line := range strings.Lines(script) {
		if len(line) > 4095 {
			t.Errorf("a line has %d bytes, want at most 4095", len(line))
		}
	}
}
