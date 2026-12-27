package policy_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

const login = "deploy"

// shipped is what a host has before the user changes anything.
func shipped() policy.Policy {
	return policy.Policy{Level: policy.Allowlist, Allowlist: policy.DefaultAllowlist()}
}

func listing(entries ...policy.Entry) policy.Policy {
	return policy.Policy{Level: policy.Allowlist, Allowlist: entries}
}

func expectAllowed(t *testing.T, chosen policy.Policy, want bool, commands ...string) {
	t.Helper()
	for _, command := range commands {
		if got := chosen.Allows(login, command); got != want {
			t.Errorf("Allows(%q) = %t, want %t", command, got, want)
		}
	}
}

func TestTheDefaultListAllowsCommandsThatOnlyRead(t *testing.T) {
	expectAllowed(t, shipped(), true,
		"ls", " ls  -la  /var/log ", "ls -l -a /etc /srv/app-1.2", "pwd", "whoami", "id", "id -un", "id root",
		"uname -a", "uptime -p", "hostname", "date", "date -u +%s", "date '+%Y-%m-%d %H:%M'", "free -m",
		"df -h /", "du -sh /var/log", "du -h -d 1 /srv", "du -hd1 /srv", "ps", "ps -e", "ps -A", "ss -tulnp",
		"systemctl is-active nginx.service", "systemctl is-failed nginx postgresql@16-main",
	)
}

func TestAPipelineIsAllowedWhenEveryStageIs(t *testing.T) {
	expectAllowed(t, shipped(), true,
		"ls | wc -l", "ls|wc -l", "ps -e | grep nginx | head -n 5", "ps -e | grep -i 'a|b;c' | sort -rn -k 2 | uniq -c",
		"ls /var/log | tail -5", "ls | tail -n +2", "ls | head -n5", "ls | grep -A 2 -m1 \"x y\"", "ls | whoami",
	)
	expectAllowed(t, shipped(), false,
		"ls | sh", "ls | xargs rm", "ls | tee x", "nmap x | wc -l", "ls | rm x | wc -l", "ls |", "| wc -l", "ls || ls",
		"ls | | wc -l", "ls |& wc -l", "|", "ls | wc -l | bash",
	)
}

func TestFiltersReadOnlyThePipe(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"grep x", "wc -l", "head", "sort", "uniq", "tail", // they would wait at the keyboard of the user
		"grep key /etc/shadow", "head -n 1 .env", "ls | head .env", "ls | grep x .env", "ls | grep -r password",
		"ls | grep -f /etc/shadow x", "ls | grep -rn x", "ls | grep -e x", "ls | grep", "ls | wc --files0-from=x",
		"ls | sort -o x", "ls | sort -ox", "ls | sort -no x", "ls | sort --output=x", "ls | sort --compress-program=sh",
		"ls | sort -T /tmp", "ls | sort x", "ls | uniq a b", "ls | tail -f", "ls | tail -5f", "ls | tail -n", "ls | tail -n x",
	)
}

func TestShellSyntaxIsNeverAllowed(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"", " ", "ls; id", "ls;", "ls & id", "ls &", "ls && id", "ls\nid", "ls\n", "\nls", "ls\r", "ls\rid", "ls\tid",
		"ls > x", "ls >> x", "ls>x", "ls 2>x", "ls 2>&1", "ls >& x", "ls &> x", "ls >| x", "ls < x", "ls << x", "ls <<< x", "ls <> x",
		"ls <(id)", "ls >(id)", "ls =(id)", "ls $(id)", "ls `id`", "ls \"$(id)\"", "ls \"`id`\"", "ls $HOME", "ls ${HOME}",
		"ls \"$HOME\"", "ls $'x'", "ls $\"x\"", "ls $((1))", "ls $[1]", "(ls)", "{ ls; }", "{ ls }", "! ls",
		"ls ~", "ls ~root", "ls *", "ls ?", "ls [a]", "ls {a,b}", "ls !!", "ls !$", "ls \"!!\"", "ls ^a^b", "ls # x", "ls #x",
		"ls \\x", "\\ls", "ls \\\nid", "ls \"\\x\"", "ls 'x", "ls \"x", "ls x'", "ls 'a''b'", "ls ''''",
		"ls =id", "ls a=b", "ls a=~", "ls -x==id", "ls ''=id",
	)
}

func TestBytesOutsidePlainTextAreNeverAllowed(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"ls\x00", "l\x00s", "ls \x1b[A", "ls '\x1b[A'", "ls \x7f", "ls '\x07'", "ls 'a\nb'", "ls \"a\nb\"", "ls\x0bid", "ls\x0cid",
		"ls\u00a0-l", "ls\u2003-l", "ls\u3000-l", "ls\u2028id", "ls\u0085id", "\ufeffls", "l\u0455", "ｌｓ", "ls é", "ls 'é'",
		"ls \u202e", "ls \u200b", "ls \xff", "ls '\xff'", "ls \xc3",
	)
}

func TestQuotesKeepTextLiteral(t *testing.T) {
	expectAllowed(t, shipped(), true,
		`ls 'a b'`, `ls "a b"`, `ls '$(id)'`, "ls '`id`'", `ls 'a;b' "c|d"`, `ls 'a\b'`, `ls '!!'`, `ls ''`, `ls a'b c'"d"`,
		`ls '*'`, `ls "it's"`, `ls '-l'`, `ls "a""b"`,
	)
	expectAllowed(t, shipped(), false, `'ls'`, `"ls"`, `l's'`, `ls''`, `'ls -l'`, `ls | sort '-o' x`, `ls | sort -"o" x`, `ls | sort -'n'o x`)
}

// Any assignment changes what the command does, or what a later one does.
func TestALeadingAssignmentIsNeverAllowed(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"LD_PRELOAD=x ls", "PATH=. ls", "GIT_SSH_COMMAND=x ls", "LC_ALL=C ls", "A=1", "A= ls", "A+=1 ls", "a[1]=2 ls", "A='x' ls",
		"A=1 B=2 ls", "ls | LC_ALL=C sort", "ls | A=1 wc -l",
	)
}

func TestOnlyThePlainNameOfACommandCounts(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"/bin/ls", "/tmp/ls", "./ls", "../ls", "command ls", "env ls", "sudo ls", "exec ls", "builtin pwd", "eval ls", "nohup ls",
		"time ls", "xargs ls", "sh -c ls", "- ls", "noglob ls", "nocorrect ls", "coproc ls", ". ls", "source ls", "LS", "Ls", "lsx", "ls.",
		"ls-", "ls:", "busybox ls", "watch ls", "timeout 1 ls",
	)
}

func TestUnknownAndDangerousCommandsAreNotOnTheDefaultList(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"rm x", "cat /etc/passwd", "cat", "less x", "more x", "man ls", "find . -delete", "find . -exec sh", "sed -i s/a/b/ x", "awk x",
		"tee x", "xargs", "git status", "tar tf x", "curl -o x y", "env", "printenv", "set", "export", "history", "journalctl", "ip addr",
		"echo x", "printf x", "cd /", "alias ls", "unalias ls", "kill 1", "docker ps", "top", "vi", "python3", "ssh x",
	)
}

func TestOptionsThatWriteRunOrRevealAreNotAllowed(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"date -s x", "date --set=x", "date 010100002030", "date -f x", "date -r x", "date -us x", "date +%s +%s", "date '+%99999999d'",
		"hostname evil", "hostname -F x", "hostname -f", "hostname ''", "ps aux", "ps e", "ps -ef", "ps -eo args", "ps -e -f",
		"ss -K", "ss -tK", "ss -D x", "ss -F x", "ss dst x", "ss -E", "free -s 1", "du --files0-from=x", "du -d x", "du -X x",
		"systemctl", "systemctl status nginx", "systemctl stop nginx", "systemctl is-active", "systemctl -H evil is-active x",
		"systemctl is-active x -H evil", "systemctl is-active x --host=evil", "systemctl 'is-active stop' x",
		"uname x", "whoami x", "whoami --help", "pwd x", "uptime x", "ls --hyperlink=x", "ls -", "ls --", "ls -- x", "ls -l -", "ls x -l",
	)
}

func TestAnEntryWithoutArgumentRulesAllowsExactlyWhatItSays(t *testing.T) {
	chosen := listing("docker ps", "uptime", "ps aux", "journalctl --no-pager --unit=nginx", "bash", "make")
	expectAllowed(t, chosen, true,
		"docker ps", "docker  ps ", "docker 'ps'", "uptime", "uptime -p", "ps aux", "journalctl --no-pager --unit=nginx", "bash", "make",
	)
	expectAllowed(t, chosen, false,
		"docker", "docker ps -a", "docker rm x", "docker 'ps -a'", "'docker ps'", "ps", "ps aux e", "ls", "journalctl", "make install",
		"bash -c id", "bash x", "journalctl --unit=nginx --no-pager", "docker ps; id", "A=1 docker ps", "docker ps > x",
	)
}

// Input from a pipe is something the user did not type in the entry.
func TestAnEntryWithoutArgumentRulesTakesNoInputFromAPipe(t *testing.T) {
	chosen := listing("bash", "ls", "wc", "docker ps", "grep x")
	expectAllowed(t, chosen, true, "docker ps | wc -l", "ls | wc -l")
	expectAllowed(t, chosen, false, "ls | bash", "docker ps | bash", "ls | docker ps", "ls | grep x")
}

func TestAnEmptyListAllowsNothing(t *testing.T) {
	expectAllowed(t, listing(), false, "ls", "")
}

func TestTheLevelDecides(t *testing.T) {
	list := policy.DefaultAllowlist()
	for _, tc := range []struct {
		level       policy.Level
		user        string
		read, write bool
	}{
		{policy.ApproveAll, login, false, false},
		{policy.Allowlist, login, true, false},
		{policy.Allowlist, "root", true, false},
		{policy.Automatic, login, true, true},
		{policy.Automatic, "root", true, false},
		{policy.Automatic, " Root", true, false},
		{"", login, false, false},
		{"AUTOMATIC", login, false, false},
	} {
		chosen := policy.Policy{Level: tc.level, Allowlist: list}
		read, write := chosen.Allows(tc.user, "ls"), chosen.Allows(tc.user, "rm -rf x; ls > y")
		if read != tc.read || write != tc.write {
			t.Errorf("%q as %q allows ls: %t, rm: %t; want %t, %t", tc.level, tc.user, read, write, tc.read, tc.write)
		}
	}
}

func TestAnInvalidPolicyAllowsNothing(t *testing.T) {
	for _, level := range []policy.Level{policy.Allowlist, policy.Automatic} {
		expectAllowed(t, policy.Policy{Level: level, Allowlist: []policy.Entry{"ls", "a;b"}}, false, "ls", "a", "b")
	}
}

func TestValidateRefusesEntriesWithShellSyntax(t *testing.T) {
	for _, entry := range []policy.Entry{
		"", " ", "ls;", "ls | wc", "ls > x", "ls *", "a b; c", "$x", "`x`", "~/x", "/bin/ls", "./ls", "A=1 ls", "A=1", "ls a=b", "'ls'", "ls 'a b'",
		"ls \"x\"", "ls\nrm", "ls\t-l", "é", "ls é", "-l", "l\x00s", "\\ls", "ls #x", "ls {a,b}", "ls !x", policy.Entry(strings.Repeat("x", 201)),
	} {
		err := listing(entry).Validate()
		var refusal *policy.Refusal
		if !errors.As(err, &refusal) || !errors.Is(err, policy.ErrInvalidPolicy) || refusal.FailureCode() != "policy.invalid_entry" {
			t.Errorf("Validate(%q) = %v, want policy.invalid_entry", entry, err)
			continue
		}
		if refusal.FailureParams()["value"] != string(entry) || !strings.Contains(err.Error(), "expected") {
			t.Errorf("Validate(%q) = %v, want the value and what is expected", entry, err)
		}
	}
}

func TestValidateRefusesLevelsAndListsItDoesNotKnow(t *testing.T) {
	crowded := make([]policy.Entry, policy.MaxEntries+1)
	for index := range crowded {
		crowded[index] = policy.Entry(fmt.Sprintf("x%d", index))
	}
	for code, invalid := range map[string]policy.Policy{
		"policy.invalid_level":    {Level: "sometimes"},
		"policy.too_many_entries": listing(crowded...),
	} {
		var refusal *policy.Refusal
		if err := invalid.Validate(); !errors.As(err, &refusal) || refusal.FailureCode() != code {
			t.Errorf("Validate() = %v, want %s", err, code)
		}
	}
	if err := listing(crowded[1:]...).Validate(); err != nil {
		t.Errorf("Validate() of %d entries = %v", policy.MaxEntries, err)
	}
}

func TestNormalizedDropsWhatSaysNothing(t *testing.T) {
	got := listing(" ls ", "", "ls", "docker ps", "  ").Normalized()
	if want := []policy.Entry{"ls", "docker ps"}; !slices.Equal(got.Allowlist, want) || got.Level != policy.Allowlist {
		t.Errorf("Normalized() = %+v, want %q", got, want)
	}
	if empty := listing().Normalized(); empty.Allowlist == nil {
		t.Error("Normalized() of an empty list is nil, want a list for the frontend")
	}
}

func TestTheDefaultListIsValidShortAndACopy(t *testing.T) {
	list := policy.DefaultAllowlist()
	if err := shipped().Validate(); err != nil || len(list) == 0 || len(list) > 25 || !slices.IsSorted(list) {
		t.Errorf("DefaultAllowlist() = %q, %v; want a short sorted list", list, err)
	}
	list[0] = "rm"
	if policy.DefaultAllowlist()[0] == "rm" {
		t.Error("changing the returned list changed the default one")
	}
}

func TestAutomaticIsRefusedForRoot(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	for user, isRefused := range map[string]bool{"root": true, "ROOT": true, " root ": true, "deploy": false, "rooty": false} {
		err := automatic.ValidateFor(user)
		var refusal *policy.Refusal
		if errors.As(err, &refusal) != isRefused || isRefused && refusal.FailureCode() != "policy.automatic_for_root" {
			t.Errorf("ValidateFor(%q) = %v, want refused %t", user, err, isRefused)
		}
	}
	if err := shipped().ValidateFor("root"); err != nil {
		t.Errorf("ValidateFor(root) of an allowlist = %v", err)
	}
}

// FuzzAllows holds the line against what no table thought of: an allowed
// command is plain text without any character the shell acts on.
func FuzzAllows(f *testing.F) {
	for _, seed := range []string{"ls -la /x", "ls | grep 'a b'", "ls 'x' \"y\"", "A=1 ls", "ls;id", "ls '' | wc -l"} {
		f.Add(seed)
	}
	chosen := shipped()
	f.Fuzz(func(t *testing.T, command string) {
		if !chosen.Allows(login, command) {
			return
		}
		bare := withoutQuoted(command)
		if index := strings.IndexFunc(bare, func(char rune) bool {
			return char < ' ' || char > '~' || strings.ContainsRune("\"'\\;&<>()$`*?[]{}~!#^", char)
		}); index >= 0 {
			t.Errorf("Allows(%q) with %q outside of quotes", command, bare[index])
		}
	})
}

// withoutQuoted cuts closed quotes out by a way of its own.
func withoutQuoted(command string) string {
	bare := strings.Builder{}
	for command != "" {
		start := strings.IndexAny(command, `'"`)
		if start < 0 {
			break
		}
		bare.WriteString(command[:start])
		quote := command[start : start+1]
		_, after, isClosed := strings.Cut(command[start+1:], quote)
		if !isClosed {
			return bare.String() + quote
		}
		command = after
	}
	return bare.String() + command
}
