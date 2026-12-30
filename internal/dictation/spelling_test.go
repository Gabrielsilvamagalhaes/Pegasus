package dictation

import "testing"

func TestWhatWasSaidIsSpelledAsInATerminal(t *testing.T) {
	names := []string{"prod-01", "prod-02", "QNAX Cloud", "db", "10.0.0.5"}
	for said, want := range map[string]string{
		"Reinicia o Nginx no Prod 01.":                               "Reinicia o Nginx no prod-01.",
		"Roda um Docker Compose Up - D no Staging":                   "Roda um docker compose up -d no Staging",
		"Quanto espaço livre tem no slash var slash log do prod 02?": "Quanto espaço livre tem no /var/log do prod-02?",
		"Faz um Git pull na branch main e reinicia o serviço.":       "Faz um git pull na branch main e reinicia o serviço.",
		"Lista os pods com um cubctl.":                               "Lista os pods com um kubectl.",
		"Dá um tail menos f no log.":                                 "Dá um tail -f no log.",
		"run ls minus la in slash etc slash nginx":                   "run ls -la in /etc/nginx",
		"Olha o qnax cloud, e o PROD-01, por favor":                  "Olha o QNAX Cloud, e o prod-01, por favor",
		"docker compose up menos d":                                  "docker compose up -d",
		"tail -f /var/log":                                           "tail -f /var/log",
		"É mais ou menos a mesma coisa, menos o db.":                 "É mais ou menos a mesma coisa, menos o db.",
		"Slash the prices of prod, 01 and others":                    "Slash the prices of prod, 01 and others",
		"o prod. 01 foi":                                             "o prod. 01 foi",
		"o reprod 01 e o prod 011":                                   "o reprod 01 e o prod 011",
		"":                                                           "",
		"今天 prod 01":                                                 "今天 prod-01",
		"o que tem no slash VAR?":                                    "o que tem no /var?",
		"abre a porta 10005":                                         "abre a porta 10005",
	} {
		if got := inWriting(said, names); got != want {
			t.Errorf("inWriting(%q) = %q, want %q", said, got, want)
		}
	}
}

func TestANameWithoutLettersChangesNothing(t *testing.T) {
	if got := inWriting("a - b", []string{"", "-", "a"}); got != "a - b" {
		t.Errorf("inWriting() = %q, want it as it was", got)
	}
}
