package policy_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

// The names are written out again on purpose: one that disappears from the
// package has to fail here.
var (
	builtinsAndReservedWords = strings.Fields(`
		alias autoload bg bind bindkey break builtin bye caller case cd chdir command
		compadd comparguments compcall compctl compdescribe compfiles compgen
		compgroups complete compopt compquote compset comptags comptry compvalues
		continue coproc declare dirs disable disown do done echotc echoti elif else
		emulate enable end esac eval exec exit export fc fg fi float for foreach
		function functions getln getopts hash hashinfo history if in integer jobs let
		limit local log logout mapfile mem nameref nocorrect noglob patdebug popd print
		printf private pushd pushln pwd r read readarray readonly rehash repeat return
		sched select set setopt shift shopt source suspend test then time times trap
		ttyctl typeset ulimit umask unalias unfunction unhash unlimit unset unsetopt
		until vared wait while zcompile zformat zle zmodload zparseopts zregexparse
		zstyle`)
	builtinsOfModules = strings.Fields(`
		cap chgrp chmod chown clone example getcap ln mkdir mv pcre_compile pcre_match
		pcre_study rm rmdir setcap sleep stat strftime sync syserror sysopen sysread
		sysseek syswrite zcurses zdelattr zf_chgrp zf_chmod zf_chown zf_ln zf_mkdir
		zf_mv zf_rm zf_rmdir zf_sync zftp zgdbmpath zgetattr zlistattr zprof zpty
		zselect zsetattr zsocket zstat zsystem ztcp ztie zuntie
		accept asort csv cut dsv enable_mypid fdflags finfo fltexpr getconf hello kv
		lcut mkfifo mktemp mypid necho ocut pathchk push realpath setpgid strptime tee
		template unlink`)
	builtinsThatOnlyPrint = strings.Fields(`
		basename cat dirname echo false head help id kill logname printenv seq true
		tty type uname whence where which whoami`)
	programsOfOtherUsers = strings.Fields(`
		capsh chpst chroot doas gksu gksudo gosu kdesu kdesudo ksu machinectl newgrp
		nsenter pkexec run0 runuser s6-setuidgid setpriv setuidgid sg su su-exec su-rs
		sudo sudo-rs sudo.ws sudoedit sudoedit-rs sudoedit.ws systemd-run unshare`)
	shellPrograms      = strings.Fields("ash bash bash-static csh dash fish ksh mksh pwsh rbash sash sh static-sh tcsh yash zsh zsh-static")
	runnersOfArguments = strings.Fields(`
		bwrap busybox chrt dbus-run-session docker entr env expect fakechroot
		fakeroot firejail flock gdb ionice kubectl ltrace nice nohup numactl
		parallel podman prlimit proot proxychains rlwrap screen script setarch
		setsid ssh start-stop-daemon stdbuf strace systemd-inhibit taskset
		timeout tini tmux toybox torsocks unbuffer valgrind watch xargs xvfb-run`)
)

func expectForGood(t *testing.T, isTaken bool, commands ...string) {
	t.Helper()
	for _, command := range commands {
		var refusal *policy.Refusal
		_, err := listing().WithLine(login, command)
		if isTaken && err != nil {
			t.Errorf("WithLine(%q) error = %v, want it taken", command, err)
		}
		if !isTaken && (!errors.As(err, &refusal) || refusal.FailureCode() != "policy.line_runs_other_text") {
			t.Errorf("WithLine(%q) error = %v, want policy.line_runs_other_text", command, err)
		}
	}
}

func TestWithLineRefusesEveryWordOfTheShell(t *testing.T) {
	for _, word := range slices.Concat(builtinsAndReservedWords, builtinsOfModules) {
		expectForGood(t, false, word+" x", strings.ToUpper(word), strings.ToUpper(word)+" x")
	}
	// The first two write to PATH, and so does the arithmetic of the others in zsh.
	expectForGood(t, false, "wait -p PATH", "zselect -a path -w 1", "test -t PATH++", "sleep PATH++")
}

func TestWithLineTakesTheBuiltinsThatOnlyPrint(t *testing.T) {
	for _, word := range builtinsThatOnlyPrint {
		expectForGood(t, true, word+" x y")
	}
}

func TestWithLineRefusesAnotherUser(t *testing.T) {
	for _, name := range programsOfOtherUsers {
		expectForGood(t, false, name, name+" x", strings.ToUpper(name)+" x", "nohup "+name+" x", "timeout -k 1 5 /usr/bin/"+name)
		// f76: no list of wrappers is complete, so any program may be one.
		expectForGood(t, false, "rlwrap "+name+" x", "fakeroot "+name+" x", "no-such-wrapper "+name+" x")
		expectForGood(t, true, "echo "+name)
	}
}

func TestWithLineTakesAShellOnlyWithAScript(t *testing.T) {
	for _, name := range shellPrograms {
		for _, called := range []string{name, "nohup " + name, "env -i /bin/" + name, "nice " + name + "5.2"} {
			expectForGood(t, false, called, called+" -c id", called+" -x a.sh", called+" +x a.sh", called+" +x -ic fc",
				called+" -- a.sh", called+" - a.sh", called+" /dev/stdin", called+" /tmp/../proc/self/fd/0", called+" ../../dev/tty")
			expectForGood(t, true, called+" a.sh", called+" dev/a.sh -x", called+" /srv/dev/a.sh", called+" ../a.sh +x")
		}
		expectForGood(t, true, "apt install "+name, "echo "+name+" -ic")
	}
}

// f76: the history holds what was approved for once.
func TestWithLineRefusesTheHistoryAsAScript(t *testing.T) {
	for _, file := range strings.Fields(`.bash_history .zsh_history .histfile .sh_history .history .zhistory .hist history .bash_history.old
		.zsh_history.bak .bash_history.1 .fish_history .BASH_HISTORY`) {
		expectForGood(t, false, "bash "+file, "bash ./"+file, "sh /home/deploy/"+file, "zsh ../deploy/"+file, "nohup bash x/../"+file, "bash .local/state/bash/"+file)
	}
	expectForGood(t, false, "parallel -a .bash_history", "make --file=.zsh_history", "at -f /root/.bash_history now")
	expectForGood(t, true, "bash prehistory", "bash history.sh", "npm run history", "cat .bash_history", "bash show-history.sh", "less history.txt")
}

// f76: a shell in the root finds /dev/stdin without the slash.
func TestWithLineRefusesTheTerminalAsAScriptWithoutTheSlash(t *testing.T) {
	for _, file := range strings.Fields("dev/stdin dev/stdout dev/stderr dev/tty dev/tty1 dev/fd/0 dev/pts/3 dev/console proc/self/fd/0 proc/thread-self/fd/0 proc/12/fd/0") {
		expectForGood(t, false, "bash "+file, "bash ./"+file, "bash .//"+file, "bash x/../"+file, "bash ../"+file, "bash /"+file, "nohup sh "+file)
	}
	expectForGood(t, true, "bash device/stdin", "bash process/a.sh", "bash dev/deploy.sh", "bash proc/a.sh")
}

func TestWithLineLooksBehindWhatRunsItsArguments(t *testing.T) {
	for _, runner := range runnersOfArguments {
		expectForGood(t, false, runner+" sudo x", runner+" x bash", runner+" nice zsh +x -ic r", strings.ToUpper(runner)+" su")
		expectForGood(t, true, runner+" make all", runner+" bash a.sh")
	}
}

// env -S cuts its value into words, so "-Sbash -ic fc" is bash with options.
func TestWithLineRefusesAValueThatEnvCutsIntoWords(t *testing.T) {
	expectForGood(t, false, "env -Sbash -ic fc", "env -iSsudo x", "env -S bash", "env --split-string=bash -ic fc", "env --s=sudo x", "nohup /usr/bin/env -Sbash")
	expectForGood(t, false, "bash-static -ic fc", "rlwrap bash -ic fc")
	expectForGood(t, true, "env -u SHELL make", "env --chdir=/srv make", "sort -S 5 x")
}
