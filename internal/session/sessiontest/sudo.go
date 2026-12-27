package sessiontest

import "strings"

const sudoLook = "pegasus-settings:\n-echo\npegasus-processes:\n7 7 7 0 sudo sudo id\npegasus-parents:\n1\n"

// SudoReadsTerminal is FakeIntegratedServer.AboutTerminal while sudo waits for a
// password. It also is the answer of a sudo that forgot its ticket.
//
//	server.AboutTerminal = sessiontest.SudoReadsTerminal
const SudoReadsTerminal = sudoLook + sudoLook + "pegasus-ticket:none\n"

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
		print(shell.sudoPrompt())
		typed, _ := shell.readUntil("\r")
		if typed != password+"\r" {
			print("\r\nsudo: 1 incorrect password attempt\r\n")
			return 1
		}
		print("\r\nroot\r\n")
		return 0
	}
}

func (f *FakeIntegratedShell) sudoPrompt() string {
	_, after, _ := strings.Cut(f.Typed(), "export SUDO_PROMPT='")
	prompt, _, _ := strings.Cut(after, "'")
	return prompt
}
