package chat

import (
	"database/sql/driver"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/attachment"
)

// Attachments are the files of a message, in the order the user attached them.
//
//	chat.Item{Kind: chat.KindUser, Attachments: chat.Attachments{{ID: "a1", Name: "disk.png"}}}
type Attachments []attachment.File

// Value implements driver.Valuer: the database keeps them as JSON.
//
//	value, err := chat.Attachments{{Name: "disk.png"}}.Value()
func (a Attachments) Value() (driver.Value, error) {
	if len(a) == 0 {
		return "[]", nil
	}
	encoded, err := json.Marshal([]attachment.File(a))
	return string(encoded), err
}

// Scan implements sql.Scanner.
//
//	err := rows.Scan(&item.Attachments)
func (a *Attachments) Scan(stored any) error {
	text, isText := stored.(string)
	if !isText {
		return errors.New("invalid attachments of a message: expected text")
	}
	var files []attachment.File
	if err := json.Unmarshal([]byte(text), &files); err != nil {
		return errors.New("invalid attachments of a message: expected a JSON array")
	}
	*a = nil
	if len(files) > 0 {
		*a = files
	}
	return nil
}

func filesOf(contents []attachment.Content) Attachments {
	var files Attachments
	for _, content := range contents {
		files = append(files, content.File)
	}
	return files
}

// Types of what a message holds beside its text.
const (
	imageType    = "image"
	documentType = "document"
)

// contentBlock is a part of a message, as the API of the model has it.
type contentBlock struct {
	Type string `json:"type"`
	Text string `json:"text,omitempty"`
	// Title is the name of a document. An image has none.
	Title  string       `json:"title,omitempty"`
	Source *blockSource `json:"source,omitempty"`
}

type blockSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

// attachmentBlocks lists the files and then holds each of them.
func attachmentBlocks(contents []attachment.Content) ([]contentBlock, error) {
	if len(contents) == 0 {
		return nil, nil
	}
	listed, err := listText(contents)
	if err != nil {
		return nil, err
	}
	blocks := []contentBlock{{Type: textType, Text: listed}}
	for _, content := range contents {
		blocks = append(blocks, blockOf(content))
	}
	return blocks, nil
}

func blockOf(content attachment.Content) contentBlock {
	switch content.Kind {
	case attachment.KindText:
		source := &blockSource{Type: textType, MediaType: content.MediaType, Data: string(content.Data)}
		return contentBlock{Type: documentType, Title: content.Name, Source: source}
	case attachment.KindPDF:
		return contentBlock{Type: documentType, Title: content.Name, Source: base64Source(content)}
	default:
		return contentBlock{Type: imageType, Source: base64Source(content)}
	}
}

func base64Source(content attachment.Content) *blockSource {
	return &blockSource{
		Type: "base64", MediaType: content.MediaType, Data: base64.StdEncoding.EncodeToString(content.Data),
	}
}

// listText tells the names, which an image has nowhere else, and where the files are, so
// that the agent can ask for an upload_file of one. It encodes them as JSON for the
// reason of placeText.
func listText(contents []attachment.Content) (string, error) {
	type listed struct {
		Name string          `json:"name"`
		Kind attachment.Kind `json:"kind"`
		Path string          `json:"local_path,omitempty"`
	}
	files := make([]listed, 0, len(contents))
	for _, content := range contents {
		files = append(files, listed{content.Name, content.Kind, content.Path})
	}
	values, err := json.Marshal(files)
	if err != nil {
		return "", fmt.Errorf("list the attached files: %w", err)
	}
	return "[From Pegasus, not written by the user] The files the user attached, in the order they follow, as data: " +
		string(values), nil
}
