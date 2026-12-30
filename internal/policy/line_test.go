package policy_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

func TestWithLineAllowsThatLineAndNothingElse(t *testing.T) {
	before := shipped()
	for _, command := range []string{"systemctl restart nginx", "docker  ps", "ls --color=auto", "bash deploy.sh", "echo sudo", "apt install zsh", "fcron", strings.Repeat("x", 200)} {
		extended, err := before.WithLine(command)
		if err != nil {
			t.Errorf("WithLine(%q) error = %v", command, err)
			continue
		}
		if want := append(policy.DefaultAllowlist(), policy.Entry(command)); !slices.Equal(extended.Allowlist, want) {
			t.Errorf("WithLine(%q) lists %q, want it at the end", command, extended.Allowlist)
		}
		if stored := extended.Normalized(); !slices.Equal(stored.Allowlist, extended.Allowlist) {
			t.Errorf("WithLine(%q) is stored as %q", command, stored.Allowlist)
		}
		expectAllowed(t, extended, true, command)
		expectAllowed(t, extended, false,
			command+" ", " "+command, command+"\n", command+" x", command+";id", command+" | wc -l", "ls | "+command, command+" > x",
			strings.ToUpper(command), "sudo "+command, command+"\x00", command+" 'x'",
		)
	}
	if !slices.Equal(before.Allowlist, policy.DefaultAllowlist()) {
		t.Error("WithLine() changed the policy it was called on")
	}
}

func TestWithLineRefusesWhatAnEntryCannotStandFor(t *testing.T) {
	full := listing()
	for index := range policy.MaxEntries {
		full.Allowlist = append(full.Allowlist, policy.Entry(fmt.Sprintf("x%d", index)))
	}
	allowlist := listing("ls")
	for _, tc := range []struct {
		code     string
		chosen   policy.Policy
		commands []string
	}{
		{"policy.line_too_long", allowlist, []string{"", strings.Repeat("x", 8*1024+1)}},
		{"policy.line_without_effect", policy.Policy{Level: policy.ApproveAll}, []string{"make", "ls"}},
		{"policy.too_many_entries", full, []string{"make"}},
		{"policy.invalid_entry", listing("a\tb"), []string{"make"}},
		{"policy.invalid_level", policy.Policy{}, []string{"make"}},
	} {
		for _, command := range tc.commands {
			var refusal *policy.Refusal
			extended, err := tc.chosen.WithLine(command)
			if !errors.As(err, &refusal) || refusal.FailureCode() != tc.code || len(extended.Allowlist) != 0 {
				t.Errorf("WithLine(%q) = %+v, %v; want %s", command, extended, err, tc.code)
				continue
			}
			if command != "" && strings.Contains(err.Error(), "\""+command) {
				t.Errorf("WithLine(%q) repeats the command in %q", command, err)
			}
		}
	}
}

func TestWithLineAddsNothingThatIsAllowedAlready(t *testing.T) {
	for _, tc := range []struct {
		chosen  policy.Policy
		command string
	}{
		{listing("make"), "make"}, {shipped(), "ls -la | wc -l"}, {policy.Policy{Level: policy.Automatic}, "rm x; id"},
	} {
		extended, err := tc.chosen.WithLine(tc.command)
		if err != nil || !slices.Equal(extended.Allowlist, tc.chosen.Allowlist) {
			t.Errorf("WithLine(%q) = %+v, %v; want the policy as it was", tc.command, extended, err)
		}
	}
}

// Two answers can start from the same policy, whose slice may have room left.
func TestWithLineSharesNoMemoryWithThePolicyItCameFrom(t *testing.T) {
	roomy := listing()
	roomy.Allowlist = append(make([]policy.Entry, 0, 9), "ls")
	first, firstErr := roomy.WithLine("make one")
	second, secondErr := roomy.WithLine("make two")
	if firstErr != nil || secondErr != nil || first.Allowlist[1] != "make one" || second.Allowlist[1] != "make two" {
		t.Errorf("WithLine() = %q and %q, want one line in each", first.Allowlist, second.Allowlist)
	}
}

// A text that is no line as it stands is written down so that it cannot be taken for
// another command.
func TestWithLineTakesAnyCommandAndAllowsOnlyThat(t *testing.T) {
	entries := map[policy.Entry]string{}
	for _, command := range []string{
		"make\nid", "make\n", "\nmake", "make\r", "make\tx", "make\x1b[A", "make\x00", "make \xff", "make \u202e", "make é", " make", "make ",
		"a; b", "a && b", "a | b", "a > b", "a $x", "a `b`", "a *", "a ~", "a 'b'", `a "b"`, `a \b`, "a # b", "A=1 a", "/bin/a", "./a", " ",
		`"a"`, `"a\nb"`, "a\nb", `"make\n"`, "ls", "systemctl", "sort", "cd /srv", "bash -c id", strings.Repeat("\n", 8*1024),
	} {
		extended, err := listing().WithLine(command)
		if err != nil || len(extended.Allowlist) != 1 {
			t.Errorf("WithLine(%.40q) = %.40q, %v", command, extended.Allowlist, err)
			continue
		}
		entry := extended.Allowlist[0]
		if other, isTaken := entries[entry]; isTaken || strings.ContainsAny(string(entry), "\n\r\x00\x1b\u202e") {
			t.Errorf("WithLine(%.40q) is stored as %.40q, as %q is", command, entry, other)
		}
		entries[entry] = command
		if stored := extended.Normalized(); !slices.Equal(stored.Allowlist, extended.Allowlist) {
			t.Errorf("WithLine(%.40q) is stored as %.40q", command, stored.Allowlist)
		}
		expectAllowed(t, extended, true, command)
		expectAllowed(t, extended, false, command+" x", command+"\n", "x"+command, string(entry)+" ")
	}
	for entry, command := range entries {
		if string(entry) != command {
			expectAllowed(t, listing(entry), false, string(entry))
		}
	}
}

func TestMayVary(t *testing.T) {
	for _, command := range []string{
		"fc", "fc -s touch", "fc -e -", "FC -s", "r", "R", "history", "history -s x", "eval x", "source x", "exec x", "command x",
		"builtin fc -s", "alias", "unalias x", "function x", "hash -p x y", "enable -f x y", "trap", "set -x", "unset x", "export x",
		"declare x", "typeset x", "local x", "cd /srv", "pushd x", "popd", "sudo reboot", "su", "doas x", "Sudo x",
		"time fc -s", "noglob x", "nocorrect x", "bind -x x", "mapfile -C x", "complete -C x", "jobs -x x", "printf -v PATH x", "print -z x",
		"autoload x", "emulate zsh -c x", "zmodload x", "setopt x", "shopt -s x", "chdir x", "readonly x", "umask 0", "exit",
		// Through a program that runs its arguments.
		"nohup sudo x", "timeout 5 sudo x", "env /usr/bin/sudo x", "nice su x", "pkexec x", "run0 x",
		"bash", "sh", "bash -c id", "zsh -ic r", "bash -ic fc", "env zsh -ic r", "nohup /bin/bash -i", "timeout 5 sh",
		"ls; cd /srv", "ls && fc -s", "make | sh", "$x", `id; . /etc/os-release`,
	} {
		if !policy.MayVary(command) {
			t.Errorf("MayVary(%q) = false, want true", command)
		}
	}
	for _, command := range []string{
		"make deploy", "bash deploy.sh", "docker ps -a; df -h /", "echo sudo", "apt install zsh", `docker ps --format '{{.Names}} | {{.Image}}'`, "ls > /tmp/x",
	} {
		if policy.MayVary(command) {
			t.Errorf("MayVary(%q) = true, want false", command)
		}
	}
}
