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
		// Issue #21: these were not recognized.
		"Enter PIN", "Password for alice", "passcode>", "Password?", "Enter code:", "PIN> ", "Pass: ", "Password\n> ", "PASSWORD ", "Unlock with your passkey",
		"Enter the 6-digit code from your authenticator app", "Contraseña de ana", "Palavra-passe ", "Código de verificação", "Clave: ", "Mot de passe pour ana ",
		"Codice: ", "Parola d'ordine ", "Passwort eingeben", "Wachtwoord ", "Lösenord", "Hasło: ", "Heslo pre ana", "Şifre", "Пароль для ana", "ПАРОЛЬ", "Κωδικός", "סיסמה",
		"كلمة المرور", "रूट पासवर्ड", "รหัสผ่าน", "Mật khẩu", "密码", "請輸入密碼", "パスワード", "暗証番号", "비밀번호", "root 암호",
		// Refused although they ask for none.
		"Password changed.", "Delete the token? [y/N] ", "Overwrite passwords.txt? (yes/no)", "Pin the version [y]? ",
	} {
		if !(inputScreen{lines: line}).asksForSecret(AgentInput{}) {
			t.Errorf("%q is not taken for a question for a secret", line)
		}
	}
	for _, line := range []string{
		"", "Do you want to continue? [Y/n] ", "Name: ", "Password: \nok", "Password: \nUser: ", "Shopping: ", "Decode the file? ", "Spinning up. Go on? ",
		"Overwrite x.txt? (yes/no)", "Press ENTER to go on", "Encoding [utf-8]: ", "> ", "Compass or map? ", "Install the packages? [s/N] ",
	} {
		if (inputScreen{lines: line}).asksForSecret(AgentInput{}) {
			t.Errorf("%q is taken for a question for a secret", line)
		}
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
		if _, got := echo.judge(text, false); !errors.Is(got, tc.wantText) {
			t.Errorf("%s: text is refused with %v, want %v", name, got, tc.wantText)
		}
		if _, got := echo.judge(keys, false); !errors.Is(got, tc.wantKeys) {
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
