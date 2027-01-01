//go:build integration

package integration

import (
	"errors"
	"net"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/systemd"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// standInSystemd takes the place of systemd in the container of the test, which has
// another init. Its one service is up while /tmp/up is there, which only root can change.
const standInSystemd = `mkdir -p /run/systemd/system && touch /tmp/up
cat > /usr/local/bin/systemctl <<'END'
#!/bin/sh
case $1 in
--version) echo 'systemd 257 (257.9-1)' ;;
list-unit-files) echo 'shop\x2dapi.service enabled enabled'; echo 'shop@.service static -' ;;
list-units) ;;
show)
	for last; do :; done
	test -e /tmp/up && state=active || state=failed
	printf 'Id=%s\nLoadState=loaded\nActiveState=%s\nSubState=running\nMainPID=1\n' "$last" "$state"
	printf 'FragmentPath=/etc/systemd/system/%s\n' "$last" ;;
start | stop)
	test "$(id -u)" = 0 || exit 1
	case $1 in start) touch /tmp/up ;; stop) rm /tmp/up ;; esac ;;
*) echo "Failed to $1 $2: no such job."; exit 1 ;;
esac
END
chmod +x /usr/local/bin/systemctl; rm -f /tmp/up; touch /tmp/up`

func dialAs(t *testing.T, server *Server, user string) ssh.Connection {
	t.Helper()
	connection, err := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{}).
		Dial(t.Context(), server.Target(user), TestPassword)
	check(t, err)
	t.Cleanup(func() { _ = connection.Close() })
	return connection
}

func expectSystemd(t *testing.T, err error, want systemd.FailureKind) {
	t.Helper()
	var failure *systemd.Failure
	if !errors.As(err, &failure) || failure.Kind != want {
		t.Errorf("error = %v, want %s", err, want)
	}
}

func serviceState(t *testing.T, connection ssh.Connection) systemd.State {
	t.Helper()
	overview, err := systemd.ReadOverview(t.Context(), connection)
	check(t, err)
	if overview.Version != "257" || !overview.MayAct || len(overview.Services) != 1 {
		t.Fatalf("ReadOverview() = %+v, want the one service of systemd 257", overview)
	}
	service := overview.Services[0]
	if service.Unit != shopAPI || service.Origin != systemd.CreatedHere || service.Process == "" {
		t.Errorf("service = %+v, want %s with its process", service, shopAPI)
	}
	return service.State
}

// shopAPI has a character that systemd escapes, which every shell on the way must keep.
const shopAPI systemd.UnitName = `shop\x2dapi.service`

func TestServicesAreReadAndChangedWithSudo(t *testing.T) {
	server := Start(t.Context(), t)
	user := dialAs(t, server, SudoUser)
	_, err := systemd.ReadOverview(t.Context(), user)
	expectSystemd(t, err, systemd.NotSystemd)
	server.Exec(t.Context(), t, "sh", "-c", standInSystemd)
	act := func(action systemd.Action, password vault.Secret) error {
		return systemd.Act(t.Context(), user, action, shopAPI, password)
	}
	expectSystemd(t, act(systemd.Stop, ""), systemd.NeedsPassword)
	expectSystemd(t, act(systemd.Stop, "wrong"), systemd.WrongPassword)
	if state := serviceState(t, user); state != systemd.Running {
		t.Errorf("state = %q, want it untouched without the password", state)
	}
	check(t, act(systemd.Stop, vault.Secret(TestPassword)))
	// sudo lets the user in for a while after the right password, and still checks this one.
	expectSystemd(t, act(systemd.Start, "wrong"), systemd.WrongPassword)
	if state := serviceState(t, user); state != systemd.Failed {
		t.Errorf("state = %q, want it stopped", state)
	}
	aftermath, err := systemd.Watch(t.Context(), user, shopAPI)
	if err != nil || aftermath != (systemd.Aftermath{HasFailed: true, Seconds: 1}) {
		t.Errorf("Watch() = %+v, %v; want a failure in the first second", aftermath, err)
	}
	expectSystemd(t, act(systemd.Reload, vault.Secret(TestPassword)), systemd.Refused)
	outsider := dialAs(t, server, PasswordUser)
	expectSystemd(t, systemd.Act(t.Context(), outsider, systemd.Stop, shopAPI, vault.Secret(TestPassword)), systemd.NoSudo)
}
