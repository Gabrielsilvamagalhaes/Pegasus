package app

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// LastTab is a tab that was there when Pegasus last ran, waiting to be connected.
//
//	last := LastTab{TabID: "tab-2", LastTab: session.LastTab{Directory: "/srv"}}
type LastTab struct {
	// TabID is the name the interface has for the tab. What the connection asks the user
	// carries it, so that it is asked inside that tab.
	TabID string `json:"tabId"`
	session.LastTab
}

type waitingTabKey struct{}

// waitingTab returns the tab whose connection ctx belongs to, or an empty text.
func waitingTab(ctx context.Context) string {
	tabID, _ := ctx.Value(waitingTabKey{}).(string)
	return tabID
}

// OpenLastTab is OpenSavedHost for a tab that was there when Pegasus last ran. One that
// the user kept from the agent stays so from the first moment of the session.
//
//	id, err := service.OpenLastTab(ctx, saved.ID, size, LastTab{TabID: "tab-2"})
func (t *TerminalService) OpenLastTab(
	ctx context.Context, id host.ID, size TerminalSize, last LastTab,
) (session.ID, error) {
	ctx = context.WithValue(ctx, waitingTabKey{}, last.TabID)
	opened, err := t.savedHosts.OpenAgain(ctx, id, ssh.WindowSize(size), last.LastTab)
	if err != nil {
		return "", codeError(err, terminalFailureCode)
	}
	if last.Private {
		t.privacy.KeepPrivacy(opened)
	}
	return opened, nil
}
