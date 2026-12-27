package ssh_test

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	gossh "golang.org/x/crypto/ssh"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/sqlitedb"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

func newSigner(t *testing.T, private crypto.Signer, err error) gossh.Signer {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	signer, err := gossh.NewSignerFromSigner(private)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func newEd25519(t *testing.T) gossh.Signer {
	_, private, err := ed25519.GenerateKey(rand.Reader)
	return newSigner(t, private, err)
}

func newECDSA(t *testing.T) gossh.Signer {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	return newSigner(t, private, err)
}

func newRSA(t *testing.T) gossh.Signer {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	return newSigner(t, private, err)
}

func newMLDSA44Ed25519(t *testing.T) gossh.Signer {
	private, err := gossh.GenerateCompositeKey(gossh.KeyAlgoMLDSA44Ed25519)
	return newSigner(t, private, err)
}

func newHostKey(t *testing.T) ssh.HostKey {
	t.Helper()
	key := newEd25519(t).PublicKey()
	return ssh.HostKey{Algorithm: key.Type(), Fingerprint: gossh.FingerprintSHA256(key), Marshaled: key.Marshal()}
}

func openKnownHosts(t *testing.T, path string) *ssh.KnownHostStore {
	t.Helper()
	database := sqlitedb.New(path, ssh.Migrations())
	t.Cleanup(func() { _ = database.Close() })
	return ssh.NewKnownHostStore(database)
}

func addKnownKey(t *testing.T, known *ssh.KnownHostStore, endpoint ssh.Endpoint, key ssh.HostKey) {
	t.Helper()
	if err := known.AddIfUnknown(t.Context(), endpoint, key); err != nil {
		t.Fatalf("AddIfUnknown(%s) error = %v", endpoint, err)
	}
}

func TestKnownHostKeySurvivesARestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pegasus.db")
	key, endpoint := newHostKey(t), testTarget().Endpoint
	addKnownKey(t, openKnownHosts(t, path), endpoint, key)
	got, err := openKnownHosts(t, path).Find(t.Context(), endpoint)
	if err != nil || !reflect.DeepEqual(got, key) {
		t.Errorf("Find() after reopening = %+v, %v, want %+v", got, err, key)
	}
}

func TestKnownHostKeyIsBoundToAddressAndPort(t *testing.T) {
	known := openKnownHosts(t, filepath.Join(t.TempDir(), "a.db"))
	key := newHostKey(t)
	addKnownKey(t, known, ssh.Endpoint{Address: "Web.example", Port: 22}, key)
	addKnownKey(t, known, ssh.Endpoint{Address: "2001:DB8:0::1", Port: 22}, key)
	addKnownKey(t, known, ssh.Endpoint{Address: "203.0.113.7", Port: 22}, key)
	cases := map[ssh.Endpoint]error{
		{Address: "web.EXAMPLE", Port: 22}:  nil,
		{Address: "2001:db8::1", Port: 22}:  nil,
		{Address: "web.example.", Port: 22}: nil,

		{Address: "::ffff:203.0.113.7", Port: 22}: nil,

		{Address: "web.example", Port: 2222}: ssh.ErrUnknownHostKey,
		{Address: "db.example", Port: 22}:    ssh.ErrUnknownHostKey,
	}
	for endpoint, want := range cases {
		if _, err := known.Find(t.Context(), endpoint); !errors.Is(err, want) {
			t.Errorf("Find(%s) error = %v, want %v", endpoint, err, want)
		}
	}
}

func TestStoredHostKeyOnlyChangesAfterItIsForgotten(t *testing.T) {
	known := openKnownHosts(t, filepath.Join(t.TempDir(), "a.db"))
	endpoint, first, second := testTarget().Endpoint, newHostKey(t), newHostKey(t)
	addKnownKey(t, known, endpoint, first)
	addKnownKey(t, known, endpoint, second)
	if got, err := known.Find(t.Context(), endpoint); err != nil || got.Fingerprint != first.Fingerprint {
		t.Fatalf("Find() = %s, %v, want the first key %s", got.Fingerprint, err, first.Fingerprint)
	}
	for range 2 {
		if err := known.Forget(t.Context(), endpoint); err != nil {
			t.Fatalf("Forget() error = %v", err)
		}
	}
	addKnownKey(t, known, endpoint, second)
	if got, err := known.Find(t.Context(), endpoint); err != nil || got.Fingerprint != second.Fingerprint {
		t.Errorf("Find() = %s, %v, want the second key %s", got.Fingerprint, err, second.Fingerprint)
	}
}

func TestUnreadableStoredKeyBlocksUntilItIsForgotten(t *testing.T) {
	database := sqlitedb.New(filepath.Join(t.TempDir(), "a.db"), ssh.Migrations())
	defer func() { _ = database.Close() }()
	handle, err := database.Handle(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	corrupt := `INSERT INTO known_host_keys (address, port, public_key) VALUES ('test.invalid', 22, x'00')`
	if _, err := handle.ExecContext(t.Context(), corrupt); err != nil {
		t.Fatal(err)
	}
	known := ssh.NewKnownHostStore(database)
	verifier := ssh.NewTrustOnFirstUse(known, &FakeHostKeyConfirmer{Answers: []bool{true}})
	err = dialOnce(t, newServer(t), verifier)
	var failure *ssh.HostKeyFailure
	if !errors.As(err, &failure) || failure.FailureCode() != "hostkey.unreadable" || !errors.Is(err, ssh.ErrHostKeyRejected) {
		t.Fatalf("Dial() error = %v, want ErrHostKeyRejected with code hostkey.unreadable", err)
	}
	if endpoint := failure.FailureParams()["endpoint"]; endpoint != "test.invalid:22" {
		t.Errorf("endpoint param = %q, want test.invalid:22", endpoint)
	}
	if err := known.Forget(t.Context(), testTarget().Endpoint); err != nil {
		t.Fatalf("Forget() error = %v", err)
	}
	if err := dialOnce(t, newServer(t), verifier); err != nil {
		t.Errorf("Dial() after forgetting = %v", err)
	}
}

// BrokenKnownHostDatabase fails to open with Err.
type BrokenKnownHostDatabase struct{ Err error }

func (b BrokenKnownHostDatabase) Handle(context.Context) (*sql.DB, error) { return nil, b.Err }

func TestKnownHostStorageFailuresCarryACode(t *testing.T) {
	full := errors.New("disk full")
	known := ssh.NewKnownHostStore(BrokenKnownHostDatabase{Err: full})
	endpoint := testTarget().Endpoint
	_, findErr := known.Find(t.Context(), endpoint)
	for _, err := range []error{
		findErr, known.AddIfUnknown(t.Context(), endpoint, ssh.HostKey{}), known.Forget(t.Context(), endpoint),
	} {
		var failure *ssh.HostKeyFailure
		if !errors.As(err, &failure) || failure.FailureCode() != "hostkey.storage" {
			t.Errorf("error = %v, want code hostkey.storage", err)
		}
		if !errors.Is(err, ssh.ErrHostKeyStorage) || !errors.Is(err, full) {
			t.Errorf("error = %v, want ErrHostKeyStorage wrapping %v", err, full)
		}
	}
}

func ExampleNewKnownHostStore() {
	dir, err := os.MkdirTemp("", "pegasus")
	if err != nil {
		return
	}
	defer func() { _ = os.RemoveAll(dir) }()
	database := sqlitedb.New(filepath.Join(dir, "example.db"), ssh.Migrations())
	defer func() { _ = database.Close() }()
	known := ssh.NewKnownHostStore(database)
	_, err = known.Find(context.Background(), ssh.Endpoint{Address: "203.0.113.7", Port: 22})
	fmt.Println(err)
	// Output: no SSH host key stored for 203.0.113.7:22
}
