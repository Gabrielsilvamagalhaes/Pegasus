package sshconfig

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// defaultPort is the one ssh uses for a host without a Port line.
const defaultPort = 22

// Entry is one host as ssh would reach it.
//
//	entry := sshconfig.Entry{Alias: "web", Address: "203.0.113.7", Port: 22, User: "deploy"}
type Entry struct {
	// Alias is the name the user types after "ssh".
	Alias   string
	Address string
	// Port is 0 when the file has something else than a number.
	Port int
	User string
	// IdentityFile is the first private key file named for the host, or empty.
	IdentityFile string
	// Proxy is the ProxyJump or ProxyCommand the host is reached through, or empty.
	Proxy string
}

// Account is what ssh takes from the user who runs it.
//
//	account := sshconfig.Account{Home: "/home/ana", User: "ana", LookupEnv: os.LookupEnv}
type Account struct {
	Home string
	// User is the login name of a host without a User line.
	User string
	// LookupEnv returns an environment variable, as os.LookupEnv does.
	LookupEnv func(name string) (string, bool)
}

// entryOf resolves an alias. As in ssh, the first value of a keyword counts.
func (a Account) entryOf(alias string, directives []directive) Entry {
	first := map[string]string{}
	for _, said := range directives {
		if _, known := first[said.keyword]; !known && said.scope.appliesTo(alias) {
			first[said.keyword] = said.value
		}
	}
	entry := Entry{Alias: alias, Address: alias, Port: defaultPort, User: a.User, Proxy: proxyOf(first)}
	if name := first["hostname"]; name != "" {
		entry.Address = strings.NewReplacer("%%", "%", "%h", alias, "%n", alias).Replace(name)
	}
	if user := first["user"]; user != "" {
		entry.User = user
	}
	if port, said := first["port"]; said {
		entry.Port, _ = strconv.Atoi(port)
	}
	entry.IdentityFile = a.identityFile(first["identityfile"], entry)
	return entry
}

func proxyOf(first map[string]string) string {
	for _, keyword := range []string{"proxyjump", "proxycommand"} {
		if proxy := first[keyword]; proxy != "" && !strings.EqualFold(proxy, "none") {
			return proxy
		}
	}
	return ""
}

// identityFile expands the tokens ssh knows for a key file, but leaves "~/",
// which Pegasus reads the same way.
func (a Account) identityFile(path string, entry Entry) string {
	if strings.EqualFold(path, "none") {
		return ""
	}
	path = strings.NewReplacer("%%", "%", "%d", a.Home, "%h", entry.Address, "%n", entry.Alias,
		"%p", strconv.Itoa(entry.Port), "%r", entry.User, "%u", a.User).Replace(path)
	return a.expandEnvironment(path)
}

var environmentVariable = regexp.MustCompile(`\$\{[^}]+\}`)

// expandEnvironment leaves a variable that is not set as it is written.
func (a Account) expandEnvironment(path string) string {
	return environmentVariable.ReplaceAllStringFunc(path, func(written string) string {
		if value, set := a.LookupEnv(written[2 : len(written)-1]); set {
			return value
		}
		return written
	})
}

func (a Account) expandHome(path string) string {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		return filepath.Join(a.Home, rest)
	}
	return path
}
