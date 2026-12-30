package dictation

import (
	"regexp"
	"strings"
)

// maxNames keeps the prompt below the 224 tokens that Whisper takes: of a longer one it
// drops the beginning.
const maxNames = 20

// commonCommands are words that Whisper otherwise writes as it hears them, such as
// "get pool". It writes like the text it is given.
const commonCommands = "git pull, git push, branch main, docker compose up -d, kubectl get pods, " +
	"systemctl restart nginx, tail -f error.log, ls /var/log, port 8080."

// promptOf tells Whisper which words to expect: the names of the user's servers and
// common commands. It stays on this computer, as the voice does.
func promptOf(names []string) string {
	names = names[:min(len(names), maxNames)]
	if len(names) == 0 {
		return commonCommands
	}
	return strings.Join(names, ", ") + ". " + commonCommands
}

// soundMark is what Whisper writes for a sound that is no speech, such as [BLANK_AUDIO]
// or (music).
var soundMark = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|\*[^*]*\*`)

// spokenText returns what was said as one line, or "" when Whisper only noted sounds.
func spokenText(output string) string {
	text := strings.Join(strings.Fields(output), " ")
	if !strings.ContainsFunc(soundMark.ReplaceAllString(text, ""), isWordRune) {
		return ""
	}
	return text
}
