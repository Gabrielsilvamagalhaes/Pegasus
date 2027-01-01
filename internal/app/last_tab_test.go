package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
)

func TestATabOfTheLastTimeOpensAsTheUserLeftIt(t *testing.T) {
	desk := newSudoDesk(t)
	terminal := composeTerminalService(desk.deps)
	for _, isPrivate := range []bool{true, false} {
		last := LastTab{TabID: "tab-1", LastTab: session.LastTab{Directory: "/srv", Private: isPrivate}}
		id, err := terminal.OpenLastTab(t.Context(), desk.saved.ID, TerminalSize{Columns: 80, Rows: 24}, last)
		if err != nil {
			t.Fatal(err)
		}
		if got := desk.deps.agentSessions.IsKeptPrivate(id); got != isPrivate {
			t.Errorf("IsKeptPrivate() = %t, want %t", got, isPrivate)
		}
	}
	_, err := terminal.OpenLastTab(t.Context(), "gone", TerminalSize{Columns: 80, Rows: 24}, LastTab{})
	if coded := new(CodedError); !errors.As(err, &coded) {
		t.Errorf("OpenLastTab() error = %v for a host that is gone, want a coded one", err)
	}
}

func TestATabOfTheLastTimeAsksInItsOwnPlace(t *testing.T) {
	app := newSavedHostApp(t, 0)
	app.create(t)
	ctx, giveUp := context.WithCancel(t.Context())
	opened := make(chan error, 1)
	go func() {
		_, err := app.terminal.OpenLastTab(ctx, app.saved.ID, TerminalSize{Columns: 80, Rows: 24}, LastTab{TabID: "tab-3"})
		opened <- err
	}()
	if asked := receive(t, app.events.Asked); asked.TabID != "tab-3" {
		t.Errorf("question = %+v, want the tab that waits for it", asked)
	}
	giveUp()
	if err := receive(t, opened); err == nil {
		t.Error("OpenLastTab() opened a session that the user gave up on")
	}
	if waiting := app.vault.ListCredentialQuestions(); len(waiting) != 0 {
		t.Errorf("questions = %+v, want none after the user gave up", waiting)
	}
}
