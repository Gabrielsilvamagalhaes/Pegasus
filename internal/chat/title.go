package chat

import "strings"

// maxTitle is what fits in the header of the panel.
const maxTitle = 60

// titleOf makes a title of the first message: its first line, cut after a word.
func titleOf(text string) string {
	first, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	letters := []rune(strings.Join(strings.Fields(first), " "))
	if len(letters) <= maxTitle {
		return string(letters)
	}
	kept := string(letters[:maxTitle])
	if space := strings.LastIndexByte(kept, ' '); space > maxTitle/2 {
		kept = kept[:space]
	}
	return kept + "…"
}

// heading is what a chat that begins with the item is called after: the text, or the
// first file of a message without one.
func (i Item) heading() string {
	if strings.TrimSpace(i.Text) == "" && len(i.Attachments) > 0 {
		return i.Attachments[0].Name
	}
	return i.Text
}
