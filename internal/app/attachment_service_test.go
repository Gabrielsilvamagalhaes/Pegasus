package app

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/chat"
)

const pngStart = "\x89PNG\r\n\x1a\n"

// attachFiles writes files in a folder of the test and returns their paths.
func attachFiles(t *testing.T, contents map[string]string) func(name string) string {
	t.Helper()
	folder := t.TempDir()
	for name, content := range contents {
		if err := os.WriteFile(filepath.Join(folder, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return func(name string) string { return filepath.Join(folder, name) }
}

func TestChooseAttachmentsKeepsWhatFitsAndSaysWhyTheRestDoesNot(t *testing.T) {
	path := attachFiles(t, map[string]string{
		"disk.png": pngStart, "app.log": "full", "id_rsa": "x", "large.log": strings.Repeat("a", attachment.MaxTextBytes+1),
	})
	dialog := &FakeFileDialogs{Files: []string{path("disk.png"), path("id_rsa"), path("large.log"), path("gone"), path("app.log")}}
	shelf := &attachment.Shelf{}
	outcome, err := NewAttachmentService(shelf, dialog, nil, nil).ChooseAttachments(nil)
	if err != nil || len(outcome.Files) != 2 {
		t.Fatalf("ChooseAttachments() = %+v, %v", outcome, err)
	}
	image, log := outcome.Files[0], outcome.Files[1]
	if image.Preview != "data:image/png;base64,iVBORw0KGgo=" || log.Preview != "" || log.Name != "app.log" {
		t.Errorf("files = %+v", outcome.Files)
	}
	want := []AttachmentRefusal{
		{Name: "id_rsa", Reason: "secret"}, {Name: "large.log", Reason: "text_too_large", Size: attachment.MaxTextBytes + 1},
		{Name: "gone", Reason: "unusable"},
	}
	if !reflect.DeepEqual(outcome.Refusals, want) {
		t.Errorf("refusals = %+v, want %+v", outcome.Refusals, want)
	}
	if kept, err := shelf.Get([]attachment.ID{log.ID}); err != nil || kept[0].Path != path("app.log") {
		t.Errorf("on the shelf = %+v, %v", kept, err)
	}
}

func TestAttachPastedStopsAtTheLimitOfAMessage(t *testing.T) {
	service := NewAttachmentService(&attachment.Shelf{}, nil, nil, nil)
	held := make([]attachment.ID, attachment.MaxFiles-1)
	outcome := service.AttachPasted([]PastedFile{{Name: "a", Data: []byte("a")}, {Name: "b", Data: []byte("b")}}, held)
	if len(outcome.Files) != 1 || !reflect.DeepEqual(outcome.Refusals, []AttachmentRefusal{{Name: "b", Reason: "too_many"}}) {
		t.Errorf("AttachPasted() = %+v", outcome)
	}
}

func TestADropWaitsForTheInterfaceAndCountsOnce(t *testing.T) {
	path := attachFiles(t, map[string]string{"app.log": "full"})
	var told []any
	service := NewAttachmentService(&attachment.Shelf{}, nil, nil, func(name string, data ...any) bool {
		told = append(append(told, name), data...)
		return true
	})
	service.noteDrop(nil)
	service.noteDrop([]string{path("app.log")})
	if len(told) != 2 || told[0] != chatFilesDropped {
		t.Fatalf("events = %v, want one drop", told)
	}
	id, _ := told[1].(string)
	if got := service.AttachDropped("guessed", nil); len(got.Files) != 0 {
		t.Errorf("AttachDropped() of another drop = %+v", got)
	}
	if got := service.AttachDropped(id, nil); len(got.Files) != 1 {
		t.Errorf("AttachDropped() = %+v", got)
	}
	if got := service.AttachDropped(id, nil); len(got.Files) != 0 {
		t.Errorf("second AttachDropped() = %+v", got)
	}
}

func TestADialogThatFailsHasACode(t *testing.T) {
	service := NewAttachmentService(&attachment.Shelf{}, &FakeFileDialogs{Err: errors.New("no portal")}, nil, nil)
	_, err := service.ChooseAttachments(nil)
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeChatAttachDialog {
		t.Errorf("ChooseAttachments() error = %v", err)
	}
}

func TestSendChatMessageTakesTheAttachedFiles(t *testing.T) {
	f := newChatFixture(t)
	outcome := NewAttachmentService(f.files, nil, nil, nil).AttachPasted([]PastedFile{{Name: "a.log", Data: []byte("full")}}, nil)
	message := ChatMessage{Attachments: []attachment.ID{outcome.Files[0].ID}}
	if err := f.service.SendChatMessage(t.Context(), message); err != nil {
		t.Fatalf("SendChatMessage() error = %v", err)
	}
	got := f.waitFor(t, isChatIdle)
	if want := (chat.Attachments{outcome.Files[0].File}); !reflect.DeepEqual(got.Items[0].Attachments, want) {
		t.Errorf("attachments = %+v, want %+v", got.Items[0].Attachments, want)
	}
}

func TestSendChatMessageTellsThatAFileIsGone(t *testing.T) {
	f := newChatFixture(t)
	err := f.service.SendChatMessage(t.Context(), ChatMessage{Text: "look", Attachments: []attachment.ID{"gone"}})
	if coded, isCoded := errors.AsType[*CodedError](err); !isCoded || coded.Code != codeChatAttachmentGone {
		t.Errorf("SendChatMessage() error = %v", err)
	}
}

// FakeCopiedText is a clipboard with a text in it.
type FakeCopiedText string

func (f FakeCopiedText) Text() (string, bool) { return string(f), f != "" }

func TestAttachCopiedTakesWhatAFileManagerCopied(t *testing.T) {
	path := attachFiles(t, map[string]string{"app.log": "full", "a b.txt": "text"})
	tests := map[string]struct {
		text  string
		names []string
	}{
		"paths":            {path("app.log") + "\n" + path("a b.txt"), []string{"app.log", "a b.txt"}},
		"file URLs":        {"file://" + strings.ReplaceAll(path("a b.txt"), " ", "%20") + "\r\n", []string{"a b.txt"}},
		"something else":   {"app.log\nhttps://example.com/app.log", nil},
		"nothing is there": {"", nil},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			outcome := NewAttachmentService(&attachment.Shelf{}, nil, FakeCopiedText(test.text), nil).AttachCopied(nil)
			var names []string
			for _, file := range outcome.Files {
				names = append(names, file.Name)
			}
			if !reflect.DeepEqual(names, test.names) || len(outcome.Refusals) != 0 {
				t.Errorf("AttachCopied() = %+v, want %q", outcome, test.names)
			}
		})
	}
}
