package mcp

import (
	"context"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/audit"
)

func (FakeFailingJournal) Describe(context.Context, audit.EntryID, string) error { return nil }

func (f *FakeAuditJournal) Describe(_ context.Context, _ audit.EntryID, text string) error {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.descriptions = append(f.descriptions, text)
	return nil
}
