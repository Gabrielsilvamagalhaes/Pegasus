package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/agentsmd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
)

// FakeAgentsMDHosts lists itself.
type FakeAgentsMDHosts []host.Host

// List implements agentsmd.Hosts.
func (f FakeAgentsMDHosts) List(context.Context) ([]host.Host, error) { return f, nil }

// FakeFileManager remembers what it showed.
type FakeFileManager struct {
	Path   string
	IsFile bool
	Err    error
}

func (f *FakeFileManager) show(path string, isFile bool) error {
	f.Path, f.IsFile = path, isFile
	return f.Err
}

func newAgentsMDDesk(t *testing.T) (*AgentsMDService, *FakeFileManager) {
	t.Helper()
	desktop := &FakeFileManager{}
	store := agentsmd.NewStore(t.TempDir(), FakeAgentsMDHosts{{ID: "h1", Details: host.Details{Name: "web-1"}}})
	return NewAgentsMDService(store, desktop), desktop
}

func expectAgentsMDCode(t *testing.T, err error, want ErrorCode) {
	t.Helper()
	var coded *CodedError
	if !errors.As(err, &coded) || coded.Code != want {
		t.Errorf("error = %v, want code %q", err, want)
	}
}

func TestAgentsMDServiceSavesAndReads(t *testing.T) {
	service, _ := newAgentsMDDesk(t)
	empty, err := service.ReadAgentsMD(t.Context(), "h1")
	if err != nil || empty.Text != "" || empty.HostName != "web-1" {
		t.Fatalf("ReadAgentsMD() = %+v, %v; want an empty file", empty, err)
	}
	saved, err := service.SaveAgentsMD(t.Context(), "h1", "- No restarts.", empty.Version)
	if err != nil {
		t.Fatalf("SaveAgentsMD() error = %v", err)
	}
	if read, err := service.ReadAgentsMD(t.Context(), "h1"); err != nil || read != saved || read.Text != "- No restarts." {
		t.Errorf("ReadAgentsMD() = %+v, %v; want %+v", read, err, saved)
	}
	_, err = service.SaveAgentsMD(t.Context(), "h1", "other", empty.Version)
	expectAgentsMDCode(t, err, codeAgentsMDChanged)
}

func TestAgentsMDServiceNamesWhatIsWrong(t *testing.T) {
	service, desktop := newAgentsMDDesk(t)
	_, err := service.ReadAgentsMD(t.Context(), "gone")
	expectAgentsMDCode(t, err, codeAgentsMDNoHost)
	_, err = service.SaveAgentsMD(t.Context(), "h1", string(make([]byte, agentsmd.MaxBytes+1)), "")
	expectAgentsMDCode(t, err, codeAgentsMDTooLong)
	_, err = service.SaveAgentsMD(t.Context(), "h1", "\xff", "")
	expectAgentsMDCode(t, err, codeAgentsMDNotText)
	expectAgentsMDCode(t, service.ShowAgentsMD(t.Context(), "gone"), codeAgentsMDNoHost)
	desktop.Err = errors.New("no file manager")
	expectAgentsMDCode(t, service.ShowAgentsMD(t.Context(), "h1"), codeAgentsMDFolder)
}

func TestShowAgentsMDSelectsAFileThatCannotBeRead(t *testing.T) {
	service, desktop := newAgentsMDDesk(t)
	file, err := service.SaveAgentsMD(t.Context(), "h1", "rules", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file.Path, []byte("\xff"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := service.ShowAgentsMD(t.Context(), "h1"); err != nil || desktop.Path != file.Path || !desktop.IsFile {
		t.Errorf("ShowAgentsMD() = %v, showed %+v; want %s", err, desktop, file.Path)
	}
	if err := os.RemoveAll(filepath.Dir(file.Path)); err != nil {
		t.Fatal(err)
	}
}
