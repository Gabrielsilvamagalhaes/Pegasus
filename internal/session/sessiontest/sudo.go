package sessiontest

import "strings"

const sudoLook = "pegasus-settings:\n-echo\npegasus-processes:\n7 7 7 0 sudo sudo id\npegasus-parents:\n1\n"

// sudoForgot is the answer of a sudo that has no ticket anymore. A server gives it
// unless SudoStays: every hand-over of a terminal has sudo forget.
const sudoForgot = "pegasus-ticket:none\n"

// SudoReadsTerminal is FakeIntegratedServer.AboutTerminal while sudo waits for a
// password.
//
//	server.AboutTerminal = sessiontest.SudoReadsTerminal
const SudoReadsTerminal = sudoLook + sudoLook

// KeepSudo changes SudoStays, for the connections that are open too.
//
//	server.KeepSudo(false)
func (f *FakeIntegratedServer) KeepSudo(stays bool) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.SudoStays = stays
}

func (f *FakeIntegratedServer) aboutTicket() string {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if f.SudoStays {
		return ""
	}
	return sudoForgot
}

// RunsSudo makes every command with the word sudo ask once for password, at the
// prompt that the integration of its shell set, and print "root" after it. Other
// commands print "done". Call it before the first connection.
//
//	server := &sessiontest.FakeIntegratedServer{}
//	server.RunsSudo("s3cret")
func (f *FakeIntegratedServer) RunsSudo(password string) {
	f.AboutTerminal = SudoReadsTerminal
	f.Run = func(command string, print func(string)) int {
		if !strings.Contains(command, "sudo") {
			print("done\r\n")
			return 0
		}
		shell := f.Shell(0)
		print(shell.SudoPrompt())
		typed, _ := shell.readUntil("\r")
		if typed != password+"\r" {
			print("\r\nsudo: 1 incorrect password attempt\r\n")
			return 1
		}
		print("\r\nroot\r\n")
		return 0
	}
}

// SudoPrompt returns the prompt that the integration of this shell gave sudo.
//
//	print(server.Shell(0).SudoPrompt())
func (f *FakeIntegratedShell) SudoPrompt() string {
	_, after, _ := strings.Cut(f.Typed(), "export SUDO_PROMPT='")
	prompt, _, _ := strings.Cut(after, "'")
	return prompt
}
