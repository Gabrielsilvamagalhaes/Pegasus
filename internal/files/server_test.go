package files_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/files"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sftpchannel/sftpchanneltest"
)

const sessionID session.ID = "s1"

type requestHook func(kind sftpchanneltest.Request, path string) error

// FakeChannels opens channels to a fake server, a new one each time. That server works on
// the files of this computer: give it paths in a temporary directory only.
type FakeChannels struct {
	test      *testing.T
	onRequest requestHook
	err       error
	opened    []*sftpchannel.Client
}

func (f *FakeChannels) Open(ctx context.Context, _ session.ID) (*sftpchannel.Client, error) {
	if f.err != nil {
		return nil, f.err
	}
	server := &sftpchanneltest.FakeSFTPServer{OnRequest: f.onRequest}
	server.Start(f.test)
	client, err := sftpchannel.Start(ctx, server.Near)
	f.opened = append(f.opened, client)
	return client, err
}

func browse(t *testing.T, onRequest requestHook) *files.Browser {
	t.Helper()
	browser := files.NewBrowser(&FakeChannels{test: t, onRequest: onRequest})
	t.Cleanup(browser.Close)
	return browser
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, path, content string) string {
	t.Helper()
	must(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func expectContent(t *testing.T, path, want string) {
	t.Helper()
	if content, err := os.ReadFile(path); err != nil || string(content) != want {
		t.Errorf("%s = %q, %v; want %q", filepath.Base(path), content, err, want)
	}
}

// expectNames checks that nothing else, such as a part file, is in the folder.
func expectNames(t *testing.T, folder string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(folder)
	must(t, err)
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, want) {
		t.Errorf("the folder has %q, want %q", names, want)
	}
}

func expectCode(t *testing.T, err error, code string) map[string]string {
	t.Helper()
	var failure *files.Failure
	if !errors.As(err, &failure) || failure.FailureCode() != "files."+code {
		t.Fatalf("error = %v, want files.%s", err, code)
	}
	return failure.FailureParams()
}
