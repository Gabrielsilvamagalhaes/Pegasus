//go:build integration

package integration

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/session/sessiontest"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// scriptedUser is a HostKeyConfirmer that always gives the same answer and
// records the keys it was asked about.
type scriptedUser struct {
	trusts bool
	asked  []string
}

func (s *scriptedUser) ConfirmHostKey(_ context.Context, _ ssh.Endpoint, key ssh.HostKey) (bool, error) {
	s.asked = append(s.asked, key.Algorithm+" "+key.Fingerprint)
	return s.trusts, nil
}

// hostKeyClient is the application as host keys see it. Opening another one on
// the same path is a restart.
type hostKeyClient struct {
	known    *ssh.KnownHostStore
	user     *scriptedUser
	sessions *session.Service
}

func newHostKeyClient(t *testing.T, path string, user *scriptedUser) hostKeyClient {
	t.Helper()
	return newHostKeyClientBeside(t, path, user, nil)
}

// newHostKeyClientBeside is a client whose user already used OpenSSH.
func newHostKeyClientBeside(
	t *testing.T, path string, user *scriptedUser, confirmed ssh.UserKnownHosts,
) hostKeyClient {
	t.Helper()
	database := sqlitedb.New(path, ssh.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	known := ssh.NewKnownHostStore(database)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.NewTrustOnFirstUse(known, user).AlsoTrusting(confirmed))
	sessions := session.NewService(dialer, sessiontest.NewFakeObserver())
	t.Cleanup(sessions.CloseAll)
	return hostKeyClient{known: known, user: user, sessions: sessions}
}

func (h hostKeyClient) connect(t *testing.T, server *Server) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), waitLimit)
	defer cancel()
	_, err := h.sessions.Open(ctx, session.OpenRequest{
		Target:      server.Target(PasswordUser),
		Credentials: session.TypedPassword{Password: TestPassword},
		Size:        ssh.WindowSize{Columns: 80, Rows: 24},
	})
	return err
}

func (h hostKeyClient) expectAsked(t *testing.T, keys ...ssh.HostKey) {
	t.Helper()
	var want []string
	for _, key := range keys {
		want = append(want, key.Algorithm+" "+key.Fingerprint)
	}
	if !slices.Equal(h.user.asked, want) {
		t.Errorf("asked about %v, want %v", h.user.asked, want)
	}
}

func TestHostKeyFirstUseNeedsConfirmationAndIsRemembered(t *testing.T) {
	server := Start(t.Context(), t)
	path := filepath.Join(t.TempDir(), "pegasus.db")
	first := newHostKeyClient(t, path, &scriptedUser{trusts: true})
	check(t, first.connect(t, server))
	first.expectAsked(t, server.HostKey)
	restarted := newHostKeyClient(t, path, &scriptedUser{})
	check(t, restarted.connect(t, server))
	restarted.expectAsked(t)
}

func TestHostKeyDeclinedOnFirstUseStoresNothing(t *testing.T) {
	server := Start(t.Context(), t)
	client := newHostKeyClient(t, filepath.Join(t.TempDir(), "pegasus.db"), &scriptedUser{})
	if err := client.connect(t, server); !errors.Is(err, ssh.ErrHostKeyDeclined) {
		t.Fatalf("Open() error = %v, want ErrHostKeyDeclined", err)
	}
	if _, err := client.known.Find(t.Context(), server.Endpoint); !errors.Is(err, ssh.ErrUnknownHostKey) {
		t.Errorf("Find() error = %v, want ErrUnknownHostKey", err)
	}
}

func TestHostKeyChangeBlocksUntilTheStoredKeyIsForgotten(t *testing.T) {
	server := Start(t.Context(), t)
	client := newHostKeyClient(t, filepath.Join(t.TempDir(), "pegasus.db"), &scriptedUser{trusts: true})
	check(t, client.connect(t, server))
	stored := server.HostKey
	server.ReplaceHostKey(t.Context(), t)
	err := client.connect(t, server)
	var failure *ssh.HostKeyFailure
	if !errors.Is(err, ssh.ErrHostKeyMismatch) || !errors.As(err, &failure) {
		t.Fatalf("Open() error = %v, want ErrHostKeyMismatch", err)
	}
	params := failure.FailureParams()
	if params["known"] != stored.Fingerprint || params["presented"] != server.HostKey.Fingerprint {
		t.Errorf("params = %v, want %s and %s", params, stored.Fingerprint, server.HostKey.Fingerprint)
	}
	client.expectAsked(t, stored)
	check(t, client.known.Forget(t.Context(), server.Endpoint))
	check(t, client.connect(t, server))
	client.expectAsked(t, stored, server.HostKey)
}

// hashedKnownHosts is a file that OpenSSH itself wrote and hashed, with the key
// the server has now.
func (s *Server) hashedKnownHosts(t *testing.T) *ssh.UserKnownHostsFile {
	t.Helper()
	script := fmt.Sprintf(`echo "[%s]:%d $(cut -d' ' -f1,2 %s.pub)" >/tmp/known_hosts &&
		ssh-keygen -q -H -f /tmp/known_hosts 2>/dev/null >&2 && cat /tmp/known_hosts`,
		s.Endpoint.Address, s.Endpoint.Port, hostKeyPath)
	path := filepath.Join(t.TempDir(), "known_hosts")
	check(t, os.WriteFile(path, []byte(s.Exec(t.Context(), t, "sh", "-c", script)), 0o600))
	return ssh.NewUserKnownHostsFile(path)
}

func TestHostKeyConfirmedWithOpenSSHNeedsNoQuestion(t *testing.T) {
	server := Start(t.Context(), t)
	confirmed := server.hashedKnownHosts(t)
	directory := t.TempDir()
	client := newHostKeyClientBeside(t, filepath.Join(directory, "a.db"), &scriptedUser{}, confirmed)
	check(t, client.connect(t, server))
	client.expectAsked(t)
	server.ReplaceHostKey(t.Context(), t)
	fresh := newHostKeyClientBeside(t, filepath.Join(directory, "b.db"), &scriptedUser{trusts: true}, confirmed)
	if err := fresh.connect(t, server); !errors.Is(err, ssh.ErrHostKeyMismatch) {
		t.Errorf("Open() after the key changed = %v, want ErrHostKeyMismatch", err)
	}
	fresh.expectAsked(t)
}

// offers reports whether the server serves a host key for the algorithm.
func (s *Server) offers(ctx context.Context, algorithm string) error {
	var network net.Dialer
	conn, err := network.DialContext(ctx, "tcp", s.Endpoint.String())
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := conn.SetDeadline(time.Now().Add(time.Second)); err != nil {
		return err
	}
	offered := false
	_, _, _, err = gossh.NewClientConn(conn, s.Endpoint.String(), &gossh.ClientConfig{
		User: "probe", HostKeyAlgorithms: []string{algorithm},
		HostKeyCallback: func(string, net.Addr, gossh.PublicKey) error {
			offered = true
			return errors.New("host key seen")
		},
	})
	if !offered {
		return fmt.Errorf("server does not offer %s yet: %w", algorithm, err)
	}
	return nil
}

// The commands an administrator runs, on a server whose ed25519 key is trusted.
func TestHostKeySurvivesWhatAnAdministratorAdds(t *testing.T) {
	additions := map[string]struct{ algorithm, script string }{
		"another key type": {gossh.KeyAlgoECDSA256, `ssh-keygen -q -t ecdsa -b 256 -N '' -f /etc/ssh/ssh_host_ecdsa_key &&
			echo 'HostKey /etc/ssh/ssh_host_ecdsa_key' >>/etc/ssh/sshd_config`},
		"a certificate": {gossh.CertAlgoED25519v01, `ssh-keygen -q -t ed25519 -N '' -f /tmp/ca &&
			ssh-keygen -q -s /tmp/ca -I web -h -n web /etc/ssh/ssh_host_ed25519_key.pub &&
			echo 'HostCertificate /etc/ssh/ssh_host_ed25519_key-cert.pub' >>/etc/ssh/sshd_config`},
	}
	for name, added := range additions {
		t.Run(name, func(t *testing.T) {
			server := Start(t.Context(), t)
			directory := t.TempDir()
			before := newHostKeyClient(t, filepath.Join(directory, "before.db"), &scriptedUser{trusts: true})
			check(t, before.connect(t, server))
			server.Exec(t.Context(), t, "sh", "-c", added.script+" && pkill -HUP -x sshd")
			check(t, WaitFor(t.Context(), "sshd to offer "+added.algorithm, func(ctx context.Context) error {
				return server.offers(ctx, added.algorithm)
			}))
			check(t, before.connect(t, server))
			before.expectAsked(t, server.HostKey)

			after := newHostKeyClient(t, filepath.Join(directory, "after.db"), &scriptedUser{trusts: true})
			check(t, after.connect(t, server))
			after.expectAsked(t, server.HostKey)
			printed := server.Exec(t.Context(), t, "ssh-keygen", "-lf", hostKeyPath+".pub")
			if fingerprint := strings.Fields(after.user.asked[0])[1]; !strings.Contains(printed, fingerprint) {
				t.Errorf("asked about %s, but ssh-keygen prints %q", fingerprint, printed)
			}
		})
	}
}
