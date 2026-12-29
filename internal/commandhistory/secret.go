// Package commandhistory remembers the commands that the user ran on each saved
// host, for the terminal to suggest them. It keeps them in the application database
// and nowhere else, without those that may hold a secret.
package commandhistory

import (
	"regexp"
	"strings"
	"unicode"
)

// secretPatterns are the ways in which a command commonly carries a secret.
var secretPatterns = []*regexp.Regexp{
	// The name of what follows: PGPASSWORD=, --token, "Authorization: Bearer".
	regexp.MustCompile(`(?i)passw|passphrase|(^|[^a-z])pass([^a-z]|$)|sshpass|secret|token|credential|bearer|authorization|(api|access|private|auth|encryption)[-_]?key`),
	// https://user:password@server
	regexp.MustCompile(`://[^/\s]*:[^/\s]*@`),
	regexp.MustCompile(`(?i)\b(mysql|mariadb)\w*\b.*\s-p\S`),
	regexp.MustCompile(`(?i)\b(curl|wget|https?)\b.*\s(-\w*u|--user|--proxy-user)`),
	regexp.MustCompile(`(?i)\bredis-cli\b.*\s-a`),
	regexp.MustCompile(`(?i)\blogin\b.*\s-p`),
	regexp.MustCompile(`(?i)\bopenssl\b.*\s-(k|K)\b`),
	// The password comes from the same line.
	regexp.MustCompile(`\bsudo\s+(-\S+\s+)*-\w*S`),
	// The start of the keys of GitHub, Slack, AWS and others, and of a JSON web token.
	regexp.MustCompile(`\b(gh[a-z]_|github_pat_|glpat-|sk-|xox[a-z]-|AKIA|eyJ)`),
}

var keyLikeWord = regexp.MustCompile(`[A-Za-z0-9_+=-]{20,}`)

// longKey is from which length letters with digits count as a key in one case too.
const longKey = 32

// MayHoldSecret reports whether command looks like it carries a password, a token or
// a key. It rather takes a harmless command for one than the other way around.
//
//	commandhistory.MayHoldSecret("mysql -uroot -phunter2") // true
func MayHoldSecret(command string) bool {
	for _, pattern := range secretPatterns {
		if pattern.MatchString(command) {
			return true
		}
	}
	for _, word := range keyLikeWord.FindAllString(command, -1) {
		if looksRandom(word) {
			return true
		}
	}
	return false
}

func looksRandom(word string) bool {
	hasDigit := strings.ContainsFunc(word, unicode.IsDigit)
	hasUpper := strings.ContainsFunc(word, unicode.IsUpper)
	hasLower := strings.ContainsFunc(word, unicode.IsLower)
	return hasDigit && (hasUpper && hasLower || len(word) >= longKey && (hasUpper || hasLower))
}
