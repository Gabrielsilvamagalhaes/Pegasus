package approval_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
)

func TestNoticesAreOnUntilTurnedOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.db")
	setting := approval.NewNoticeSetting(t.Context(), openSettings(t, path))
	if !setting.Enabled() {
		t.Error("Enabled() = false, want true by default")
	}
	for _, wanted := range []bool{false, true, false} {
		if err := setting.SetEnabled(t.Context(), wanted); err != nil || setting.Enabled() != wanted {
			t.Errorf("SetEnabled(%t) = %v and Enabled() = %t", wanted, err, setting.Enabled())
		}
	}
	if approval.NewNoticeSetting(t.Context(), openSettings(t, path)).Enabled() {
		t.Error("Enabled() after a restart = true, want what was saved")
	}
}

// Without the answer the user still hears of the agent.
func TestAnUnreadableChoiceLeavesNoticesOn(t *testing.T) {
	setting := approval.NewNoticeSetting(t.Context(), openSettings(t, "relative.db"))
	if !setting.Enabled() {
		t.Error("Enabled() without a database = false, want true")
	}
	if err := setting.SetEnabled(t.Context(), false); err == nil || !setting.Enabled() {
		t.Errorf("SetEnabled() = %v and Enabled() = %t, want a failure that changes nothing", err, setting.Enabled())
	}
}
