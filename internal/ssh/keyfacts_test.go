package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"testing"

	gossh "golang.org/x/crypto/ssh"
)

func TestReadKeyFactsTellsWhatTheFileIs(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	oldPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsaKey)})
	cases := map[string]struct {
		content []byte
		want    KeyFacts
	}{
		"open":      {testKey(t, ""), KeyFacts{Algorithm: gossh.KeyAlgoED25519}},
		"encrypted": {testKey(t, "opens"), KeyFacts{Algorithm: gossh.KeyAlgoED25519, HasPassphrase: true}},
		"PEM":       {oldPEM, KeyFacts{Algorithm: gossh.KeyAlgoRSA}},
	}
	for name, test := range cases {
		if got, err := ReadKeyFacts(test.content); err != nil || got != test.want {
			t.Errorf("%s: ReadKeyFacts() = %+v, %v; want %+v", name, got, err, test.want)
		}
	}
}

func TestReadKeyFactsRefusesWhatIsNoPrivateKey(t *testing.T) {
	key, err := ParsePrivateKey(testKey(t, ""), nil)
	if err != nil {
		t.Fatal(err)
	}
	public := gossh.MarshalAuthorizedKey(key.signer.PublicKey())
	cases := map[string]struct {
		content []byte
		want    error
	}{
		"public half": {public, ErrPublicKey},
		"known hosts": {append([]byte("example.com "), public...), ErrKeyFormat},
		"two keys":    {append(public, public...), ErrKeyFormat},
		"text":        {[]byte("hello"), ErrKeyFormat},
		"empty":       {nil, ErrKeyFormat},
	}
	for name, test := range cases {
		if _, err := ReadKeyFacts(test.content); !errors.Is(err, test.want) {
			t.Errorf("%s: ReadKeyFacts() error = %v, want %v", name, err, test.want)
		}
	}
}
