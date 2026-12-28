package policy_test

import (
	"strings"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/policy"
)

func TestOneCallOfSudoIsASoleSudo(t *testing.T) {
	for _, line := range []string{
		"sudo id", "sudo apt upgrade", "/usr/bin/sudo id -un", " sudo  id ", "sudo -k id", "sudo -u www-data ls -la /srv", "sudo -uroot id",
		"sudo -Hu root -- id", "sudo -i id", "sudo -E make install", "sudo ls '/srv/my app'", `sudo grep "two words" /etc/fstab`,
		"sudo /usr/local/bin/my_tool-2.0 x", "sudo ./run.sh", "sudo ../bin/x", "sudo 'ls' -la", "sudo 7z x a", "sudo kill %1", "sudo echo @x",
		"sudo sh -c 'printf \"continue? \"; read a'", "sudo journalctl --since=today", "sudo systemctl restart nginx@1", "sudo -- ls -S",
	} {
		if !policy.IsSoleSudo(line) {
			t.Errorf("IsSoleSudo(%q) = false, want true", line)
		}
	}
}

func TestALineWithMoreThanOneSudoIsNoSoleSudo(t *testing.T) {
	for reason, lines := range map[string][]string{
		"another command": {
			"sudo -k; sudo id", "sudo apt update && sudo apt upgrade", "sudo id; read -r x", "sudo id || true", "sudo id &", "sudo id |& cat",
			"sudo id | cat", "true | sudo id", "sudo id\nread x", "sudo id\n", "sudo id\r", "(sudo id)", "{ sudo id; }", "! sudo id", "time sudo id",
			"env sudo id", "nohup sudo id", "sh -c 'sudo id'", "A=1 sudo id", "if sudo id; then ls; fi",
		},
		"what the shell computes": {
			"sudo $x", "sudo echo $(id)", "sudo echo `id`", `sudo echo "$x"`, "sudo ls *", "sudo ls ~", "sudo ls {a,b}", "sudo ls [a]", "sudo ls ?",
			"sudo ls $'a'", `sudo ls a\ b`, "sudo echo !!", "sudo ls =ls",
		},
		"another input":  {"sudo id < f", "sudo id <<< x", "sudo cat << E", "sudo id <(ls)", "sudo id > f", "sudo id 2>&1"},
		"another prompt": {"sudo -S id", "sudo -A id", "sudo -n id", "sudo -kS id", "sudo -e f", "sudo -p x id", "sudo -B id", "sudo --stdin id", "sudo -b id"},
		"another life":   {"sudo -T 1 id", "sudo -s id", "sudo -h other id", "sudo -D / id", "sudo -R / id"},
		"no program":     {"", "sudo", "sudo -k", "sudo -K", "sudo -i", "sudo -s", "sudo -v", "sudo -l", "sudo -u root", "sudo -u", "sudo --", "sudo ''"},
		"a variable":     {"sudo A=1 id", "sudo 'A=1' id", "sudo A=1"},
		"no plain name": {
			"sudo %1", "sudo %%", "sudo @x", "sudo -u root %1", "sudo -- %1", "sudo '%1'", "sudo +x", "sudo a:b", "sudo a,b", "sudo ls@x",
			"sudo /srv/%1", "sudo '/srv/my app' x", "sudo ' ls'", `sudo "it's"`,
		},
		"another sudo": {
			"sudoedit f", "su -c id", "doas id", "/tmp/sudo id", "./sudo id", "../sudo id", "'sudo' id", `"sudo" id`, `\sudo id`, "s'u'do id",
			"SUDO id", "sudo-rs id", "ls", "echo sudo id",
		},
		"foreign text": {"sudo echo é", "sudo\u00a0id", "sudo echo \x00", "sudo\tid", "sudo echo '\t'", "# sudo id", "sudo id # x"},
	} {
		for _, line := range lines {
			if policy.IsSoleSudo(line) {
				t.Errorf("IsSoleSudo(%q) = true, want false: %s", line, reason)
			}
		}
	}
}

// Whatever is a sole sudo, the user is asked about it as sudo.
func TestASoleSudoInvokesAnotherUser(t *testing.T) {
	for _, line := range []string{"sudo id", "/usr/bin/sudo -k id", "sudo " + strings.Repeat("a", 8000)} {
		if !policy.IsSoleSudo(line) || !policy.InvokesOtherUser(line) {
			t.Errorf("%.20q: IsSoleSudo() = %t and InvokesOtherUser() = %t, want both", line, policy.IsSoleSudo(line), policy.InvokesOtherUser(line))
		}
	}
}
