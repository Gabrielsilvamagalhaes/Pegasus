package chat_test

import (
	"path/filepath"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
)

func TestTheDesktopTellsOfAnAnswerUntilTurnedOff(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), chat.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	setting := chat.NewNoticeSetting(t.Context(), database)
	if !setting.Enabled() {
		t.Error("Enabled() = false, want true by default")
	}
	if err := setting.SetEnabled(t.Context(), false); err != nil || setting.Enabled() {
		t.Errorf("SetEnabled(false) = %v and Enabled() = %t", err, setting.Enabled())
	}
	if chat.NewNoticeSetting(t.Context(), database).Enabled() {
		t.Error("Enabled() after a restart = true, want what was saved")
	}
}

func TestWithoutADatabaseTheDesktopStillTellsOfAnAnswer(t *testing.T) {
	setting := chat.NewNoticeSetting(t.Context(), sqlitedb.New("relative.db", chat.Migrations()))
	if err := setting.SetEnabled(t.Context(), false); err == nil || !setting.Enabled() {
		t.Errorf("SetEnabled() = %v and Enabled() = %t, want a failure that changes nothing", err, setting.Enabled())
	}
}
