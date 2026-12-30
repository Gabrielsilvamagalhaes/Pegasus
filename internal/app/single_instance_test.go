package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/mcp/agentsocket"
)

// FakeRaisableWindow records what was asked of it, in order.
type FakeRaisableWindow struct{ Calls []string }

func (f *FakeRaisableWindow) Show() { f.Calls = append(f.Calls, "show") }

func (f *FakeRaisableWindow) Hide() { f.Calls = append(f.Calls, "hide") }

func (f *FakeRaisableWindow) UnMinimise() { f.Calls = append(f.Calls, "unminimise") }

func (f *FakeRaisableWindow) Focus() { f.Calls = append(f.Calls, "focus") }

func TestASecondLaunchRaisesTheMainWindow(t *testing.T) {
	raiser, window := &mainWindowRaiser{}, &FakeRaisableWindow{}
	options := applicationOptions(fstest.MapFS{}, raiser).SingleInstance
	if options == nil {
		t.Fatal("applicationOptions() lets two instances run")
	}
	raiser.watch(window)
	options.OnSecondInstanceLaunch(application.SecondInstanceData{})
	if want := []string{"unminimise", "focus"}; !slices.Equal(window.Calls, want) {
		t.Errorf("window calls = %v, want %v", window.Calls, want)
	}
}

func TestOnlyAHiddenWindowIsShownAgain(t *testing.T) {
	raiser, window := &mainWindowRaiser{}, &FakeRaisableWindow{}
	raiser.watch(window)
	raiser.hide()
	raiser.raise()
	raiser.raise()
	want := []string{"hide", "show", "unminimise", "focus", "unminimise", "focus"}
	if !slices.Equal(window.Calls, want) {
		t.Errorf("window calls = %v, want %v", window.Calls, want)
	}
}

func TestASecondLaunchBeforeTheWindowExistsDoesNothing(_ *testing.T) {
	(&mainWindowRaiser{}).hide()
	singleInstanceOptions(&mainWindowRaiser{}).OnSecondInstanceLaunch(application.SecondInstanceData{})
}

func TestTheInstanceIDIsTheProductIdentifier(t *testing.T) {
	config, err := os.ReadFile(filepath.Join("..", "..", "build", "config.yml"))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	id := singleInstanceOptions(&mainWindowRaiser{}).UniqueID
	if !strings.Contains(string(config), `productIdentifier: "`+id+`"`) {
		t.Errorf("UniqueID = %q, want the productIdentifier of build/config.yml", id)
	}
}

func TestTheInstanceIsClaimedBesideTheAgentSocket(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	got, bridge := instanceSocketPath(), agentsocket.DefaultPath()
	if filepath.Dir(got) != filepath.Dir(bridge) || got == bridge {
		t.Errorf("instanceSocketPath() = %q, want another file beside %q", got, bridge)
	}
}

func TestOnlyOneInstanceIsClaimedAtATime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "p", instanceSocketName)
	first, err := claimInstance(context.Background(), path)
	if err != nil {
		t.Fatalf("claimInstance() error = %v", err)
	}
	if _, err := claimInstance(context.Background(), path); !errors.Is(err, agentsocket.ErrAlreadyServing) {
		t.Errorf("second claimInstance() error = %v, want ErrAlreadyServing", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	next, err := claimInstance(context.Background(), path)
	if err != nil {
		t.Fatalf("claimInstance() after the first closed: error = %v", err)
	}
	_ = next.Close()
}

func TestAnInstanceThatCannotBeClaimedIsRefused(t *testing.T) {
	shared := t.TempDir()
	if err := os.Chmod(shared, 0o755); err != nil {
		t.Fatalf("Chmod() error = %v", err)
	}
	if claim, err := claimInstance(context.Background(), filepath.Join(shared, instanceSocketName)); err == nil {
		_ = claim.Close()
		t.Error("claimInstance() in a directory others can enter succeeded, want an error")
	}
}

func TestTheRefusalSaysWhy(t *testing.T) {
	if got := refusalMessage(agentsocket.ErrAlreadyServing); got != alreadyOpenMessage {
		t.Errorf("refusalMessage(ErrAlreadyServing) = %q, want %q", got, alreadyOpenMessage)
	}
	if got := refusalMessage(errors.New("disk full")); !strings.Contains(got, "disk full") {
		t.Errorf("refusalMessage() = %q, want it to carry the reason", got)
	}
}
