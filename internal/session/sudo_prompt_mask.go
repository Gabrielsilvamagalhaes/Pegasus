package session

import (
	"slices"
	"strings"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// maskedText stands for a secret in what the agent reads.
const maskedText = "***"

// typedPasswords are the sudo passwords that Pegasus typed in one session. They
// stay in memory until it ends, only to be taken out of what its agent reads. That
// is the second barrier, for a password that something else than sudo has read. It
// finds the password as it is, and not one that was encoded or cut in pieces
// (docs/adr/0001). The mutex of the terminal guards them.
type typedPasswords struct {
	values [][]byte
	// isWiped is set once there were some and nothing can be compared anymore.
	isWiped bool
}

func (p *typedPasswords) add(password vault.Secret) {
	isSame := func(value []byte) bool { return string(value) == string(password) }
	if !slices.ContainsFunc(p.values, isSame) {
		p.values = append(p.values, []byte(password))
	}
}

// mask returns nothing after wipe: a report can still be on its way then, and its
// session is gone.
func (p *typedPasswords) mask(text string) string {
	if p.isWiped {
		return ""
	}
	for _, value := range p.values {
		text = strings.ReplaceAll(text, string(value), maskedText)
	}
	return text
}

func (p *typedPasswords) areIn(text string) bool {
	return slices.ContainsFunc(p.values, func(value []byte) bool { return strings.Contains(text, string(value)) })
}

func (p *typedPasswords) wipe() {
	for _, value := range p.values {
		clear(value)
	}
	p.isWiped, p.values = p.isWiped || len(p.values) > 0, nil
}
