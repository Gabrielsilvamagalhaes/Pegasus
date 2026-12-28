package session

// receive is receiveMarked for the tests that are not about marks.
func (t *commandTerminal) receive(chunk []byte) []byte { return t.receiveMarked(chunk).shown }
