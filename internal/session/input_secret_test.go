package session

import (
	"errors"
	"testing"
)

// What the server says about a terminal, as in package sessiontest, which imports
// this one.
const (
	linesShown  = settingsMark + "\nspeed 38400 baud; intr = ^C;\nisig icanon iexten echo echoe\n"
	linesHidden = settingsMark + "\nspeed 38400 baud; intr = ^C;\nisig icanon iexten -echo echoe\n"
	menuRuns    = settingsMark + "\nspeed 38400 baud; intr = ^C;\n-isig -icanon iexten -echo echoe\n"
)

func TestALineThatAsksForASecret(t *testing.T) {
	for _, line := range []string{
		"Password: ", "password:", "[sudo] password for ana: ", "[sudo: authenticate] Password:", "[sudo] senha para ana: ",
		"Enter passphrase for key '/home/u/.ssh/id_ed25519': ", "(current) UNIX password: ", "Password for 'https://u@example.com': ",
		"Enter PIN: ", "Vault TOKEN: ", "client_secret: ", "Enter API key:", "AWS Secret Access Key [None]: ", "Verification code: ",
		"One-time password (OATH) for `u': ", "New password (at least 8): ", "Password:\n\n", "output\nPassword：",
	} {
		if !(inputScreen{lines: line}).asksForSecret() {
			t.Errorf("%q is not taken for a question for a secret", line)
		}
	}
	for _, line := range []string{
		"", "Do you want to continue? [Y/n] ", "Name: ", "Password: \nok", "Password changed.", "Delete the token? [y/N] ",
		"Overwrite passwords.txt? (yes/no)", "Password: \nUser: ", "Pin the version [y]? ", "Shopping: ",
	} {
		if (inputScreen{lines: line}).asksForSecret() {
			t.Errorf("%q is taken for a question for a secret", line)
		}
	}
	if !(inputScreen{lines: "anything", isSudo: true}).asksForSecret() || !(inputScreen{isSudo: true}).asksForSecret() {
		t.Error("the prompt of sudo is not taken for one")
	}
}

func TestWhatTheEchoAllows(t *testing.T) {
	text, keys := AgentInput{Text: "y", Keys: "enter"}, AgentInput{Keys: "down enter"}
	for name, tc := range map[string]struct {
		answer             string
		wantText, wantKeys error
	}{
		"the terminal shows it":  {linesShown, nil, nil},
		"a password":             {linesHidden, ErrSecretAsked, ErrSecretAsked},
		"a menu":                 {menuRuns, ErrSecretAsked, nil},
		"one key, shown":         {settingsMark + "\n-icanon echo", nil, nil},
		"no answer":              {"", ErrEchoUnknown, ErrEchoUnknown},
		"no terminal":            {settingsMark + "\n", ErrEchoUnknown, ErrEchoUnknown},
		"both":                   {settingsMark + "\necho -echo", ErrEchoUnknown, ErrEchoUnknown},
		"before the mark":        {"echo\n" + settingsMark + "\n-echo", ErrSecretAsked, ErrSecretAsked},
		"only words that end so": {settingsMark + "\nechoe -echok", ErrEchoUnknown, ErrEchoUnknown},
	} {
		echo := echoInAnswer(tc.answer)
		if got := echo.refuses(text); !errors.Is(got, tc.wantText) {
			t.Errorf("%s: text is refused with %v, want %v", name, got, tc.wantText)
		}
		if got := echo.refuses(keys); !errors.Is(got, tc.wantKeys) {
			t.Errorf("%s: keys are refused with %v, want %v", name, got, tc.wantKeys)
		}
	}
}

func TestAServerThatFailsToAnswerRefusesTheInput(t *testing.T) {
	server := newFakeTerminalAsker()
	server.answer, server.err = linesShown, errors.New("no channel")
	terminal, _ := agentTerminal(phaseRunning)
	terminal.server = server
	if echo := terminal.askEcho(t.Context()); echo.isKnown {
		t.Errorf("askEcho() = %+v, want it unknown", echo)
	}
}
