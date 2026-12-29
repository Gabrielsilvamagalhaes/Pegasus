package ssh_test

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	gossh "golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/ssh"
)

// knownHostsLine writes a line as OpenSSH does. prefix is the marker, if any,
// and the hosts.
func knownHostsLine(prefix string, key ssh.HostKey) string {
	return fmt.Sprintf("%s %s %s\n", prefix, key.Algorithm, base64.StdEncoding.EncodeToString(key.Marshaled))
}

func writeKnownHosts(t *testing.T, lines ...string) *ssh.UserKnownHostsFile {
	t.Helper()
	path := filepath.Join(t.TempDir(), "known_hosts")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	return ssh.NewUserKnownHostsFile(path)
}

func signerHostKey(key gossh.Signer) ssh.HostKey {
	public := key.PublicKey()
	return ssh.HostKey{
		Algorithm: public.Type(), Fingerprint: gossh.FingerprintSHA256(public), Marshaled: public.Marshal(),
	}
}

func TestKnownHostsLinesMatchAsInOpenSSH(t *testing.T) {
	cases := map[string]struct {
		hosts   string
		address string
		port    int
		want    bool
	}{
		"plain name":                  {"web.example.com", "web.example.com", 22, true},
		"another name":                {"web.example.com", "db.example.com", 22, false},
		"case and root dot":           {"Web.Example.com", "WEB.example.com.", 22, true},
		"one of several":              {"web,203.0.113.7", "203.0.113.7", 22, true},
		"port in the file":            {"[web]:2222", "web", 2222, true},
		"port 22 is not another port": {"web", "web", 2222, false},
		"other port is not port 22":   {"[web]:2222", "web", 22, false},
		"IPv6":                        {"2001:db8::1", "2001:DB8:0::1", 22, true},
		"IPv6 with a port":            {"[2001:db8::1]:2222", "2001:db8::1", 2222, true},
		"star":                        {"*.example.com", "web.example.com", 22, true},
		"question mark":               {"web-?", "web-1", 22, true},
		"question mark is one":        {"web-?", "web-10", 22, false},
		"excluded":                    {"*.example.com,!db.example.com", "db.example.com", 22, false},
		"only an exclusion":           {"!db.example.com", "web.example.com", 22, false},
		"brackets are no class":       {"[a-z]:22", "b:22", 22, false},
		"hashed":                      {knownhosts.HashHostname("web"), "web", 22, true},
		"hashed with a port":          {knownhosts.HashHostname("[web]:2222"), "web", 2222, true},
		"hashed other":                {knownhosts.HashHostname("db"), "web", 22, false},
		"damaged hash":                {"|1|x|y", "web", 22, false},
	}
	for name, test := range cases {
		t.Run(name, func(t *testing.T) {
			file := writeKnownHosts(t, knownHostsLine(test.hosts, newHostKey(t)))
			listed, err := file.KeysOf(t.Context(), ssh.Endpoint{Address: test.address, Port: test.port})
			if err != nil || (len(listed.Trusted) == 1) != test.want {
				t.Errorf("KeysOf() = %+v, %v, want listed %t", listed, err, test.want)
			}
		})
	}
}

func TestKnownHostsSkipsWhatItCannotUse(t *testing.T) {
	good, revoked, authority := newHostKey(t), newHostKey(t), newHostKey(t)
	file := writeKnownHosts(t,
		"# a comment\n\n", "test.invalid ssh-ed25519 not-base64\n", "broken\n",
		knownHostsLine("@cert-authority test.invalid", authority),
		knownHostsLine("@revoked *", revoked), knownHostsLine("test.invalid", good))
	listed, err := file.KeysOf(t.Context(), testTarget().Endpoint)
	if err != nil || len(listed.Trusted) != 1 || listed.Trusted[0].Fingerprint != good.Fingerprint {
		t.Errorf("Trusted = %+v, %v, want only %s", listed.Trusted, err, good.Fingerprint)
	}
	if len(listed.Revoked) != 1 || listed.Revoked[0].Fingerprint != revoked.Fingerprint {
		t.Errorf("Revoked = %+v, want only %s", listed.Revoked, revoked.Fingerprint)
	}
}

func TestMissingKnownHostsListsNothing(t *testing.T) {
	file := ssh.NewUserKnownHostsFile(filepath.Join(t.TempDir(), "none"))
	if listed, err := file.KeysOf(t.Context(), testTarget().Endpoint); err != nil || len(listed.Trusted) != 0 {
		t.Errorf("KeysOf() = %+v, %v, want nothing", listed, err)
	}
}

func TestKeyConfirmedWithOpenSSHIsStoredWithoutAsking(t *testing.T) {
	key := newHostKey(t)
	known, confirmer := &FakeKnownHosts{}, &FakeHostKeyConfirmer{}
	verifier := ssh.NewTrustOnFirstUse(known, confirmer).
		AlsoTrusting(writeKnownHosts(t, knownHostsLine("test.invalid", newHostKey(t)), knownHostsLine("test.invalid", key)))
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key); err != nil {
		t.Fatalf("VerifyHostKey() error = %v", err)
	}
	if stored, err := known.Find(t.Context(), testTarget().Endpoint); err != nil || stored.Fingerprint != key.Fingerprint {
		t.Errorf("Find() = %v, %v, want %s", stored.Fingerprint, err, key.Fingerprint)
	}
	expectAsked(t, confirmer)
}

func TestKeyThatContradictsKnownHostsIsRefused(t *testing.T) {
	known, presented := newHostKey(t), newHostKey(t)
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer).
		AlsoTrusting(writeKnownHosts(t, knownHostsLine("[test.invalid]:2222", known)))
	err := verifier.VerifyHostKey(t.Context(), ssh.Endpoint{Address: "test.invalid", Port: 2222}, presented)
	expectHostKeyFailure(t, err, ssh.ErrHostKeyMismatch, "hostkey.user_file_mismatch")
	var failure *ssh.HostKeyFailure
	_ = errors.As(err, &failure)
	if params := failure.FailureParams(); params["entry"] != "[test.invalid]:2222" || params["known"] != known.Fingerprint {
		t.Errorf("FailureParams() = %v, want the entry and the known fingerprint", params)
	}
	expectAsked(t, confirmer)
}

func TestRevokedKeyIsRefusedEvenWhenItIsAlsoListed(t *testing.T) {
	key := newHostKey(t)
	confirmer := &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer).
		AlsoTrusting(writeKnownHosts(t, knownHostsLine("test.invalid", key), knownHostsLine("@revoked *", key)))
	err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key)
	expectHostKeyFailure(t, err, ssh.ErrHostKeyRevoked, "hostkey.revoked")
	expectAsked(t, confirmer)
}

func TestTheStoredKeyWinsOverKnownHosts(t *testing.T) {
	stored, listed := newHostKey(t), newHostKey(t)
	known := &FakeKnownHosts{}
	_ = known.AddIfUnknown(t.Context(), testTarget().Endpoint, stored)
	verifier := ssh.NewTrustOnFirstUse(known, &FakeHostKeyConfirmer{}).
		AlsoTrusting(writeKnownHosts(t, knownHostsLine("test.invalid", listed)))
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, stored); err != nil {
		t.Errorf("VerifyHostKey() of the stored key = %v", err)
	}
	err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, listed)
	expectHostKeyFailure(t, err, ssh.ErrHostKeyMismatch, "hostkey.mismatch")
}

// A FIFO would hold up the connection if it was opened.
func TestUnusableKnownHostsLeavesTheQuestionToTheUser(t *testing.T) {
	path := filepath.Join(t.TempDir(), "known_hosts")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	key, confirmer := newHostKey(t), &FakeHostKeyConfirmer{Answers: []bool{true}}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer).AlsoTrusting(ssh.NewUserKnownHostsFile(path))
	if err := verifier.VerifyHostKey(t.Context(), testTarget().Endpoint, key); err != nil {
		t.Errorf("VerifyHostKey() error = %v", err)
	}
	expectAsked(t, confirmer, key.Fingerprint)
}

// Without asking for the listed type, the server would present its Ed25519 key,
// which looks like a changed one.
func TestTheServerIsAskedForTheTypeInKnownHosts(t *testing.T) {
	listed := newECDSA(t)
	confirmer := &FakeHostKeyConfirmer{}
	verifier := ssh.NewTrustOnFirstUse(&FakeKnownHosts{}, confirmer).
		AlsoTrusting(writeKnownHosts(t, knownHostsLine("test.invalid", signerHostKey(listed))))
	if err := dialOnce(t, newFakeManyKeyServer(t, newEd25519(t), listed), verifier); err != nil {
		t.Errorf("Dial() error = %v", err)
	}
	expectAsked(t, confirmer)
}

func ExampleMatchesHostPattern() {
	fmt.Println(ssh.MatchesHostPattern("web-?.example.com", "web-1.example.com"))
	// Output: true
}
