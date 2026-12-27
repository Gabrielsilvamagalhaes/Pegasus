package policy

import (
	"path"
	"slices"
	"strings"
)

// shellWords are the builtins and reserved words of bash and zsh, without those
// that only read or print. Each can run text that is not in the line, such as
// the history, or change what a later line means: an alias, a variable, an
// option, the directory. An integration test compares them with real shells.
var shellWords = strings.Fields(`
	alias autoload bg bind bindkey break builtin bye case cd chdir command
	compadd comparguments compcall compctl compdescribe compfiles compgen
	compgroups complete compopt compquote compset comptags comptry compvalues
	continue coproc declare dirs disable disown do done echotc echoti elif else
	emulate enable end esac eval exec exit export fc fg fi float for foreach
	function functions getln getopts hash history if in integer jobs let limit
	local log logout mapfile nocorrect noglob popd print printf private pushd
	pushln r read readarray readonly rehash repeat return sched select set setopt
	shift shopt source suspend then time times trap ttyctl typeset ulimit umask
	unalias unfunction unhash unlimit unset unsetopt until vared while zcompile
	zformat zle zmodload zparseopts zregexparse zstyle`)

// otherUsers run a command with the rights of another user, which is a question
// of its own each time (issue #18).
var otherUsers = []string{"doas", "pkexec", "run0", "su", "sudo", "sudoedit"}

// shells run what they are fed, or their history, unless a script comes next.
var shells = []string{"ash", "bash", "csh", "dash", "fish", "ksh", "mksh", "rbash", "sh", "tcsh", "zsh"}

// runsOtherText reports whether the line can do something else each time it
// runs, without a file having changed. It looks past the first word too, because
// programs such as nohup and env run their arguments, and refuses more than it
// has to: upper case, or a shell that is only mentioned.
func (e Entry) runsOtherText() bool {
	words := strings.Fields(strings.ToLower(string(e)))
	if len(words) > 0 && slices.Contains(shellWords, words[0]) {
		return true
	}
	for index, word := range words {
		name := path.Base(word)
		hasScript := index+1 < len(words) && !strings.HasPrefix(words[index+1], "-")
		if slices.Contains(otherUsers, name) || slices.Contains(shells, name) && !hasScript {
			return true
		}
	}
	return false
}
