package chattest

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

// FakeStore keeps the chats in memory. Set Err to make it fail.
//
//	store := &chattest.FakeStore{}
type FakeStore struct {
	mu        sync.Mutex
	err       error
	summaries map[chat.ID]chat.Summary
	items     map[chat.ID]map[int]chat.Item
}

// FailWith makes every later call fail, or succeed again with nil.
//
//	store.FailWith(errors.New("disk full"))
func (f *FakeStore) FailWith(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.err = err
}

// Save implements chat.Store.
//
//	err := store.Save(ctx, summary, items)
func (f *FakeStore) Save(_ context.Context, summary chat.Summary, items []chat.Item) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	if f.summaries == nil {
		f.summaries, f.items = map[chat.ID]chat.Summary{}, map[chat.ID]map[int]chat.Item{}
	}
	if f.items[summary.ID] == nil {
		f.items[summary.ID] = map[int]chat.Item{}
	}
	f.summaries[summary.ID] = summary
	for _, item := range items {
		f.items[summary.ID][item.Position] = item
	}
	return nil
}

// List implements chat.Store.
//
//	earlier, err := store.List(ctx)
func (f *FakeStore) List(context.Context) ([]chat.Summary, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	latestFirst := func(a, b chat.Summary) int { return int(b.UpdatedAt - a.UpdatedAt) }
	return slices.SortedFunc(maps.Values(f.summaries), latestFirst), f.err
}

// Load implements chat.Store.
//
//	summary, items, err := store.Load(ctx, id)
func (f *FakeStore) Load(_ context.Context, id chat.ID) (chat.Summary, []chat.Item, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	summary, isKept := f.summaries[id]
	if f.err != nil || !isKept {
		return chat.Summary{}, nil, fmt.Errorf("chat %q: %w", id, chat.ErrUnknownChat)
	}
	byPosition := func(a, b chat.Item) int { return a.Position - b.Position }
	return summary, slices.SortedFunc(maps.Values(f.items[id]), byPosition), nil
}

// Delete implements chat.Store.
//
//	err := store.Delete(ctx, id)
func (f *FakeStore) Delete(_ context.Context, id chat.ID) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.summaries, id)
	delete(f.items, id)
	return f.err
}
