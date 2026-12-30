package systemtray_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
)

func TestADesktopWithoutASessionBusShowsNoIcons(t *testing.T) {
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "bus"))
	desktop := systemtray.Desktop{}
	if desktop.HasBus(t.Context()) || desktop.ShowsIcons(t.Context()) {
		t.Error("a bus that is not there answered")
	}
}
