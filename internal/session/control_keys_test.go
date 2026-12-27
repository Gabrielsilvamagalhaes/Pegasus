package session

import "testing"

func TestOnlyTheUserTypes(t *testing.T) {
	cases := map[string]struct {
		keys    string
		isTyped bool
	}{
		"nothing":           {"", false},
		"a letter":          {"a", true},
		"Enter":             {"\r", true},
		"Ctrl+C":            {"\x03", true},
		"Escape":            {"\x1b", true},
		"an arrow":          {"\x1b[A", true},
		"F1":                {"\x1bOP", true},
		"Ctrl+Right":        {"\x1b[1;5C", true},
		"Shift+F3":          {"\x1b[1;2R", true},
		"Alt+c":             {"\x1bc", true},
		"a bracketed paste": {"\x1b[200~ls\x1b[201~", true},
		"a pasted line":     {"make\r", true},
		"a click":           {"\x1b[<0;10;5M", true},
		"a drag":            {"\x1b[<32;10;5M", true},
		"the wheel":         {"\x1b[<64;10;5M", true},
		"an old click":      {"\x1b[M !!", true},
		"what it is":        {"\x1b[?1;2c", false},
		"its version":       {"\x1b[>0;276;0c", false},
		"it works":          {"\x1b[0n", false},
		"the cursor":        {"\x1b[24;80R", false},
		"a private cursor":  {"\x1b[?1;2R", false},
		"a mode":            {"\x1b[?2004;1$y", false},
		"an ANSI mode":      {"\x1b[4;2$y", false},
		"a size":            {"\x1b[8;24;80t", false},
		"a color":           {"\x1b]11;rgb:1010/1414/1818\x1b\\", false},
		"a setting":         {"\x1bP1$r0m\x1b\\", false},
		"focus":             {"\x1b[I", false},
		"no focus":          {"\x1b[O", false},
		"the pointer":       {"\x1b[<35;10;5M", false},
		"the pointer, Ctrl": {"\x1b[<51;10;5M", false},
		"the old pointer":   {"\x1b[MC!\xff", false},
		"two answers":       {"\x1b[?1;2c\x1b[I", false},
		"an answer and key": {"\x1b[?1;2ck", true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			control := newTerminalControl(nil)
			if isTyped := control.isTyped([]byte(tc.keys)); isTyped != tc.isTyped {
				t.Errorf("isTyped(%q) = %t, want %t", tc.keys, isTyped, tc.isTyped)
			}
		})
	}
}

// Shift+F3 is, byte for byte, a cursor in row 1 and column 2.
func TestF3IsToldFromTheCursorByWhatWasAsked(t *testing.T) {
	control := newTerminalControl(nil)
	expect := func(keys string, want bool) {
		t.Helper()
		if isTyped := control.isTyped([]byte(keys)); isTyped != want {
			t.Errorf("isTyped(%q) = %t, want %t", keys, isTyped, want)
		}
	}
	control.noteShown([]byte("text \x1b[6"))
	control.noteShown([]byte("n and \x1b[6n"))
	expect("\x1b[1;2R", false)
	expect("\x1b[1;3R", false)
	expect("\x1b[1;2R", true)
	control.noteShown([]byte("\x1b[6n"))
	expect("\x1b[24;1Rk", true)
	expect("\x1b[1;2R", true)
	control.noteShown([]byte("\x1b[6n"))
	expect("\x1b[1;1R\x1b[1;2R", true)
}
