//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// noSavedHosts is the list of somebody who adds the first host.
type noSavedHosts struct{}

func (noSavedHosts) List(context.Context) ([]host.Host, error) { return nil, nil }

func TestHostTrialTellsWhetherTheServerLetsTheUserIn(t *testing.T) {
	server := Start(t.Context(), t)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.AcceptAnyHostKey{})
	trials := session.NewHostTrials(dialer, noSavedHosts{}, session.NewDiskKeyFiles(), emptySecrets{})
	key := host.Authentication{Method: host.KeyAuth, KeyPath: writeKey(t, server.ClientKey.PrivateKey)}
	cases := map[string]struct {
		login session.HostCandidate
		want  error
	}{
		"password":       {session.HostCandidate{User: PasswordUser, Password: vault.Secret(TestPassword)}, nil},
		"wrong password": {session.HostCandidate{User: PasswordUser, Password: "wrong"}, ssh.ErrAuthRejected},
		"key":            {session.HostCandidate{User: KeyUser, Authentication: key}, nil},
		"key of another": {session.HostCandidate{User: PasswordUser, Authentication: key}, ssh.ErrAuthRejected},
	}
	for name, tc := range cases {
		tc.login.Address, tc.login.Port = server.Endpoint.Address, server.Endpoint.Port
		ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
		if err := trials.Try(ctx, tc.login); !errors.Is(err, tc.want) {
			t.Errorf("%s: Try() error = %v, want %v", name, err, tc.want)
		}
		cancel()
	}
}
