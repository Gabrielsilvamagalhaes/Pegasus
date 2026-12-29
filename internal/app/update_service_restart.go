package app

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/update"
)

// RestartPegasus closes the window and starts the installed version. agreedSessions
// is how many sessions the user was told that this ends: with more of them live, an
// agent opened one meanwhile, nothing happens and the user is asked again.
//
//	err := service.RestartPegasus(state.ActiveSessions)
func (u *UpdateService) RestartPegasus(agreedSessions int) error {
	if phase := u.updater.Status().Phase; phase != update.PhaseInstalled {
		return &CodedError{Code: codeUpdateNotInstalled, Detail: fmt.Sprintf("phase %q, expected %q", phase, update.PhaseInstalled)}
	}
	if active := len(u.sessions.List()); active > agreedSessions {
		return &CodedError{
			Code:   codeUpdateMoreSessions,
			Detail: fmt.Sprintf("%d live sessions, expected at most %d", active, agreedSessions),
			Params: map[string]string{"count": strconv.Itoa(active)},
		}
	}
	if unsaved := u.window.UnsavedFiles(); unsaved > 0 {
		return &CodedError{
			Code: codeUpdateUnsavedFiles, Detail: fmt.Sprintf("%d files not saved, expected none", unsaved),
			Params: map[string]string{"count": strconv.Itoa(unsaved)},
		}
	}
	slog.Info("update_restart_confirmed")
	// First, because the window may close before ConfirmClose returns.
	u.isRestarting.Store(true)
	u.window.ConfirmClose()
	return nil
}

// wantsRestart tells Run that the window closed for a restart.
func (u *UpdateService) wantsRestart() bool { return u.isRestarting.Load() }

// replaceProcess runs the installed Pegasus in the place of this process, which
// must have given up the claim to be the only one. It returns only when that
// fails. replace is syscall.Exec.
func replaceProcess(replace func(path string, args, env []string) error) error {
	slog.Info("app_replaced")
	if err := replace(update.InstalledPath, []string{update.InstalledPath}, os.Environ()); err != nil {
		return fmt.Errorf("start %s after the update: %w", update.InstalledPath, err)
	}
	return nil
}
