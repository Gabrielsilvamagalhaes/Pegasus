package session

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"
)

const echoOff = "speed 38400 baud; isig icanon -echo echoe;"

// lookAt is what one look at a terminal prints. A process is its line of ps: the
// process, its group, the group in front, the user, the name, the command line.
func lookAt(settings, parents string, processes ...string) string {
	return settingsMark + "\n" + settings + "\n" + processesMark + "\n" + strings.Join(processes, "\n") + "\n" +
		parentsMark + "\n" + strings.ReplaceAll(parents, " ", "\n") + "\n"
}

// seenTwice is the answer about a terminal where nothing changes.
func seenTwice(settings, parents string, processes ...string) string {
	return "motd\n" + strings.Repeat(lookAt(settings, parents, processes...), 2)
}

// sudoAt is the answer while the sudo with that process ID asks.
func sudoAt(id string) string {
	return seenTwice(echoOff, "0 1 90", " 90 90 "+id+" 1000 bash -bash", id+" "+id+" "+id+" 0 sudo sudo true")
}

func expectSudo(t *testing.T, answer string, want processID) {
	t.Helper()
	if got, isFound := sudoInAnswer(answer); isFound != (want != "") || isFound && got != want {
		t.Errorf("sudoInAnswer(%q) = %q, %t; want %q", answer, got, isFound, want)
	}
}

func TestOnlySudoItselfInFrontWithoutEchoIsBelieved(t *testing.T) {
	for _, tc := range []struct {
		answer string
		want   processID
	}{
		{sudoAt("7"), "7"},
		{seenTwice("lflags: icanon -echo;", "1", "7 7 7 0 /usr/bin/sudo /usr/bin/sudo id"), "7"},
		{seenTwice(echoOff, "1", "7 7 7 0 sudo-rs sudo-rs id", "8 7 7 1000 tail tail"), "7"},
		{seenTwice("echo -echok -echonl", "1", "7 7 7 0 sudo sudo id"), ""},
		{seenTwice(echoOff, "1", "7 7 7 1000 sudo sudo id"), ""},
		{seenTwice(echoOff, "1", "7 7 8 0 sudo sudo id"), ""},
		{seenTwice(echoOff, "1", "7 6 6 0 sudo sudo id"), ""},
		{seenTwice(echoOff, "1", "7 7 7 0 passwd passwd"), ""},
		{seenTwice(echoOff, "1", "7 7 7 0 sudo evil sudo id"), ""},
		{seenTwice(echoOff, "1", "7 7 7 0 sudoedit sudoedit /etc/hosts"), ""},
		{seenTwice(echoOff, "1", "7 7 7 0 sudo"), ""},
		{seenTwice(echoOff, "1", "90 90 90 1000 bash -bash"), ""},
		{seenTwice(echoOff, "1"), ""},
		{lookAt(echoOff, "1", "7 7 7 0 sudo sudo id"), ""},
		{strings.Repeat(lookAt(echoOff, "1", "7 7 7 0 sudo sudo id"), 3), ""},
		{strings.ReplaceAll(sudoAt("7"), parentsMark, ""), ""},
		{strings.ReplaceAll(sudoAt("7"), processesMark, ""), ""},
		{"", ""},
	} {
		expectSudo(t, tc.answer, tc.want)
	}
}

// Issue #18: the child of a sudo that authenticated printed the prompt, and got
// the password.
func TestASudoWithAChildAsksForNothing(t *testing.T) {
	expectSudo(t, seenTwice(echoOff, "1 7 90", "7 7 7 0 sudo sudo -u nobody sh x"), "")
	expectSudo(t, seenTwice(echoOff, "1 77 17", "7 7 7 0 sudo sudo -u nobody sh x"), "7")
}

// Before it starts its child it looks like one that asks, but not for long.
func TestASudoThatChangesBetweenTheLooksAsksForNothing(t *testing.T) {
	first := lookAt(echoOff, "1", "7 7 7 0 sudo sudo sh x")
	expectSudo(t, first+lookAt(echoOff, "1 7", "7 7 7 0 sudo sudo sh x"), "")
	expectSudo(t, first+lookAt(echoOff, "1", "9 9 9 0 sudo sudo sh x"), "")
	expectSudo(t, first+lookAt("echo", "1", "7 7 7 0 sudo sudo sh x"), "")
}

func TestASudoThatDoesNotAskTheTerminalIsNotBelieved(t *testing.T) {
	for line, want := range map[string]processID{
		"sudo id": "7", "sudo -k id": "7", "sudo -u root id": "7", "sudo -Hu root id": "7", "sudo -unobody id": "7", "sudo -- id": "7",
		"sudo iptables -A INPUT": "7", "sudo ls -lS": "7", "sudo grep -n x": "7", "sudo --user=nobody id": "7", "sudo --login": "7", "sudo LANG=C id": "7",
		"sudo -S id": "", "sudo -kS id": "", "sudo -A id": "", "sudo -n id": "", "sudo -e x": "", "sudo -k -S id": "",
		"sudo --stdin id": "", "sudo --st id": "", "sudo --askpass id": "", "sudo --as id": "", "sudo --non-interactive id": "", "sudo --edit x": "",
		"sudo -u root -S id": "", "sudo -D /a b -S id": "", "sudo --chdir=/a b -S id": "", "sudo A=b c -S id": "", "sudo -u root iptables -A x": "",
		"evil -S id": "", "-S id": "",
	} {
		expectSudo(t, seenTwice(echoOff, "1", "7 7 7 0 sudo "+line), want)
	}
}

// A PATH of the user could name a ps of their own.
func TestTheQuestionsBesideTheShellRunOnlyProgramsOfTheSystem(t *testing.T) {
	for _, called := range regexp.MustCompile(`(?:command -p )?\b(?:ps|stty|sleep)\b -?`).FindAllString(readerQuestion, -1) {
		if !strings.HasPrefix(called, "command -p ") {
			t.Errorf("%q is looked for in the PATH of the user", called)
		}
	}
}

// FakeSlowServer answers when the caller gives up, and records for how long that
// was going to wait.
type FakeSlowServer struct{ limit time.Duration }

func (f *FakeSlowServer) Exec(ctx context.Context, _ string) (string, error) {
	deadline, _ := ctx.Deadline()
	f.limit = time.Until(deadline)
	return sudoAt("7"), nil
}

func TestAServerThatDoesNotAnswerHoldsNothingUpForLong(t *testing.T) {
	server := &FakeSlowServer{}
	terminal := newPlayedTerminal(t, CommandLimits{})
	terminal.server = server
	if id, isFound := terminal.findSudoReading(t.Context()); id != "7" || !isFound {
		t.Errorf("findSudoReading() = %q, %t; want the sudo", id, isFound)
	}
	if server.limit <= 0 || server.limit > sudoConfirmLimit {
		t.Errorf("waits for %s, want at most %s", server.limit, sudoConfirmLimit)
	}
}
