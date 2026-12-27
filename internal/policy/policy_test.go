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
		"df -h /", "du -sh /var/log", "du -h -d 1 /srv", "du -hd1 /srv", "ss -tulnp",
		"systemctl is-active nginx.service", "systemctl is-failed nginx postgresql@16-main",
	)
}

func TestAPipelineIsAllowedWhenEveryStageIs(t *testing.T) {
	expectAllowed(t, shipped(), true,
		"ls | wc -l", "ls|wc -l", "ss -a | grep nginx | head -n 5", "ss -a | grep -i 'a b' | sort -rn -k 2 | uniq -c",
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
		"ls\x00", "l\x00s", "ls \x1b[A", "ls '\x1b[A'", "ls \x7f", "ls '\x07'", "ls 'a\nb'", "ls \"a\nb\"", "ls 'a\tb'", "ls \"a\tb\"", "ls \t", "\tls", "ls\x7f", "\x7fls", "ls \"\x7f\"", "ls '\x1f'", "ls \"\x01\"",
		"ls\u00a0", "\u2003ls", "ls\u0085", "ls\x0bid", "ls\x0cid",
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
		"hostname evil", "hostname -F x", "hostname -f", "hostname ''", "ps", "ps aux", "ps -e", "ps -A", "ps -ef",
		"ss -K", "ss -tK", "ss -D x", "ss -F x", "ss dst x", "ss -E", "free -s 1", "du --files0-from=x", "du -d x", "du -X x",
		"systemctl", "systemctl status nginx", "systemctl stop nginx", "systemctl is-active", "systemctl -H evil is-active x",
		"systemctl is-active x -H evil", "systemctl is-active x --host=evil", "systemctl 'is-active stop' x",
		"uname x", "whoami x", "whoami --help", "pwd x", "uptime x", "ls --hyperlink=x", "ls -", "ls --", "ls -- x", "ls -l -", "ls x -l",
	)
}

func TestAnEntryWithoutArgumentRulesAllowsExactlyWhatItSays(t *testing.T) {
	chosen := listing("docker ps", "uptime", "ps aux", "journalctl --no-pager --unit=nginx", "bash", "make")
	expectAllowed(t, chosen, true,
		"docker ps", "uptime", "uptime -p", "ps aux", "journalctl --no-pager --unit=nginx", "bash", "make",
	)
	expectAllowed(t, chosen, false,
		"docker  ps", "docker ps ", " docker ps", "docker 'ps'", "docker p's'", "docker ps\n", "docker\tps", "docker ps\u00a0", "Docker ps",
		"docker", "docker ps -a", "docker rm x", "docker 'ps -a'", "'docker ps'", "ps", "ps aux e", "ls", "journalctl", "make install",
		"bash -c id", "bash x", "journalctl --unit=nginx --no-pager", "docker ps; id", "A=1 docker ps", "docker ps > x",
	)
}

// What feeds a command can be a script, and a filter that ends early kills what
// writes to it: neither is the line the user allowed.
func TestAnEntryWithoutArgumentRulesIsNeverPartOfAPipeline(t *testing.T) {
	chosen := listing("bash", "ls", "wc", "head", "docker ps", "grep x", "make deploy")
	expectAllowed(t, chosen, true, "docker ps", "make deploy", "ls | wc -l")
	expectAllowed(t, chosen, false,
		"ls | bash", "docker ps | bash", "ls | docker ps", "ls | grep x", "docker ps | wc -l", "make deploy | head -1", "docker ps|wc",
	)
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
		"ls \"x\"", "ls\nrm", "ls\t-l", "x -=id", "x -a==id", "x -a:=id", "x -a/=id", "x --=id", "x a-=id", "x =id", "x -a=\tb", "x -a\x7f", "é", "ls é", "-l", "l\x00s", "\\ls", "ls #x", "ls {a,b}", "ls !x", policy.Entry(strings.Repeat("x", 201)),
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

// sshd cuts "root:x" at the colon and Debian's also "root/x" at the slash, so
// a name in any other form can be root in disguise.
func TestAutomaticNeedsAPlainAccountNameOtherThanRoot(t *testing.T) {
	automatic := policy.Policy{Level: policy.Automatic}
	for _, user := range []string{"deploy", "Deploy", "_apt", "web-1", "a.b", "a_b", "rooty", "root1", "x"} {
		if !policy.CanBeAutomatic(user) || automatic.ValidateFor(user) != nil || !automatic.Allows(user, "rm x") {
			t.Errorf("automatic as %q is refused", user)
		}
	}
	for _, user := range []string{
		"root", "ROOT", "Root", " root", "root ", "root:x", "root/r", "ROOT:", "root/", ":root", "/root", "deploy:x", "deploy/x",
		"deploy ", " deploy", "deploy\n", "root\n", "root\x00x", "root\t", "", " ", "0", "0root", "-x", ".x", "root@x", "x\\root",
		"root%x", "root+x", "root,x", "root$", "de ploy", "d\u00e9ploy", "r\u043e\u043et", "\u017fam", "\u212a", "x\xff",
	} {
		var refusal *policy.Refusal
		err := automatic.ValidateFor(user)
		if !errors.As(err, &refusal) || refusal.FailureCode() != "policy.automatic_unavailable" {
			t.Errorf("ValidateFor(%q) = %v, want policy.automatic_unavailable", user, err)
		}
		if policy.CanBeAutomatic(user) || automatic.Allows(user, "rm x") {
			t.Errorf("automatic as %q is taken", user)
		}
		if err := shipped().ValidateFor(user); err != nil {
			t.Errorf("ValidateFor(%q) of an allowlist = %v", user, err)
		}
	}
}

// Every letter is tried, so an option cannot join a command unnoticed.
func TestEachCommandTakesOnlyItsOptions(t *testing.T) {
	tried := []policy.Entry{}
	for _, tc := range []struct{ before, name, after, flags, numbers string }{
		{"", "date", "", "IRu", ""}, {"", "df", "", "HPThikal", ""}, {"", "du", "", "Sachkmsx", "d"}, {"", "free", "", "bghkmtw", ""},
		{"ls | ", "grep", " x", "FHchinovwx", "ABCm"}, {"ls | ", "head", "", "0123456789", "cn"}, {"", "hostname", "", "", ""},
		{"", "id", "", "Ggnru", ""}, {"", "ls", "", "1ACFHLRSUXacdghiklmnopqrstuvx", ""}, {"", "pwd", "", "LP", ""},
		{"ls | ", "sort", "", "Vbfghnru", "k"}, {"", "ss", "", "46alnpstux", ""}, {"", "systemctl", " is-active x", "", ""},
		{"ls | ", "tail", "", "0123456789", "cn"}, {"", "uname", "", "aimnoprsv", ""}, {"ls | ", "uniq", "", "cdiu", ""},
		{"", "uptime", "", "ps", ""}, {"ls | ", "wc", "", "Lclmw", ""}, {"", "whoami", "", "", ""},
	} {
		tried = append(tried, policy.Entry(tc.name))
		for letter := '!'; letter <= '~'; letter++ {
			option := tc.before + tc.name + " -" + string(letter)
			isFlag, isNumber := strings.ContainsRune(tc.flags, letter), strings.ContainsRune(tc.numbers, letter)
			expectAllowed(t, shipped(), isFlag, option+tc.after)
			// The sign keeps the number apart from flags that are digits.
			expectAllowed(t, shipped(), isNumber, option+"+5"+tc.after)
			expectAllowed(t, shipped(), false, option+"/tmp/x"+tc.after, option+"zz"+tc.after)
		}
	}
	if list := policy.DefaultAllowlist(); !slices.Equal(tried, list) {
		t.Errorf("the default list is %q, but the options of %q were tried", list, tried)
	}
}

func TestOptionsWithTheirValueAttachedAreNotAllowed(t *testing.T) {
	expectAllowed(t, shipped(), false,
		"ss -Dx", "ss -D/tmp/x", "ss -tDx", "ss -e", "ss -te", "ls | sort -ofile", "ls | sort -nofile", "ls | sort -T/tmp", "ls | sort -rT/tmp",
		"ls | grep -f/etc/shadow x", "ls | grep -if/etc/shadow x", "ls | grep -P x", "ls | grep -iP x", "ls | grep -E x",
		"date -sx", "date -s1", "date -r/etc/shadow", "date -f/etc/shadow", "date -uf/etc/shadow", "date -ur/etc/shadow",
	)
}

// A repetition of repetitions made grep take a gigabyte.
func TestGrepSearchesPlainTextOnly(t *testing.T) {
	expectAllowed(t, shipped(), true, "ls | grep nginx", "ls | grep -F 'a b'", "ls | grep -i /var/log/x-1.2:3,4@5%6_7", "ls | grep 'a=b'")
	expectAllowed(t, shipped(), false,
		`ls | grep -E '((((x{1,255}){1,255}){1,255}){1,255})'`, `ls | grep '\(x\{1,255\}\)\{1,255\}'`, "ls | grep 'x*'", "ls | grep 'x+'",
		"ls | grep 'x?'", "ls | grep 'a|b'", "ls | grep '(a)'", "ls | grep '[a]'", "ls | grep 'x{2}'", `ls | grep 'a\b'`, "ls | grep ''",
		"ls | grep -F 'x*'",
	)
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
