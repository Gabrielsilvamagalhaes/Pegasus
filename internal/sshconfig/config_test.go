package sshconfig_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"reflect"
	"slices"
	"syscall"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sshconfig"
)

const configPath = "/home/ana/.ssh/config"

// FakeFiles holds the content of files by path. Reads counts the reads.
type FakeFiles struct {
	Contents map[string]string
	Reads    int
}

func (f *FakeFiles) ReadFile(name string) ([]byte, error) {
	f.Reads++
	content, found := f.Contents[name]
	if !found {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return []byte(content), nil
}

func (f *FakeFiles) Glob(pattern string) ([]string, error) {
	var found []string
	for _, name := range slices.Sorted(maps.Keys(f.Contents)) {
		matched, err := path.Match(pattern, name)
		if err != nil {
			return nil, err
		}
		if matched {
			found = append(found, name)
		}
	}
	return found, nil
}

func ana() sshconfig.Account {
	environment := map[string]string{"KEYS": "/keys"}
	return sshconfig.Account{Home: "/home/ana", User: "ana", LookupEnv: func(name string) (string, bool) {
		value, set := environment[name]
		return value, set
	}}
}

func entriesOf(t *testing.T, files map[string]string) []sshconfig.Entry {
	t.Helper()
	entries, err := sshconfig.New(configPath, &FakeFiles{Contents: files}, ana()).Entries(t.Context())
	if err != nil {
		t.Fatalf("Entries() error = %v", err)
	}
	return entries
}

func TestEntriesResolveAsInOpenSSH(t *testing.T) {
	plain := func(alias string) sshconfig.Entry {
		return sshconfig.Entry{Alias: alias, Address: alias, Port: 22, User: "ana"}
	}
	with := func(alias string, change func(*sshconfig.Entry)) sshconfig.Entry {
		entry := plain(alias)
		change(&entry)
		return entry
	}
	cases := map[string]struct {
		config string
		want   []sshconfig.Entry
	}{
		"empty": {"", []sshconfig.Entry{}},
		"every directive": {
			"Host web\n  HostName 203.0.113.7\n  Port 2222\n  User deploy\n  IdentityFile ~/.ssh/web\n",
			[]sshconfig.Entry{{Alias: "web", Address: "203.0.113.7", Port: 2222, User: "deploy", IdentityFile: "~/.ssh/web"}},
		},
		"defaults of ssh":          {"Host web\n", []sshconfig.Entry{plain("web")}},
		"several names, no repeat": {"Host web db\nHost web\n", []sshconfig.Entry{plain("web"), plain("db")}},
		"patterns are no hosts":    {"Host * web-? !db\nUser x\n", []sshconfig.Entry{}},
		"the first value wins": {
			"User first\nHost web\n  User second\n",
			[]sshconfig.Entry{with("web", func(e *sshconfig.Entry) { e.User = "first" })},
		},
		"defaults at the end": {
			"Host web\n  User own\nHost db\nHost *\n  User shared\n  Port 2200\n",
			[]sshconfig.Entry{
				with("web", func(e *sshconfig.Entry) { e.User, e.Port = "own", 2200 }),
				with("db", func(e *sshconfig.Entry) { e.User, e.Port = "shared", 2200 }),
			},
		},
		"excluded from a pattern": {
			"Host web db\nHost * !db\n  User shared\n",
			[]sshconfig.Entry{with("web", func(e *sshconfig.Entry) { e.User = "shared" }), plain("db")},
		},
		"tokens": {
			"Host web\n  HostName %h.example.com\n  User deploy\n  IdentityFile %d/.ssh/%r@%h\n",
			[]sshconfig.Entry{{Alias: "web", Address: "web.example.com", Port: 22, User: "deploy",
				IdentityFile: "/home/ana/.ssh/deploy@web.example.com"}},
		},
		"environment": {
			"Host a\n  IdentityFile ${KEYS}/a\nHost b\n  IdentityFile ${NONE}/b\n",
			[]sshconfig.Entry{
				with("a", func(e *sshconfig.Entry) { e.IdentityFile = "/keys/a" }),
				with("b", func(e *sshconfig.Entry) { e.IdentityFile = "${NONE}/b" }),
			},
		},
		"no key": {"Host web\n  IdentityFile none\n  IdentityFile ~/.ssh/other\n", []sshconfig.Entry{plain("web")}},
		"proxies": {
			"Host a\n  ProxyJump bastion\nHost b\n  ProxyCommand nc %h %p\nHost c\n  ProxyJump none\n",
			[]sshconfig.Entry{
				with("a", func(e *sshconfig.Entry) { e.Proxy = "bastion" }),
				with("b", func(e *sshconfig.Entry) { e.Proxy = "nc" }), plain("c"),
			},
		},
		"match": {
			"Host web\nMatch host web\n  User conditional\nMatch all\n  Port 2200\n",
			[]sshconfig.Entry{with("web", func(e *sshconfig.Entry) { e.Port = 2200 })},
		},
		"a port that is none": {
			"Host web\n  Port ssh\n", []sshconfig.Entry{with("web", func(e *sshconfig.Entry) { e.Port = 0 })},
		},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			if got := entriesOf(t, map[string]string{configPath: test.config}); !reflect.DeepEqual(got, test.want) {
				t.Errorf("Entries() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestIncludedFilesKeepTheScopeOfTheirLine(t *testing.T) {
	entries := entriesOf(t, map[string]string{
		configPath:                  "Include config.d/* ~/more /none\nHost web\n  Include web.conf\n  Port 2200\n",
		"/home/ana/.ssh/config.d/a": "Host a\n  User from-a\n",
		"/home/ana/.ssh/config.d/b": "Host b\n",
		"/home/ana/more":            "Host more\n",
		"/home/ana/.ssh/web.conf":   "User from-web\nHost other\n  User nobody\n",
	})
	want := []sshconfig.Entry{
		{Alias: "a", Address: "a", Port: 22, User: "from-a"}, {Alias: "b", Address: "b", Port: 22, User: "ana"},
		{Alias: "more", Address: "more", Port: 22, User: "ana"}, {Alias: "web", Address: "web", Port: 2200, User: "from-web"},
	}
	if !reflect.DeepEqual(entries, want) {
		t.Errorf("Entries() = %+v, want %+v", entries, want)
	}
}

func TestFilesThatIncludeEachOtherEnd(t *testing.T) {
	files := &FakeFiles{Contents: map[string]string{
		configPath: "Host web\nInclude *\n", "/home/ana/.ssh/b": "Include *\n", "/home/ana/.ssh/c": "Include *\n",
	}}
	entries, err := sshconfig.New(configPath, files, ana()).Entries(t.Context())
	if err != nil || len(entries) != 1 {
		t.Errorf("Entries() = %+v, %v, want web alone", entries, err)
	}
	if files.Reads > 256 {
		t.Errorf("read %d files, want at most 256", files.Reads)
	}
}

func TestEntriesFailures(t *testing.T) {
	missing := sshconfig.New(configPath, &FakeFiles{}, ana())
	if _, err := missing.Entries(t.Context()); !errors.Is(err, sshconfig.ErrNoConfig) {
		t.Errorf("Entries() without a file = %v, want ErrNoConfig", err)
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := missing.Entries(ended); !errors.Is(err, context.Canceled) {
		t.Errorf("Entries() after the end of the context = %v, want context.Canceled", err)
	}
}

func TestDiskFilesOpensRegularFilesOnly(t *testing.T) {
	pipe := t.TempDir() + "/config"
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := (sshconfig.DiskFiles{}).ReadFile(pipe); err == nil {
		t.Error("ReadFile() of a pipe succeeded, want an error")
	}
}

func ExampleConfig_Entries() {
	files := &FakeFiles{Contents: map[string]string{configPath: "Host web\n  HostName 203.0.113.7\n"}}
	entries, err := sshconfig.New(configPath, files, ana()).Entries(context.Background())
	fmt.Println(entries[0].Alias, entries[0].Address, err)
	// Output: web 203.0.113.7 <nil>
}
