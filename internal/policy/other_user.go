package policy

import (
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// otherUsers run a command with other rights, those of another user as a rule, which
// is a question of its own each time (issue #18). They are all the package knows
// about that: the allowlist and the sudo gate of package mcp judge with
// InvokesOtherUser. A container that gets the disk of the host, as from docker with
// --privileged, and a login as root over ssh are not here.
var otherUsers = strings.Fields(`
	capsh chpst chroot doas gksu gksudo gosu kdesu kdesudo ksu machinectl newgrp
	nsenter pkexec run0 runuser s6-setuidgid setpriv setuidgid sg su su-exec su-rs
	sudo sudo-rs sudo.ws sudoedit sudoedit-rs sudoedit.ws systemd-run unshare`)

// readers take a name for a text or a file, and run nothing, whatever their
// arguments are. sort is not one: it has --compress-program.
var readers = strings.Fields(`
	basename cat dirname du echo grep head id ls systemctl tail type wc whence
	where which`)

// maxNesting is how deep expansions can be before nobody can tell what they say.
const maxNesting = 32

var (
	lineJoin = strings.NewReplacer("\\\n", "")
	// fallback is where the text of ${x:-sudo} starts, which has signs of a name
	// in front of it.
	fallback = regexp.MustCompile(`(\$\{[^{}\s:+=?-]*:?)[-+=?]`)
	// unquoted reads s'u'do and s\udo as the shell does, and spaced finds the
	// command in sh -c'sudo x' and in a text that has escapes of its own.
	unquoted = strings.NewReplacer(`\`, "", `'`, "", `"`, "")
	spaced   = strings.NewReplacer(`\`, " ", `'`, " ", `"`, " ")

	ansiText   = regexp.MustCompile(`\$'(?:[^'\\]|\\.)*'`)
	ansiEscape = regexp.MustCompile(`\\(?:x[0-9A-Fa-f]{1,2}|u[0-9A-Fa-f]{1,4}|U[0-9A-Fa-f]{1,8}|[0-7]{1,3})`)
	variable   = regexp.MustCompile(`\$(?:\w+|[?!@*#$-])`)
	// innermost is a substitution, or a list or group of a pattern, without
	// another in it. crossed is for signs that open one and never close it.
	innermost = regexp.MustCompile("\\$?\\{[^(){}`]*\\}|\\$?\\([^(){}`]*\\)|`[^(){}`]*`")
	crossed   = regexp.MustCompile("\\$?\\{[^{}]*\\}|\\$?\\([^()]*\\)|`[^`]*`")

	nameInText    = regexp.MustCompile(`[A-Za-z0-9_.+-]+`)
	patternInText = regexp.MustCompile(`[A-Za-z0-9_.+*?\[\]^!-]+`)
	letter        = regexp.MustCompile(`[A-Za-z]`)
)

// InvokesOtherUser reports whether the command can run a program with the rights
// of another user, such as sudo: directly, by its path, through any other
// program, in a pipeline, a substitution or a quoted script. When in doubt it
// does. Only plain calls of programs that just read or print may name one.
//
// It sees the text and nothing else. A name that comes out of an alias, a
// function, a script or an encoded text is not in it. MayHideCommand holds for a
// line that puts a name together in a way of the shell.
//
//	policy.InvokesOtherUser("ls && sudo reboot") // true
//	policy.InvokesOtherUser("ls /etc | grep sudo") // false
func InvokesOtherUser(command string) bool {
	if onlyReads(command) {
		return false
	}
	text := lineJoin.Replace(ansiText.ReplaceAllStringFunc(command, decodeANSI))
	text = fallback.ReplaceAllString(text, "$1 ")
	return namesOtherUser(unquoted.Replace(text)) || namesOtherUser(spaced.Replace(text)) ||
		// Before the quotes go, which can end the name of a variable: "s$x"do.
		expandsToOtherUser(unquoted.Replace(variable.ReplaceAllString(text, "*")))
}

func onlyReads(command string) bool {
	stages, isPlain := parsePipeline(command)
	return isPlain && !slices.ContainsFunc(stages, func(called stage) bool {
		return called[0].isQuoted || !slices.Contains(readers, called[0].text)
	})
}

func namesOtherUser(text string) bool {
	return slices.ContainsFunc(nameInText.FindAllString(text, -1), func(name string) bool {
		name = strings.ToLower(name)
		return slices.Contains(otherUsers, name) || strings.HasPrefix(name, "-") && endsInOtherUser(name)
	})
}

// endsInOtherUser finds the value of an option written right after it, as in
// "env -Ssudo". A short name only counts after an S or a c, or "du -su" had one.
func endsInOtherUser(option string) bool {
	return slices.ContainsFunc(otherUsers, func(name string) bool {
		before, isEnd := strings.CutSuffix(option, name)
		return isEnd && (len(name) > 2 || strings.HasSuffix(before, "s") || strings.HasSuffix(before, "c"))
	})
}

// expandsToOtherUser takes whatever the shell computes for any text, and asks
// whether the letters around it leave room for a name.
func expandsToOtherUser(text string) bool {
	for range maxNesting {
		if slices.ContainsFunc(patternInText.FindAllString(text, -1), canBeOtherUser) {
			return true
		}
		expanded := innermost.ReplaceAllString(text, "*")
		if expanded == text {
			expanded = crossed.ReplaceAllString(text, "*")
		}
		if expanded == text {
			return false
		}
		text = expanded
	}
	return true
}

// canBeOtherUser wants two letters of the name itself: "${seconds}s" is no doas.
func canBeOtherUser(pattern string) bool {
	if !strings.ContainsAny(pattern, "*?[") || len(letter.FindAllString(pattern, 2)) < 2 {
		return false
	}
	pattern = strings.ReplaceAll(strings.ToLower(pattern), "[!", "[^")
	return slices.ContainsFunc(otherUsers, func(name string) bool {
		isMatch, err := path.Match(pattern, name)
		return isMatch && err == nil
	})
}

// decodeANSI returns the text in $'...', where \x73 is an s.
func decodeANSI(quoted string) string {
	text := strings.TrimSuffix(strings.TrimPrefix(quoted, "$'"), "'")
	return ansiEscape.ReplaceAllStringFunc(text, func(escape string) string {
		digits, base := escape[1:], 8
		if strings.IndexByte("xuU", digits[0]) >= 0 {
			digits, base = digits[1:], 16
		}
		code, err := strconv.ParseInt(digits, base, 32)
		if err != nil {
			return " "
		}
		return string(rune(code))
	})
}
