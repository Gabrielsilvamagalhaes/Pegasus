package policy_test

import (
	"strings"
	"testing"
	"time"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

func expectOtherUser(t *testing.T, want bool, commands ...string) {
	t.Helper()
	for _, command := range commands {
		if got := policy.InvokesOtherUser(command); got != want {
			t.Errorf("InvokesOtherUser(%q) = %t, want %t", command, got, want)
		}
	}
}

func TestEveryProgramOfAnotherUserIsFound(t *testing.T) {
	for _, name := range programsOfOtherUsers {
		expectOtherUser(t, true, name, name+" x", "/usr/bin/"+name+" x", "./"+name, strings.ToUpper(name)+" x", "true;"+name,
			"nohup "+name+" x", "unknown-wrapper "+name+" x", "x=$("+name+" y)", "sh -c '"+name+" x'", `bash -c "`+name+` x"`)
	}
}

func TestAnotherUserIsFoundWhereverTheShellRunsIt(t *testing.T) {
	expectOtherUser(t, true,
		"env sudo x", "env A=1 sudo x", "nohup sudo x", "time sudo x", "ls | xargs sudo rm", "xargs -I{} sudo x", "find . -exec sudo rm {} +",
		"ls; sudo x", "ls;sudo x", "ls && sudo x", "ls&&sudo x", "ls || sudo x", "ls & sudo x", "ls | sudo tee x", "ls|sudo tee x", "ls |& sudo tee x",
		"ls\nsudo x", "ls\n\tsudo x", "\tsudo\tx", "ls\r\nsudo x", "sudo", "sudo\n", "sudo;", "sudo>x", "sudo<x", ">x sudo y",
		"$(sudo x)", "echo $(sudo x)", "echo \"$(sudo x)\"", "`sudo x`", "echo \"`sudo x`\"", "<(sudo x)", "cat <(sudo x)", "=(sudo x)",
		"(sudo x)", "{ sudo x; }", "{sudo,x}", "if sudo x; then y; fi", "! sudo x", "while sudo x; do y; done", "f() { sudo x; }",
		"A=1 sudo x", "A=sudo; $A x", "A=sudo", "alias a=sudo", "alias a='sudo x'", "eval sudo x", "eval 'sudo x'", "exec sudo x", "command sudo x",
		"cat <<E | sh\nsudo x\nE", "echo sudo x | sh", "echo sudo x|sh", "echo 'sudo x' > a.sh", "ls | grep sudo | sh", "$sudo x", "${SUDO} x",
		"${x:-sudo} y", "${x-sudo} y", "${x:-su} y", "${x+su} y", "${x:=su} y", "${x:?su}", "${:-su} -c y", "${x/a/su} y", "=sudo x",
		"sudo-rs x", "su-rs", "sudo.ws x", "sudoedit-rs /etc/hosts", "# sudo",
	)
}

func TestQuotesAndEscapesHideNoOtherUser(t *testing.T) {
	expectOtherUser(t, true,
		`'sudo' x`, `"sudo" x`, `s'u'do x`, `"su"do x`, `s""udo x`, `\sudo x`, `s\udo x`, "su\\\ndo x", `/usr/bin/s\udo x`, `s'u'"d"\o x`,
		`$'sudo' x`, `$'\x73udo' x`, `$'\163\165\144\157' x`, `$'s\u0075do' x`, `$"sudo" x`, `$"su"do x`, "$'su\\\ndo' x",
		`sh -c'sudo x'`, `sh -c"sudo x"`, `bash -lc 'sudo x'`, `sh -c "sh -c 'sudo x'"`, `echo -e 'sudo\x20x' | sh`, `printf 'sudo\nx' | sh`,
		"env -Ssudo x", "env -iSsudo x", "env -S'sudo x'", "env --split-string=sudo", "env -Ssu", "env '-S su x'",
	)
}

// What the shell completes is taken for a name when that can be the outcome.
func TestANameTheShellCompletesCountsWhenItCanBeOne(t *testing.T) {
	expectOtherUser(t, true,
		"/usr/bin/s?do x", "/usr/bin/sud* x", "/usr/bin/[s]udo x", "/usr/bin/[!a]udo x", "s{ud,}o x", "su{do,}", "${x}udo y", "$(printf s)udo y", "`echo s`udo y",
		"s${x}do y", "\"s$x\"do y", "s$(echo ud)o y", "/usr/bin/?udo", "/usr/bin/s(u|x)do x",
		"$(s${x}do y)", "echo $("+strings.Repeat("(", 100)+strings.Repeat(")", 100)+")",
	)
}

func TestOrdinaryCommandsInvokeNoOtherUser(t *testing.T) {
	expectOtherUser(t, false,
		"", " ", "ls", "ls -la /var/log", "make deploy", "rm -rf x; ls > y", "docker ps -a | grep web", "git commit -m 'fix the summary'",
		"cat /var/log/syslog | tail -5", "echo $HOME $1 \"$x\" ${y} `date`", "cat $file", "ls *", "ls *.log", "rm -rf ./build/*", "for f in *; do echo $f; done",
		"grep -r 'result' .", "npm run build && npm test", "visudo -c", "pseudo x", "sudoku", "sum x", "cat pseudo", "export SUDO_ASKPASS=x", "echo $SUDO_USER",
		"useradd x", "suspend", "ls sub/", "sort -u x", "du -sm x", "systemctl restart nginx", "user@su.example.com", "ls -lSh", "a.sudo", "sudo_x", "ls ~/issues", "echo [ok]", "[ -f x ] && ls", `echo "took ${t}s, ${n}g"`, "awk '{print $1}' x",
	)
}

// Programs that only print or look, called with plain words, run nothing.
func TestAReaderMayNameAnotherUser(t *testing.T) {
	expectOtherUser(t, false,
		"echo sudo", "echo 'sudo x'", "which sudo", "type su", "ls -l /usr/bin/sudo", "ls /etc | grep sudo", "systemctl is-active sudo", "id su",
		"cat /etc/pam.d/sudo", "whence sudo | wc -l", "du -sh sudo", "where sudo", "ls sudo | head sudo | tail sudo",
	)
	expectOtherUser(t, true,
		"echo $(sudo x)", "echo sudo > x", "echo sudo; ls", "ls | grep sudo > x", "echo sudo | sh", "echo sudo | tee x", "which sudo\n",
		"/tmp/echo sudo", "./ls sudo", "ECHO sudo", "e'cho' sudo", "help sudo && x",
		"ls | sort --compress-program=sudo", "ls | sort --compress-program sudo",
	)
}

// Neither half is a name, so only the joined line has one.
func TestALineEndTheShellDropsHidesNoOtherUser(t *testing.T) {
	expectOtherUser(t, true, "pk\\\nexec x", "run\\\nuser x", "$'pk\\\nexec' x")
}

// A sign in a substitution that opens something and never closes it.
func TestSignsThatCrossHideNoOtherUser(t *testing.T) {
	expectOtherUser(t, true, "s$(echo {)udo x", "s`echo {`udo x", "s${x+(}udo x", "pk$(echo '}')xec x")
}

// An agent chooses the text, and the gate reads it before anybody is asked.
func TestALongTextIsJudgedQuickly(t *testing.T) {
	for _, piece := range []string{"$(", "`", "${", "{", "s*", "\\", "$'\\x", "'", "$x", "s[", "-su"} {
		start := time.Now()
		policy.InvokesOtherUser(strings.Repeat(piece, 8*1024/len(piece)))
		if took := time.Since(start); took > 2*time.Second {
			t.Errorf("a text of %q took %s", piece, took)
		}
	}
}
