package auth

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "lgtmfaster"
	keyringUser    = "credentials-encryption-key"
)

// KeyringKeyProvider keeps the credential encryption key in the OS keychain (macOS Keychain,
// Windows Credential Manager, or the Secret Service on Linux).
type KeyringKeyProvider struct {
	mu  sync.Mutex
	key []byte
}

func NewKeyringKeyProvider() *KeyringKeyProvider {
	return &KeyringKeyProvider{}
}

func (p *KeyringKeyProvider) Key() ([]byte, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.key != nil {
		return p.key, nil
	}

	encoded, err := keyring.Get(keyringService, keyringUser)
	if errors.Is(err, keyring.ErrNotFound) {
		return p.createKey()
	}
	if err != nil {
		return nil, fmt.Errorf("OS keychain unavailable: %w", err)
	}

	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(key) != encryptionKeyBytes {
		return p.createKey()
	}
	p.key = key
	return key, nil
}

// createKey replaces a missing or unreadable key. Credentials sealed with the old key can no
// longer be read, so their accounts have to sign in again.
func (p *KeyringKeyProvider) createKey() ([]byte, error) {
	key := make([]byte, encryptionKeyBytes)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate credential encryption key: %w", err)
	}
	if err := keyring.Set(keyringService, keyringUser, base64.StdEncoding.EncodeToString(key)); err != nil {
		return nil, fmt.Errorf("OS keychain unavailable: %w", err)
	}
	p.key = key
	return key, nil
}
