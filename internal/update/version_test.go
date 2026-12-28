package update

import "testing"

func TestVersionsAreOrdered(t *testing.T) {
	ordered := []string{
		"0.0.9", "0.1.0-rc", "0.1.0-rc.0", "0.1.0-rc.2", "0.1.0-rc.10", "0.1.0", "0.1.1-rc.1", "0.1.1", "0.2.0", "0.10.0", "1.0.0",
	}
	for i, older := range ordered {
		for j, newer := range ordered {
			a, errA := ParseVersion(older)
			b, errB := ParseVersion(newer)
			if errA != nil || errB != nil {
				t.Fatalf("ParseVersion() errors = %v, %v", errA, errB)
			}
			want := min(1, max(-1, i-j))
			if got := a.Compare(b); got != want {
				t.Errorf("%s.Compare(%s) = %d, want %d", older, newer, got, want)
			}
		}
	}
}

func TestAVersionIsWrittenAsItWasRead(t *testing.T) {
	for _, text := range []string{"0.1.0", "10.20.30", "0.1.0-rc", "0.1.0-rc.0", "0.1.0-rc.2"} {
		if version, err := ParseVersion(text); err != nil || version.String() != text {
			t.Errorf("ParseVersion(%q) = %q, %v", text, version, err)
		}
	}
}

func TestWhatIsNoVersionIsRefused(t *testing.T) {
	for _, text := range []string{
		"", "1", "1.2", "1.2.3.4", "v1.2.3", "01.2.3", "1.2.3-dev", "0.0.0-dev", "1.2.3-rc.01", "1.2.3+build",
		"1.2.3\n", " 1.2.3", "1.2.-3", "1.2.3-rc.1/../x", "99999999999999999999.0.0",
	} {
		if version, err := ParseVersion(text); err == nil {
			t.Errorf("ParseVersion(%q) = %v, want an error", text, version)
		}
	}
}

func TestOnlyTheTagOfAFinalVersionIsARelease(t *testing.T) {
	if version, err := parseReleaseTag("v0.2.0"); err != nil || version.String() != "0.2.0" {
		t.Errorf("parseReleaseTag(v0.2.0) = %v, %v", version, err)
	}
	for _, tag := range []string{"0.2.0", "vv0.2.0", "V0.2.0", "v0.2", "v0.2.0-rc.1", "v0.2.0-rc", "latest", ""} {
		if version, err := parseReleaseTag(tag); err == nil {
			t.Errorf("parseReleaseTag(%q) = %v, want an error", tag, version)
		}
	}
}

func TestOnlyAnInstalledReleaseIsUpdatable(t *testing.T) {
	for _, test := range []struct {
		version, executable, shown string
		isUpdatable                bool
	}{
		{"0.1.0", InstalledPath, "0.1.0", true},
		{"0.1.0-rc.2", InstalledPath, "0.1.0-rc.2", true},
		{"0.1.0", "/home/me/pegasus/bin/pegasus", "0.1.0", false},
		{"", InstalledPath, "", false},
		{"0.0.0-dev", InstalledPath, "", false},
	} {
		build := NewBuild(test.version, test.executable)
		if build.Version() != test.shown || build.IsUpdatable() != test.isUpdatable {
			t.Errorf("NewBuild(%q, %q) = %q, %t", test.version, test.executable, build.Version(), build.IsUpdatable())
		}
	}
}
