package ssh

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

// testKey returns an OpenSSH file, encrypted when passphrase is not empty.
func testKey(t *testing.T, passphrase string) []byte {
	t.Helper()
	_, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	block, err := gossh.MarshalPrivateKey(private, "test")
	if passphrase != "" {
		block, err = gossh.MarshalPrivateKeyWithPassphrase(private, "test", []byte(passphrase))
	}
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(block)
}

// pemKey is a PKCS#1-style PEM file, as older ssh-keygen wrote.
func pemKey(t *testing.T) []byte {
	t.Helper()
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalECPrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der})
}

func TestParsePrivateKey(t *testing.T) {
	plain, encrypted := testKey(t, ""), testKey(t, "opens")
	cases := map[string]struct {
		content    []byte
		passphrase string
		err        error
	}{
		"openssh":            {plain, "", nil},
		"pem":                {pemKey(t), "", nil},
		"encrypted":          {encrypted, "opens", nil},
		"missing passphrase": {encrypted, "", ErrPassphraseRequired},
		"wrong passphrase":   {encrypted, "typo", ErrWrongPassphrase},
		"not a key":          {[]byte("hello"), "", ErrKeyFormat},
		"public key":         {[]byte("ssh-ed25519 AAAA test"), "", ErrKeyFormat},
		"empty":              {nil, "", ErrKeyFormat},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			key, err := ParsePrivateKey(tc.content, []byte(tc.passphrase))
			if !errors.Is(err, tc.err) {
				t.Fatalf("ParsePrivateKey() error = %v, want %v", err, tc.err)
			}
			if err != nil {
				return
			}
			if methods, err := key.authMethods(); len(methods) != 1 || err != nil {
				t.Errorf("authMethods() = %d methods, %v, want 1", len(methods), err)
			}
		})
	}
}

func TestPrivateKeyNeverFormatsItsValue(t *testing.T) {
	key, err := ParsePrivateKey(testKey(t, ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	holder := struct{ Key PrivateKey }{key}
	var logged bytes.Buffer
	slog.New(slog.NewJSONHandler(&logged, nil)).Info("event", "key", key, "holder", holder)
	encoded, err := json.Marshal(holder)
	if err != nil {
		t.Fatal(err)
	}
	printed := []string{fmt.Sprintf("%v", holder), fmt.Sprintf("%+v", holder), fmt.Sprintf("%#v", holder)}
	for _, text := range append(printed, logged.String(), string(encoded)) {
		if !strings.Contains(text, redactedSecret) {
			t.Errorf("formatted key is not redacted: %d bytes", len(text))
		}
	}
}
