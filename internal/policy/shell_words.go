package policy

import (
	"path"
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

// otherUsers run a command with the rights of another user, which is a question
// of its own each time (issue #18).
var otherUsers = []string{"doas", "pkexec", "run0", "runuser", "su", "sudo", "sudoedit"}

// shells run what they are fed, or their history, unless a script comes next.
var shells = []string{"ash", "bash", "csh", "dash", "fish", "ksh", "mksh", "rbash", "sh", "tcsh", "zsh"}

// argumentRunners run the program that is named somewhere in their arguments.
var argumentRunners = strings.Fields(`
	busybox chroot chrt dbus-run-session docker entr env firejail flock ionice
	kubectl ltrace nice nohup nsenter numactl parallel podman prlimit screen script
	setarch setpriv setsid ssh stdbuf strace systemd-inhibit systemd-run taskset
	timeout tmux toybox unbuffer unshare watch xargs`)

// runsOtherText reports whether the line can do something else each time it
// runs, without a file having changed, or change what a later line means. The
// entry has to be plain. Upper case is refused as well: a file system may not
// tell it apart. Which argument of a runner is the program depends on its
// options, so each of them is taken for it.
func (e Entry) runsOtherText() bool {
	words := strings.Fields(string(e))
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
	case slices.Contains(otherUsers, name):
		return true
	case name == "env":
		return slices.ContainsFunc(arguments, isSplitByEnv)
	case slices.Contains(shells, strings.TrimRight(name, "0123456789.-")):
		return len(arguments) == 0 || !isScript(arguments[0])
	default:
		return false
	}
}

// isSplitByEnv holds for the option of env that cuts its value into words, as in
// "env -Sbash -ic fc". No other option of env has a capital S or starts with --s.
func isSplitByEnv(argument string) bool {
	if strings.HasPrefix(argument, "--") {
		return strings.HasPrefix(argument, "--s")
	}
	return strings.HasPrefix(argument, "-") && strings.Contains(argument, "S")
}

// isScript refuses any option, because a shell takes +x as well as -x, and what
// can stand for the terminal, such as /dev/stdin.
func isScript(argument string) bool {
	if strings.HasPrefix(argument, "-") || strings.HasPrefix(argument, "+") {
		return false
	}
	file := path.Clean(argument)
	if !strings.HasPrefix(file, "/") && !strings.HasPrefix(file, "../") {
		return true
	}
	fromRoot := strings.TrimLeft(file, "./")
	return !strings.HasPrefix(fromRoot, "dev/") && !strings.HasPrefix(fromRoot, "proc/")
}
