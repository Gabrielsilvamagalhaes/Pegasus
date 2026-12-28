package sessiontest

// What a server says about the terminal of a session, for
// FakeIntegratedServer.AboutTerminal and for whoever answers for the server.
//
//	server := &sessiontest.FakeIntegratedServer{Run: run, AboutTerminal: sessiontest.TerminalEchoes}
const (
	// TerminalEchoes is a program that reads lines, which the terminal shows.
	TerminalEchoes = "pegasus-settings:\nspeed 38400 baud; intr = ^C;\nisig icanon iexten echo echoe\n"
	// TerminalHidesLines is a program that asks for a password.
	TerminalHidesLines = "pegasus-settings:\nspeed 38400 baud; intr = ^C;\nisig icanon iexten -echo echoe\n"
	// TerminalRunsMenu is a program that takes every key by itself.
	TerminalRunsMenu = "pegasus-settings:\nspeed 38400 baud; intr = ^C;\n-isig -icanon iexten -echo echoe\n"
	// TerminalRunsSudo is a command that sudo runs in a terminal of its own.
	TerminalRunsSudo = "pegasus-settings:\n-isig -icanon -echo\npegasus-processes:\n7 7 7 0 sudo sudo sh\n" +
		"pegasus-terminals:\n7 6 pts/0\n8 7 pts/1\n"
)

// Await is for a command of the shell that reads the terminal: it returns what was
// typed up to the first of ends, or false once the shell ended.
//
//	answer, _ := server.Shell(0).Await("\r", "\x03")
func (f *FakeIntegratedShell) Await(ends ...string) (typed string, isTyped bool) {
	return f.readUntil(ends...)
}
