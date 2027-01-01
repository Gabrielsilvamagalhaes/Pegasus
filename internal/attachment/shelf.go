package attachment

import (
	"fmt"
	"slices"
	"sync"
)

// maxKept is how many files wait to be sent at most: those of four agents, and some of
// windows that were reloaded.
const maxKept = 5 * MaxFiles

// Shelf keeps the attached files until the message with them is sent, and those of the
// last sent message, so that it can be sent once more. It is safe for concurrent use.
//
//	shelf := &attachment.Shelf{}
//	err := shelf.Add(content, held)
type Shelf struct {
	mutex sync.Mutex
	// kept has the oldest first.
	kept []Content
	sent []Content
}

// Add keeps a file for the message that has the files in held already.
//
//	err := shelf.Add(content, []attachment.ID{first.ID})
func (s *Shelf) Add(content Content, held []ID) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(held) >= MaxFiles {
		return fmt.Errorf("%w: expected at most %d", ErrTooMany, MaxFiles)
	}
	if total := s.sizeOf(held) + len(content.Data); total > MaxTotalBytes {
		return fmt.Errorf("%w: %d bytes: expected at most %d", ErrTotalTooLarge, total, MaxTotalBytes)
	}
	s.keep(content)
	return nil
}

func (s *Shelf) sizeOf(ids []ID) int {
	total := 0
	for _, content := range s.kept {
		if slices.Contains(ids, content.ID) {
			total += len(content.Data)
		}
	}
	return total
}

// Get returns the files in the order of ids, or ErrGone when one is missing.
//
//	contents, err := shelf.Get(message.Attachments)
func (s *Shelf) Get(ids []ID) ([]Content, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(ids) > MaxFiles {
		return nil, fmt.Errorf("%w: %d: expected at most %d", ErrTooMany, len(ids), MaxFiles)
	}
	found := make([]Content, 0, len(ids))
	for _, id := range ids {
		content, isKept := s.find(id)
		if !isKept {
			return nil, ErrGone
		}
		found = append(found, content)
	}
	return found, nil
}

func (s *Shelf) find(id ID) (Content, bool) {
	for _, contents := range [][]Content{s.kept, s.sent} {
		if index := slices.IndexFunc(contents, func(c Content) bool { return c.ID == id }); index >= 0 {
			return contents[index], true
		}
	}
	return Content{}, false
}

// NoteSent forgets the files of the message before, and keeps those of this one.
//
//	shelf.NoteSent(contents)
func (s *Shelf) NoteSent(contents []Content) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sent = contents
	for _, content := range contents {
		s.remove(content.ID)
	}
}

// PutBack keeps the files of a message that the user took back. They were within the
// limits before.
//
//	shelf.PutBack(message.Attachments)
func (s *Shelf) PutBack(contents []Content) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, content := range contents {
		s.remove(content.ID)
		s.keep(content)
	}
}

// keep drops the oldest when there are too many.
func (s *Shelf) keep(content Content) {
	s.kept = append(s.kept, content)
	if excess := len(s.kept) - maxKept; excess > 0 {
		s.kept = slices.Delete(s.kept, 0, excess)
	}
}

// Remove forgets a file that the user took off the message.
//
//	shelf.Remove(file.ID)
func (s *Shelf) Remove(id ID) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.remove(id)
}

func (s *Shelf) remove(id ID) {
	s.kept = slices.DeleteFunc(s.kept, func(content Content) bool { return content.ID == id })
}
