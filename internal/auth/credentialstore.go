package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

const (
	credentialFileExt     = ".bin"
	credentialDirPerm     = 0o700
	credentialFilePerm    = 0o600
	encryptionKeyBytes    = 32
	credentialTempPattern = "credential-*.tmp"
)

// KeyProvider returns the key credentials are encrypted with, creating it on first use.
type KeyProvider interface {
	Key() ([]byte, error)
}

// EncryptedFileStore keeps each credential in its own AES-256-GCM encrypted file, with the key in
// the OS keychain. The credentials themselves do not go in the keychain because an MSAL token
// cache outgrows what macOS and Windows keychain entries hold.
type EncryptedFileStore struct {
	dir  string
	keys KeyProvider
	mu   sync.Mutex
}

func NewEncryptedFileStore(dir string, keys KeyProvider) *EncryptedFileStore {
	return &EncryptedFileStore{dir: dir, keys: keys}
}

// Load returns ErrCredentialsNotFound too when the file cannot be decrypted, for example after the
// keychain entry was deleted, since only a new sign-in can recover from that.
func (s *EncryptedFileStore) Load(key string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	sealed, err := os.ReadFile(s.path(key))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrCredentialsNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials: %w", err)
	}

	aead, err := s.cipher()
	if err != nil {
		return nil, err
	}
	if len(sealed) < aead.NonceSize() {
		return nil, fmt.Errorf("%w: credential file is truncated", ErrCredentialsNotFound)
	}
	nonce, ciphertext := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]
	data, err := aead.Open(nil, nonce, ciphertext, []byte(key))
	if err != nil {
		return nil, fmt.Errorf("%w: credentials could not be decrypted", ErrCredentialsNotFound)
	}
	return data, nil
}

func (s *EncryptedFileStore) Save(key string, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	aead, err := s.cipher()
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return fmt.Errorf("failed to generate nonce: %w", err)
	}
	sealed := aead.Seal(nonce, nonce, data, []byte(key))

	if err := os.MkdirAll(s.dir, credentialDirPerm); err != nil {
		return fmt.Errorf("failed to create credentials directory: %w", err)
	}
	return writeFileAtomically(s.dir, s.path(key), sealed)
}

func (s *EncryptedFileStore) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	err := os.Remove(s.path(key))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("failed to delete credentials: %w", err)
	}
	return nil
}

// path hashes the key so any account ID maps to a safe, distinct file name.
func (s *EncryptedFileStore) path(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(s.dir, hex.EncodeToString(sum[:])+credentialFileExt)
}

func (s *EncryptedFileStore) cipher() (cipher.AEAD, error) {
	key, err := s.keys.Key()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("invalid credential encryption key: %w", err)
	}
	return cipher.NewGCM(block)
}

// writeFileAtomically renames a finished temp file over the target, so a crash mid-write never
// leaves a half-written credential behind.
func writeFileAtomically(dir, path string, data []byte) error {
	tmp, err := os.CreateTemp(dir, credentialTempPattern)
	if err != nil {
		return fmt.Errorf("failed to create credential file: %w", err)
	}
	// After the rename there is no temp file left, so a failing Remove is expected then.
	defer func() { _ = os.Remove(tmp.Name()) }()

	if err := tmp.Chmod(credentialFilePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to restrict credential file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("failed to write credential file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to write credential file: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("failed to save credential file: %w", err)
	}
	return nil
}
