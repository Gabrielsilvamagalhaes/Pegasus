package transfer_test

import (
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/transfer"
)

func TestAFolderCopyIsListedUntilItIsDismissed(t *testing.T) {
	copies, news := transfer.NewFolderCopies(), 0
	copies.OnChanged(func() { news++ })
	stops := 0
	progress := copies.Begin(transfer.FolderCopy{SessionID: "s1", Files: 2, Bytes: 10}, func() { stops++ })
	progress.At("a")
	progress.Read(4)
	progress.FileDone()
	shown := copies.List()[0]
	if shown.State != transfer.FolderCopying || shown.Current != "a" || shown.DoneBytes != 4 || shown.DoneFiles != 1 {
		t.Errorf("List() = %+v", shown)
	}
	copies.Dismiss(shown.ID)
	copies.Stop(shown.ID)
	if len(copies.List()) != 1 || stops != 1 {
		t.Errorf("a running copy was dismissed, or stopped %d times", stops)
	}
	progress.End(transfer.FolderStopped, true)
	copies.Stop(shown.ID)
	if shown = copies.List()[0]; shown.State != transfer.FolderStopped || !shown.IsUnsure || stops != 1 {
		t.Errorf("List() = %+v after %d stops, want it stopped once", shown, stops)
	}
	copies.Dismiss(shown.ID)
	if len(copies.List()) != 0 || news != 3 {
		t.Errorf("List() = %v after %d news, want none after 3", copies.List(), news)
	}
}

func TestANewFolderCopyTakesThePlaceOfTheLastOneOfItsTab(t *testing.T) {
	copies := transfer.NewFolderCopies()
	for number := range 40 {
		copies.Begin(transfer.FolderCopy{SessionID: session.ID(fmt.Sprint(number))}, nil).End(transfer.FolderCopied, false)
	}
	if listed := copies.List(); len(listed) != 32 || listed[0].SessionID != "8" {
		t.Errorf("List() has %d copies, want the newest 32", len(listed))
	}
	copies.Begin(transfer.FolderCopy{SessionID: "39"}, nil)
	if listed := copies.List(); len(listed) != 32 || listed[31].State != transfer.FolderCopying {
		t.Errorf("List() has %d copies, want the running one in place of the ended", len(listed))
	}
}
