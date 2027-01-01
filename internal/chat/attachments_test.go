package chat_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

func diskFiles() []attachment.Content {
	return []attachment.Content{
		{
			File:      attachment.File{ID: "1", Name: "disk.png", Kind: attachment.KindImage, Size: 3},
			MediaType: "image/png", Path: "/home/me/disk.png", Data: []byte("png"),
		},
		{File: attachment.File{ID: "2", Name: "a \"b\".pdf", Kind: attachment.KindPDF}, MediaType: "application/pdf", Data: []byte("pdf")},
		{File: attachment.File{ID: "3", Name: "app.log", Kind: attachment.KindText}, MediaType: "text/plain", Data: []byte("full")},
	}
}

func contentOf(t *testing.T, line []byte) []map[string]any {
	t.Helper()
	var sent struct {
		Message struct {
			Content []map[string]any `json:"content"`
		} `json:"message"`
	}
	if err := json.Unmarshal(line, &sent); err != nil {
		t.Fatal(err)
	}
	return sent.Message.Content
}

func TestMessageLineHasTheFilesBetweenThePlaceAndTheText(t *testing.T) {
	line, err := chat.MessageLine(chat.Message{Text: "/disk-check /var", Attachments: diskFiles()}, "disk-check", nil)
	if err != nil {
		t.Fatal(err)
	}
	got := contentOf(t, line)
	listed := `[{"name":"disk.png","kind":"image","local_path":"/home/me/disk.png"},` +
		`{"name":"a \"b\".pdf","kind":"pdf"},{"name":"app.log","kind":"text"}]`
	if text, _ := got[1]["text"].(string); !strings.HasSuffix(text, listed) {
		t.Errorf("list = %q, want %q at the end", text, listed)
	}
	want := []map[string]any{
		{"type": "image", "source": map[string]any{"type": "base64", "media_type": "image/png", "data": "cG5n"}},
		{"type": "document", "title": `a "b".pdf`, "source": map[string]any{"type": "base64", "media_type": "application/pdf", "data": "cGRm"}},
		{"type": "document", "title": "app.log", "source": map[string]any{"type": "text", "media_type": "text/plain", "data": "full"}},
		{"type": "text", "text": "/disk-check /var"},
	}
	if !reflect.DeepEqual(got[2:], want) {
		t.Errorf("blocks = %v, want %v", got[2:], want)
	}
}

func TestSendTakesFilesWithoutAText(t *testing.T) {
	f := newFixture(t)
	if err := f.chats.Send(context.Background(), chat.Message{Text: " ", Attachments: diskFiles()}); err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	now := f.waitFor(t, "end of the answer", isIdle)
	if now.Title != "disk.png" {
		t.Errorf("title = %q, want the name of the first file", now.Title)
	}
	if !strings.HasSuffix(now.Items[1].Text, "|image|document|document") {
		t.Errorf("the agent got %q, want the files and no text", now.Items[1].Text)
	}
	_, items, err := f.store.Load(context.Background(), now.ID)
	if err != nil || len(items[0].Attachments) != 3 || items[0].Attachments[0] != diskFiles()[0].File {
		t.Errorf("saved = %+v, %v", items, err)
	}
	if err := f.chats.Send(context.Background(), chat.Message{Text: " "}); !errors.Is(err, chat.ErrEmptyMessage) {
		t.Errorf("Send() error = %v, want an empty message", err)
	}
}

func TestRepositoryKeepsTheNamesOfTheFiles(t *testing.T) {
	chats := newRepository(t)
	files := chat.Attachments{diskFiles()[0].File, diskFiles()[1].File}
	save(t, chats, chat.Summary{ID: "c1"},
		chat.Item{Kind: chat.KindUser, Attachments: files}, chat.Item{Position: 1, Kind: chat.KindAgent})
	_, items, err := chats.Load(context.Background(), "c1")
	if err != nil || !reflect.DeepEqual(items[0].Attachments, files) || items[1].Attachments != nil {
		t.Errorf("Load() = %+v, %v", items, err)
	}
}

func TestAttachmentsScanRefusesWhatIsNoList(t *testing.T) {
	for _, stored := range []any{int64(1), "{"} {
		if err := new(chat.Attachments).Scan(stored); err == nil {
			t.Errorf("Scan(%v) gave no error", stored)
		}
	}
}
