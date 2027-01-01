package attachment_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

func text(t *testing.T, name string) attachment.Content {
	t.Helper()
	content, err := attachment.FromBytes(name, []byte(name))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func add(t *testing.T, shelf *attachment.Shelf, names ...string) []attachment.ID {
	t.Helper()
	var held []attachment.ID
	for _, name := range names {
		content := text(t, name)
		if err := shelf.Add(content, held); err != nil {
			t.Fatalf("Add(%q) error = %v", name, err)
		}
		held = append(held, content.ID)
	}
	return held
}

func TestShelfReturnsTheFilesInTheOrderOfTheMessage(t *testing.T) {
	shelf := &attachment.Shelf{}
	ids := add(t, shelf, "a", "b")
	got, err := shelf.Get([]attachment.ID{ids[1], ids[0]})
	if err != nil || got[0].Name != "b" || got[1].Name != "a" {
		t.Errorf("Get() = %+v, %v", got, err)
	}
	shelf.Remove(ids[0])
	if _, err := shelf.Get(ids); !errors.Is(err, attachment.ErrGone) {
		t.Errorf("Get() error = %v, want one that is gone", err)
	}
}

func TestShelfTakesTenFilesForAMessage(t *testing.T) {
	shelf := &attachment.Shelf{}
	var names []string
	for number := range attachment.MaxFiles {
		names = append(names, fmt.Sprint(number))
	}
	held := add(t, shelf, names...)
	if err := shelf.Add(text(t, "more"), held); !errors.Is(err, attachment.ErrTooMany) {
		t.Errorf("Add() error = %v, want too many", err)
	}
	if err := shelf.Add(text(t, "of another message"), nil); err != nil {
		t.Errorf("Add() error = %v", err)
	}
}

func TestShelfBoundsWhatAMessageHoldsInAll(t *testing.T) {
	shelf := &attachment.Shelf{}
	large := func(id attachment.ID) attachment.Content {
		return attachment.Content{File: attachment.File{ID: id}, Data: make([]byte, attachment.MaxBytes)}
	}
	held := []attachment.ID{"1", "2", "3"}
	for at, id := range held {
		if err := shelf.Add(large(id), held[:at]); err != nil {
			t.Fatalf("Add(%s) error = %v", id, err)
		}
	}
	if err := shelf.Add(text(t, "a"), held); !errors.Is(err, attachment.ErrTotalTooLarge) {
		t.Errorf("Add() error = %v, want too large together", err)
	}
}

func TestShelfKeepsTheLastSentFilesForAnotherTry(t *testing.T) {
	shelf := &attachment.Shelf{}
	ids := add(t, shelf, "a")
	sent, _ := shelf.Get(ids)
	shelf.NoteSent(sent)
	if again, err := shelf.Get(ids); err != nil || again[0].Name != "a" {
		t.Errorf("Get() of the sent = %+v, %v", again, err)
	}
	shelf.NoteSent(nil)
	if _, err := shelf.Get(ids); !errors.Is(err, attachment.ErrGone) {
		t.Errorf("Get() error = %v, want one that is gone", err)
	}
}

func TestShelfKeepsWhatCameBackLikeWhatWasNeverSent(t *testing.T) {
	shelf := &attachment.Shelf{}
	ids := add(t, shelf, "a")
	sent, _ := shelf.Get(ids)
	shelf.NoteSent(sent)
	shelf.NoteSent(nil)
	shelf.PutBack(sent)
	if back, err := shelf.Get(ids); err != nil || back[0].Name != "a" {
		t.Errorf("Get() = %+v, %v, want the file that came back", back, err)
	}
}
