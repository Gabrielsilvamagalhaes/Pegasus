package sshconfig

import (
	"slices"
	"testing"
)

func TestSplitLine(t *testing.T) {
	cases := []struct {
		line, keyword string
		arguments     []string
	}{
		{"", "", nil},
		{"  # Host web", "", nil},
		{"Host web db\r\n", "host", []string{"web", "db"}},
		{"\tHostName=10.0.0.1", "hostname", []string{"10.0.0.1"}},
		{"Port = 2222", "port", []string{"2222"}},
		{"IdentityFile \"~/my keys/id\"", "identityfile", []string{"~/my keys/id"}},
		{"IdentityFile '~/my keys/id' # work", "identityfile", []string{"~/my keys/id"}},
		{`User "a\"b"`, "user", []string{`a"b`}},
		{`User corp\ana`, "user", []string{`corp\ana`}},
		{"SetEnv A=b=c", "setenv", []string{"A=b=c"}},
		{"Host", "host", nil},
		{"Host web#1", "host", []string{"web#1"}},
	}
	for _, test := range cases {
		keyword, arguments := splitLine(test.line)
		if keyword != test.keyword || !slices.Equal(arguments, test.arguments) {
			t.Errorf("splitLine(%q) = %q, %q, want %q, %q", test.line, keyword, arguments, test.keyword, test.arguments)
		}
	}
}
