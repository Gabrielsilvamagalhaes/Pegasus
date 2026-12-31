package ssh

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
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

// opensshKey builds the header of an encrypted OpenSSH file. Its key block is
// noise: what matters is the cipher it names.
func opensshKey(cipherName string) []byte {
	header := struct {
		CipherName, KdfName, KdfOpts string
		NumKeys                      uint32
		PubKey, PrivKeyBlock         []byte
	}{cipherName, "bcrypt", "", 1, []byte("public"), make([]byte, 32)}
	body := append([]byte("openssh-key-v1\x00"), gossh.Marshal(header)...)
	return pem.EncodeToMemory(&pem.Block{Type: "OPENSSH PRIVATE KEY", Bytes: body})
}

func TestParsePrivateKeyTellsAnUnsupportedKeyFromSomethingElse(t *testing.T) {
	pkcs8 := pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: []byte("noise")})
	cases := map[string][]byte{
		"encrypted PKCS#8": pkcs8,
		"AES-GCM":          opensshKey("aes256-gcm@openssh.com"),
		"ChaCha20":         opensshKey("chacha20-poly1305@openssh.com"),
		"DSA":              pem.EncodeToMemory(&pem.Block{Type: "DSA PRIVATE KEY", Bytes: []byte("noise")}),
	}
	for name, content := range cases {
		for _, passphrase := range []string{"", "opens"} {
			if _, err := ParsePrivateKey(content, []byte(passphrase)); !errors.Is(err, ErrKeyUnsupported) {
				t.Errorf("ParsePrivateKey(%s, passphrase given: %t) error = %v, want ErrKeyUnsupported",
					name, passphrase != "", err)
			}
		}
	}
}

// oldPEMKey is an encrypted PEM file as openssl writes with -traditional. Its
// block is noise: what matters is the cipher DEK-Info names.
func oldPEMKey(cipherName string) []byte {
	headers := map[string]string{"Proc-Type": "4,ENCRYPTED", "DEK-Info": cipherName + ",00112233445566778899AABBCCDDEEFF"}
	return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Headers: headers, Bytes: make([]byte, 32)})
}

func TestParsePrivateKeyAsksNoPassphraseForAnOldPEMCipherItCannotDecrypt(t *testing.T) {
	for _, cipherName := range []string{"CAMELLIA-256-CBC", "SEED-CBC"} {
		if _, err := ParsePrivateKey(oldPEMKey(cipherName), nil); !errors.Is(err, ErrKeyUnsupported) {
			t.Errorf("ParsePrivateKey(%s) error = %v, want ErrKeyUnsupported", cipherName, err)
		}
	}
}

// A good key must never be called unsupported: every cipher the standard
// library decrypts still asks for its passphrase and opens with it.
func TestParsePrivateKeyOpensEveryOldPEMCipher(t *testing.T) {
	private, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der := x509.MarshalPKCS1PrivateKey(private)
	ciphers := []x509.PEMCipher{
		x509.PEMCipherDES, x509.PEMCipher3DES, x509.PEMCipherAES128, x509.PEMCipherAES192, x509.PEMCipherAES256,
	}
	for _, cipher := range ciphers {
		//nolint:staticcheck // the only way to write the format under test
		block, err := x509.EncryptPEMBlock(rand.Reader, "RSA PRIVATE KEY", der, []byte("opens"), cipher)
		if err != nil {
			t.Fatal(err)
		}
		content := pem.EncodeToMemory(block)
		if _, err := ParsePrivateKey(content, nil); !errors.Is(err, ErrPassphraseRequired) {
			t.Errorf("%s without passphrase: error = %v", block.Headers["DEK-Info"], err)
		}
		if _, err := ParsePrivateKey(content, []byte("opens")); err != nil {
			t.Errorf("%s with passphrase: error = %v", block.Headers["DEK-Info"], err)
		}
	}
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
			if methods, err := key.authMethods(handshakeDeadline{}); len(methods) != 1 || err != nil {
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
