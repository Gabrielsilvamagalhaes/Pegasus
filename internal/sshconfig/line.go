package sshconfig

import "strings"

// splitLine returns the keyword of a line in lower case and its arguments, as
// OpenSSH reads them. A blank line and a comment have no keyword.
func splitLine(line string) (keyword string, arguments []string) {
	line = strings.TrimSpace(line)
	if line == "" || line[0] == '#' {
		return "", nil
	}
	end := strings.IndexAny(line, " \t=")
	if end < 0 {
		return strings.ToLower(line), nil
	}
	rest := strings.TrimLeft(line[end:], " \t")
	// One "=" may stand between the keyword and its arguments.
	rest = strings.TrimPrefix(rest, "=")
	return strings.ToLower(line[:end]), splitArguments(rest)
}

// splitArguments cuts at blanks outside quotes, up to a comment.
func splitArguments(text string) []string {
	arguments := []string{}
	for {
		text = strings.TrimLeft(text, " \t")
		if text == "" || text[0] == '#' {
			return arguments
		}
		var argument string
		argument, text = cutArgument(text)
		arguments = append(arguments, argument)
	}
}

func cutArgument(text string) (argument, rest string) {
	var read strings.Builder
	var quote byte
	for i := 0; i < len(text); i++ {
		character := text[i]
		switch {
		case character == '\\' && i+1 < len(text) && strings.IndexByte(`"'\`, text[i+1]) >= 0:
			i++
			read.WriteByte(text[i])
		case quote != 0 && character == quote:
			quote = 0
		case quote == 0 && (character == '"' || character == '\''):
			quote = character
		case quote == 0 && (character == ' ' || character == '\t'):
			return read.String(), text[i:]
		default:
			read.WriteByte(character)
		}
	}
	return read.String(), ""
}
