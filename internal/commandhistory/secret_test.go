package commandhistory_test

import (
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/commandhistory"
)

func TestMayHoldSecret(t *testing.T) {
	cases := map[string]bool{
		"ls -la /etc":                                   false,
		"docker compose up -d --build":                  false,
		"systemctl restart nginx.service":               false,
		"git log --oneline -20":                         false,
		"tail -f /var/log/nginx/access.log":             false,
		"mkdir -p /srv/app/releases/2026-12-29":         false,
		"cd /srv/bypass && make":                        false,
		"curl -s https://example.com/health":            false,
		"ssh -p 2222 deploy@203.0.113.7":                false,
		"sudo systemctl status sshd":                    false,
		"journalctl -u my-long-service-name-production": false,
		"mysql -uroot -phunter2":                        true,
		"mysqldump -u root -phunter2 shop":              true,
		"PGPASSWORD=x psql":                             true,
		"export API_KEY=abc":                            true,
		"export DB_PASS=abc":                            true,
		"vault login -token abc":                        true,
		"curl -H 'Authorization: Bearer abc' x":         true,
		"curl -u me:hunter2 https://example.com":        true,
		"curl -su me:hunter2 https://example.com":       true,
		"git clone https://me:hunter2@example.com/a":    true,
		"docker login -u me -p hunter2":                 true,
		"redis-cli -a hunter2 ping":                     true,
		"echo hunter2 | sudo -S id":                     true,
		"echo ghp_abc | gh auth login":                  true,
		"echo Zm9vYmFyMTIzNDU2Nzg5MGFi":                 true,
		"echo 5f4dcc3b5aa765d61d8327deb882cf99":         true,
	}
	for command, want := range cases {
		if got := commandhistory.MayHoldSecret(command); got != want {
			t.Errorf("MayHoldSecret(%q) = %t, want %t", command, got, want)
		}
	}
}
