package agentchange

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"

	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/host"
	"github.com/Gabrielsilvamagalhaes/Pegasus/internal/vault"
)

// keyRef names the key in the keyring. There is one for all changes.
const keyRef host.SecretRef = "agent-changes-key"

const keyBytes = 32

// seal encrypts contents with AES-256-GCM. The key is in the keyring, and in memory once
// it was needed.
type seal struct {
	secrets vault.SecretStore

	mutex  sync.Mutex
	cipher cipher.AEAD
}

// close encrypts content. purpose says what it is, and has to be the same to open it.
func (s *seal) close(ctx context.Context, content []byte, purpose string) ([]byte, error) {
	cipher, err := s.load(ctx, true)
	if err != nil {
		return nil, err
	}
	return cipher.Seal(nil, nil, content, []byte(purpose)), nil
}

func (s *seal) open(ctx context.Context, sealed []byte, purpose string) ([]byte, error) {
	cipher, err := s.load(ctx, false)
	if err != nil {
		return nil, err
	}
	content, err := cipher.Open([]byte{}, nil, sealed, []byte(purpose))
	if err != nil {
		return nil, failed("unreadable", fmt.Errorf("decrypt a kept version: %w", err))
	}
	return content, nil
}

// load returns the cipher of the key. Without a key it makes one, or fails unless
// isWriting: nothing can be read with a new key.
func (s *seal) load(ctx context.Context, isWriting bool) (cipher.AEAD, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.cipher != nil {
		return s.cipher, nil
	}
	saved, err := s.secrets.Read(ctx, keyRef)
	if errors.Is(err, vault.ErrNotFound) {
		if !isWriting {
			return nil, failed("unreadable", err)
		}
		saved, err = s.newKey(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("read the key of the kept versions: %w", err)
	}
	s.cipher, err = cipherOf(saved)
	return s.cipher, err
}

func (s *seal) newKey(ctx context.Context) (vault.Secret, error) {
	key := make([]byte, keyBytes)
	// It never fails: the program ends when there is no randomness.
	_, _ = rand.Read(key)
	made := vault.Secret(base64.StdEncoding.EncodeToString(key))
	return made, s.secrets.Save(ctx, keyRef, made)
}

func cipherOf(saved vault.Secret) (cipher.AEAD, error) {
	key, err := base64.StdEncoding.DecodeString(string(saved))
	if err != nil || len(key) != keyBytes {
		return nil, failed("unreadable", fmt.Errorf("invalid key of %d bytes: expected %d in base64", len(key), keyBytes))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("use the key of the kept versions: %w", err)
	}
	// Each content gets a random nonce of its own, in front of it.
	return cipher.NewGCMWithRandomNonce(block)
}

// forget deletes the key, which leaves nobody able to read what is left on the disk.
func (s *seal) forget(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.cipher = nil
	err := s.secrets.Delete(ctx, keyRef)
	if err != nil && !errors.Is(err, vault.ErrNotFound) {
		return fmt.Errorf("delete the key of the kept versions: %w", err)
	}
	return nil
}
