package attachment

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

// passwordFiles match names that package transfer keeps back by their first dot.
var passwordFiles = []string{
	".env", ".env.*", "*.env", ".netrc", ".pgpass", ".my.cnf", ".git-credentials", ".htpasswd", ".vault-token", "shadow",
}

// privateKey matches the first line of a key of OpenSSH, OpenSSL, PGP or PuTTY.
var privateKey = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY( BLOCK)?-----|PuTTY-User-Key-File-\d`)

func isSecretName(name string) bool {
	lower := strings.ToLower(name)
	return transfer.IsCredentialName(name) || slices.ContainsFunc(passwordFiles, func(pattern string) bool {
		matched, _ := filepath.Match(pattern, lower)
		return matched
	})
}

func holdsPrivateKey(text []byte) bool { return privateKey.Match(text) }
