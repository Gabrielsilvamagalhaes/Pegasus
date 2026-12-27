//go:build integration

package integration

import (
	"context"
	"errors"
	"net"
	"path/filepath"
	"slices"
	"testing"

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
	database := sqlitedb.New(path, ssh.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	known := ssh.NewKnownHostStore(database)
	dialer := ssh.NewDialer(&net.Dialer{Timeout: ssh.ConnectTimeout}, ssh.NewTrustOnFirstUse(known, user))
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
