package app

import (
	"context"
	"log/slog"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/approval"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemtray"
)

// codeTrayNotSaved is translated under errors in locales/en/tray.json.
const codeTrayNotSaved ErrorCode = "tray.not_saved"

const (
	hiddenNoticeTitle = "Pegasus is still running"
	hiddenNoticeText  = "Your sessions and the agent go on. Open or quit Pegasus from its icon in the system tray."
)

// TrayState is what the settings show about closing the window.
//
//	TrayState{IsAvailable: true, KeepsRunning: true}
type TrayState struct {
	// IsAvailable tells whether the desktop shows tray icons now. Without them,
	// closing the window quits, whatever the user chose.
	IsAvailable  bool `json:"isAvailable"`
	KeepsRunning bool `json:"keepsRunning"`
}

// closingSetting is the part of systemtray.ClosingSetting this service uses.
type closingSetting interface {
	KeepsRunning() bool
	SetKeepsRunning(ctx context.Context, keepsRunning bool) error
	TakeFirstTime(ctx context.Context) bool
}

// trayDesktop is the part of systemtray.Desktop this service uses.
type trayDesktop interface {
	ShowsIcons(ctx context.Context) bool
}

// TrayService decides whether Pegasus goes on in the system tray once its window is
// closed, and lets the user choose it (issue #41).
//
//	service := NewTrayService(setting, systemtray.Desktop{}, deps.notifier)
type TrayService struct {
	setting  closingSetting
	desktop  trayDesktop
	notifier approval.Notifier
}

// NewTrayService returns the service over what was saved and the desktop.
//
//	application.NewService(NewTrayService(setting, systemtray.Desktop{}, deps.notifier))
func NewTrayService(setting closingSetting, desktop trayDesktop, notifier approval.Notifier) *TrayService {
	return &TrayService{setting: setting, desktop: desktop, notifier: notifier}
}

func composeTray(deps *dependencies, database systemtray.Database) *TrayService {
	return NewTrayService(systemtray.NewClosingSetting(context.Background(), database), systemtray.Desktop{}, deps.notifier)
}

// TrayState returns what the settings show now.
//
//	state := service.TrayState(ctx)
func (s *TrayService) TrayState(ctx context.Context) TrayState {
	return TrayState{IsAvailable: s.desktop.ShowsIcons(ctx), KeepsRunning: s.setting.KeepsRunning()}
}

// SetKeepsRunning saves whether closing the window leaves Pegasus running.
//
//	err := service.SetKeepsRunning(ctx, false)
func (s *TrayService) SetKeepsRunning(ctx context.Context, keepsRunning bool) error {
	if err := s.setting.SetKeepsRunning(ctx, keepsRunning); err != nil {
		return &CodedError{Code: codeTrayNotSaved, Detail: err.Error()}
	}
	slog.Info("tray_keep_running_changed", "enabled", keepsRunning)
	return nil
}

// takesWindow tells whether closing the window hides it: only where an icon brings it
// back.
func (s *TrayService) takesWindow() bool {
	return s.setting.KeepsRunning() && s.desktop.ShowsIcons(context.Background())
}

// noteWindowHidden tells the user, the first time, that Pegasus did not quit.
func (s *TrayService) noteWindowHidden() {
	if s.setting.TakeFirstTime(context.Background()) {
		s.notifier.Notify(hiddenNoticeTitle, hiddenNoticeText)
	}
}
