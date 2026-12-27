package policy

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

// maxTexts is how deep a text can be that a shell runs in a text.
const maxTexts = 8

var (
	assignment   = regexp.MustCompile(`^[A-Za-z_]\w*\+?=`)
	variableName = regexp.MustCompile(`^[A-Za-z_]\w*$`)
	// hookName is a variable whose value the shell runs by itself.
	hookName = regexp.MustCompile(`\b(?:PROMPT_COMMAND|PS[0-4]|R?PROMPT[2-4]?|RPS[12]|BASH_ENV|ZDOTDIR|(?:READ)?NULLCMD|BASHOPTS|SHELLOPTS|(?:precmd|preexec|periodic|chpwd|zshaddhistory|zshexit)(?:_functions)?)\b`)
	runsText = regexp.MustCompile(`^-[a-z]*c$`)
	// scriptOptions make a shell run its script in another way, and nothing else.
	scriptOptions = regexp.MustCompile(`^-[euvx]+$`)
)

var (
	// prefixWords come before a command, and closingWords alone.
	prefixWords  = strings.Fields("! { do elif else if then until while")
	closingWords = strings.Fields("done fi }")
	// quietWords are those of shellWords that run no text of their arguments or
	// from elsewhere, as long as there is no substitution in one.
	quietWords = strings.Fields(`
		: [ [[ bg break bye caller cd chdir continue declare dirs disown echo exit
		export false fg float getopts help integer kill local logout popd
		printf private pushd pushln pwd read readonly return set shift test times
		true type typeset ulimit umask unset wait whence where which`)
	// namingWords take the names of variables.
	namingWords = strings.Fields("declare export float getopts integer local printf private read readonly typeset unset")
	// lineRunners run a text, or what they read, as a command.
	lineRunners = strings.Fields("entr parallel rr rush script sem watch")
	// elsewhere are the programs that run their arguments in a container or on
	// another host.
	elsewhere     = strings.Fields("docker incus kubectl lxc mosh nerdctl podman ssh")
	searchRunners = strings.Fields("-exec -execdir -ok -okdir")
)

// MayHideCommand reports whether the line can run a command whose name is not in
// it: one that the shell puts together from variables, substitutions, patterns or
// quotes, or that is in a text or a file the shell reads as commands. InvokesOtherUser
// cannot find sudo there. When in doubt it does, also for syntax it does not know.
// Arguments may be anything.
//
// It does not look into programs: a script, or a program told to run something in a
// way of its own, is not hidden to it.
//
//	policy.MayHideCommand("a=s; b=udo; $a$b id") // true
//	policy.MayHideCommand("ls $HOME | wc -l") // false
func MayHideCommand(command string) bool {
	return hookName.MatchString(command) || !isReadable(command, maxTexts)
}

func isReadable(line string, depth int) bool {
	stages, isRead := readShellLine(line)
	return isRead && depth > 0 && !slices.ContainsFunc(stages, func(called stage) bool { return !called.isReadable(depth) })
}

// called leaves out the words and assignments in front of the command.
func (s stage) called() stage {
	for index, written := range s {
		isPrefix := written.isName() && slices.Contains(prefixWords, written.text)
		if !isPrefix && !assignment.MatchString(written.text) {
			return s[index:]
		}
	}
	return nil
}

func (s stage) isReadable(depth int) bool {
	called := s.called()
	if slices.ContainsFunc(s[:len(s)-len(called)], word.hasCode) {
		return false
	}
	switch {
	case len(called) == 0:
		return true
	case !called[0].isName():
		return false
	case slices.Contains(closingWords, called[0].text):
		return len(called) == 1
	case called[0].text == "for":
		return called.isLoop()
	default:
		return called.namesCommand(depth)
	}
}

// hasCode holds for a substitution that is only text here. The shell can still run
// it where it takes the text for a number or the name of a variable.
func (w word) hasCode() bool { return strings.ContainsAny(w.text, "$`") }

func (w word) isBuiltWord() bool { return w.isBuilt }

func (s stage) isLoop() bool {
	if len(s) < 2 || !s[1].isName() || !variableName.MatchString(s[1].text) {
		return false
	}
	return len(s) == 2 || s[2].isName() && s[2].text == "in"
}

// namesCommand judges a command and what that runs. Its first word may still be
// built, or quoted, when another command runs it.
func (s stage) namesCommand(depth int) bool {
	if !s[0].isName() || s[0].text == "{}" || slices.ContainsFunc(s[1:], word.isClosing) {
		return false
	}
	name, arguments := strings.ToLower(path.Base(s[0].text)), s[1:]
	if starter, isStarter := starters[name]; isStarter {
		return starter.isReadable(name, arguments, depth)
	}
	switch {
	case name == "eval":
		return arguments.isReadableText(depth)
	case slices.Contains(quietWords, name):
		return isQuiet(name, arguments)
	case isShell(name):
		return arguments.isReadableScript(depth)
	case name == "find":
		return arguments.isReadableSearch(depth)
	default:
		return !mayRunArguments(name, arguments)
	}
}

// isClosing holds for a "}" among arguments, which ends a group in zsh.
func (w word) isClosing() bool { return w.isName() && w.text == "}" }

// isReadableText judges the words that eval joins.
func (s stage) isReadableText(depth int) bool {
	return !slices.ContainsFunc(s, word.isBuiltWord) && isReadable(strings.Join(s.texts(), " "), depth-1)
}

func isQuiet(name string, arguments stage) bool {
	if name == "[[" && (len(arguments) == 0 || arguments[len(arguments)-1].text != "]]") {
		return false
	}
	if name == "echo" {
		return true
	}
	isNaming := slices.Contains(namingWords, name)
	return !slices.ContainsFunc(arguments, func(argument word) bool {
		variable, _, _ := strings.Cut(argument.text, "=")
		isUnknown := isNaming && name != "printf" && strings.Contains(variable, "*")
		return argument.hasCode() || isUnknown || name == "printf" && strings.HasPrefix(argument.text, "-v")
	})
}

// isReadableScript judges the arguments of a shell. A script is a file, which this
// package does not look into.
func (s stage) isReadableScript(depth int) bool {
	for len(s) > 0 && s[0].isName() && scriptOptions.MatchString(s[0].text) {
		s = s[1:]
	}
	if len(s) == 0 || s[0].isBuilt {
		return false
	}
	if runsText.MatchString(s[0].text) {
		// It takes more options before the text.
		return len(s) > 1 && !strings.HasPrefix(s[1].text, "-") && !strings.HasPrefix(s[1].text, "+") && s[1:2].isReadableText(depth)
	}
	return isScript(s[0].text)
}

// isReadableSearch judges the arguments of find. A word that the shell builds can
// be an option that runs something, unless it is the first place to search or the
// value of an option.
func (s stage) isReadableSearch(depth int) bool {
	for index := 0; index < len(s); index++ {
		if index > 0 && s[index].isBuilt && !isOption(s[index-1].text) {
			return false
		}
		if !slices.Contains(searchRunners, s[index].text) {
			continue
		}
		run := s[index+1:].upToSearchEnd()
		if len(run) == 0 || !run.namesCommand(depth) {
			return false
		}
		index += len(run)
	}
	return true
}

func (s stage) upToSearchEnd() stage {
	if end := slices.IndexFunc(s, func(w word) bool { return w.text == ";" || w.text == "+" }); end >= 0 {
		return s[:end]
	}
	return s
}

// mayRunArguments holds for the other words of the shell, and for the programs that
// run a part of their arguments, when one of those is built, is a text for a shell
// or is a shell without a script.
func mayRunArguments(name string, arguments stage) bool {
	if name == "." || slices.Contains(shellWords, name) || slices.Contains(lineRunners, name) {
		return true
	}
	if slices.Contains(elsewhere, name) || !slices.Contains(argumentRunners, name) {
		return false
	}
	texts := arguments.texts()
	for index, argument := range arguments {
		if argument.isBuilt || argument.hasCode() || runsUnreadText(texts[index:]) {
			return true
		}
	}
	return false
}
