package policy

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"
)

// shellWords are the builtins and reserved words of bash and zsh. Many of them
// can run text that is not in the line, such as the history, or change what a
// later line means: an alias, a variable, an option, the directory. None may be
// allowed for good unless printingWords has it too. An integration test compares
// them with real shells.
var shellWords = strings.Fields(`
	alias autoload bg bind bindkey break builtin bye caller case cd chdir command
	compadd comparguments compcall compctl compdescribe compfiles compgen
	compgroups complete compopt compquote compset comptags comptry compvalues
	continue coproc declare dirs disable disown do done echo echotc echoti elif
	else emulate enable end esac eval exec exit export false fc fg fi float for
	foreach function functions getln getopts hash hashinfo help history if in
	integer jobs kill let limit local log logout mapfile mem nameref nocorrect
	noglob patdebug popd print printf private pushd pushln pwd r read readarray
	readonly rehash repeat return sched select set setopt shift shopt source
	suspend test then time times trap true ttyctl type typeset ulimit umask unalias
	unfunction unhash unlimit unset unsetopt until vared wait whence where which
	while zcompile zformat zle zmodload zparseopts zregexparse zstyle`)

// moduleWords are the builtins that zmodload adds to zsh, and those of the
// examples that enable -f adds to bash. Some have the name of a program, and the
// text of a line does not tell which of the two runs.
var moduleWords = strings.Fields(`
	cap chgrp chmod chown clone example getcap ln mkdir mv pcre_compile pcre_match
	pcre_study rm rmdir setcap sleep stat strftime sync syserror sysopen sysread
	sysseek syswrite zcurses zdelattr zf_chgrp zf_chmod zf_chown zf_ln zf_mkdir
	zf_mv zf_rm zf_rmdir zf_sync zftp zgdbmpath zgetattr zlistattr zprof zpty
	zselect zsetattr zsocket zstat zsystem ztcp ztie zuntie
	accept asort basename cat csv cut dirname dsv enable_mypid fdflags finfo
	fltexpr getconf head hello id kv lcut logname mkfifo mktemp mypid necho ocut
	pathchk printenv push realpath seq setpgid strptime tee template tty uname
	unlink whoami`)

// printingWords are the only words of the two lists that may be allowed for
// good. They print and have no option that sets anything, in the manual and in
// the source of both shells. kill sends a signal and leaves the shell as it is.
//
// A word is not here when in doubt. test and sleep only seem to belong: zsh
// evaluates the operand of "test -t PATH++", and of sleep in zsh/sleep, as
// arithmetic, which writes to PATH (issue #15).
var printingWords = strings.Fields(`
	echo false help kill true type whence where which
	basename cat dirname head id logname printenv seq tty uname whoami`)

// shells run what they are fed, or their history, unless a script comes next.
var shells = strings.Fields("ash bash bash-static csh dash fish ksh mksh pwsh rbash sash sh static-sh tcsh yash zsh zsh-static")

// argumentRunners run the program that is named somewhere in their arguments.
// InvokesOtherUser does not need them: it takes every program for one.
var argumentRunners = strings.Fields(`
	bwrap busybox catchsegv cgexec chronic chrt choom cpulimit
	dbus-launch dbus-run-session distrobox docker doppler entr env eatmydata expect
	fakechroot fakeroot faketime firejail flatpak flock gdb hyperfine incus ionice
	kubectl linux32 linux64 logsave ltrace lxc mosh mpirun nerdctl nice nohup
	numactl parallel perf podman poetry pipenv prlimit proot proxychains
	proxychains4 qemu-user rlwrap rr rush runcon runit sandbox schroot screen script
	sem setarch setlock setsid softlimit srun ssh sshpass start-stop-daemon
	stdbuf strace systemd-cat systemd-inhibit systemd-nspawn taskset
	timelimit timeout tini tmux torify torsocks toybox trickle tsocks unbuffer
	uv valgrind watch watchexec winpty with-contenv xargs xvfb-run zellij`)

var (
	// historyFile is where a shell keeps the lines that ran before, also those
	// approved for once (f76): the names the shells use, and those people give
	// HISTFILE, with the endings of a copy.
	historyFile = regexp.MustCompile(`(?i)(?:^|[._-])z?(?:history|histfile|hist)(?:\.(?:old|bak|new|orig|[0-9]+))?$`)
	// terminalFile is what can stand for the terminal, seen from the root.
	terminalFile = regexp.MustCompile(`^(?:dev/(?:std|fd|tty|pts|ptmx|console)|proc/(?:self|thread-self|[0-9]+)(?:/|$))`)
)

// runsOtherText reports whether the line can do something else each time it
// runs, without a file having changed, or change what a later line means. The
// entry has to be plain. Upper case is refused as well: a file system may not
// tell it apart. Which argument of a runner is the program depends on its
// options, so each of them is taken for it.
func (e Entry) runsOtherText() bool {
	words := strings.Fields(string(e))
	if InvokesOtherUser(string(e)) || feedsHistory(words) {
		return true
	}
	name := strings.ToLower(words[0])
	isBuiltin := slices.Contains(shellWords, name) || slices.Contains(moduleWords, name)
	if isBuiltin && !slices.Contains(printingWords, name) || runsUnreadText(words) {
		return true
	}
	if !slices.Contains(argumentRunners, name) {
		return false
	}
	for index := range words {
		if runsUnreadText(words[index:]) {
			return true
		}
	}
	return false
}

// runsUnreadText judges a program, which is the first word, with its arguments.
func runsUnreadText(called []string) bool {
	name, arguments := strings.ToLower(path.Base(called[0])), called[1:]
	switch {
	case name == "env":
		return slices.ContainsFunc(arguments, isSplitByEnv)
	case isShell(name):
		return len(arguments) == 0 || !isScript(arguments[0])
	default:
		return false
	}
}

// isShell also takes the names that carry a version, such as bash5.2.
func isShell(name string) bool {
	return slices.Contains(shells, strings.TrimRight(name, "0123456789.-"))
}

// isSplitByEnv holds for the option of env that cuts its value into words, as in
// "env -Sbash -ic fc". No other option of env has a capital S or starts with --s.
func isSplitByEnv(argument string) bool {
	if strings.HasPrefix(argument, "--") {
		return strings.HasPrefix(argument, "--s")
	}
	return strings.HasPrefix(argument, "-") && strings.Contains(argument, "S")
}

// feedsHistory holds for any program that gets a history file and is not known to
// just read it, as in "parallel -a .bash_history".
func feedsHistory(called []string) bool {
	return !slices.Contains(readers, called[0]) && slices.ContainsFunc(called[1:], func(argument string) bool {
		_, value, _ := strings.Cut(argument, "=")
		file := cmp.Or(value, argument)
		return strings.ContainsAny(file, "./") && historyFile.MatchString(path.Base(file))
	})
}

// isScript refuses any option, because a shell takes +x as well as -x, what can
// stand for the terminal, such as /dev/stdin, and the history. The directory a
// line runs in can be the root, so dev/stdin is that too.
func isScript(argument string) bool {
	if strings.HasPrefix(argument, "-") || strings.HasPrefix(argument, "+") {
		return false
	}
	file := path.Clean(argument)
	fromRoot := strings.TrimLeft(file, "./")
	if terminalFile.MatchString(fromRoot) || historyFile.MatchString(path.Base(file)) {
		return false
	}
	if !strings.HasPrefix(file, "/") && !strings.HasPrefix(file, "../") {
		return true
	}
	return !strings.HasPrefix(fromRoot, "dev/") && !strings.HasPrefix(fromRoot, "proc/")
}
