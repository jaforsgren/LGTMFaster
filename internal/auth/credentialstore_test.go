package auth

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// testKeyByte fills the fixed encryption key the test stores use.
const testKeyByte = 1

func newTestFileStore(t *testing.T) *EncryptedFileStore {
	t.Helper()
	return NewEncryptedFileStore(filepath.Join(t.TempDir(), credentialsDirName), fixedKey(bytes.Repeat([]byte{testKeyByte}, encryptionKeyBytes)))
}

func mustSave(t *testing.T, store CredentialStore, key, data string) {
	t.Helper()
	if err := store.Save(key, []byte(data)); err != nil {
		t.Fatalf("Save(%s) failed: %v", key, err)
	}
}

func TestEncryptedFileStore_RoundTrip(t *testing.T) {
	store := newTestFileStore(t)
	if err := store.Save("account-1", []byte("secret")); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	data, err := store.Load("account-1")
	if err != nil || string(data) != "secret" {
		t.Fatalf("Expected secret back, got %q, %v", data, err)
	}
}

func TestEncryptedFileStore_MissingKeyIsNotFound(t *testing.T) {
	store := newTestFileStore(t)
	if _, err := store.Load("missing"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Fatalf("Expected ErrCredentialsNotFound, got %v", err)
	}
}

func TestEncryptedFileStore_AccountsDoNotShareCredentials(t *testing.T) {
	store := newTestFileStore(t)
	mustSave(t, store, "account-1", "first")
	mustSave(t, store, "account-2", "second")

	first, _ := store.Load("account-1")
	second, _ := store.Load("account-2")
	if string(first) != "first" || string(second) != "second" {
		t.Fatalf("Expected separate credentials, got %q and %q", first, second)
	}

	if err := store.Delete("account-1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := store.Load("account-1"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Errorf("Expected account-1 deleted, got %v", err)
	}
	if data, _ := store.Load("account-2"); string(data) != "second" {
		t.Errorf("Expected account-2 untouched, got %q", data)
	}
}

func TestEncryptedFileStore_WritesNoPlaintext(t *testing.T) {
	store := newTestFileStore(t)
	const token = "gho_plaintextTokenValue"
	mustSave(t, store, "account-1", token)

	entries, err := os.ReadDir(store.dir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("Expected one credential file, got %v, %v", entries, err)
	}
	info, _ := entries[0].Info()
	if info.Mode().Perm() != credentialFilePerm {
		t.Errorf("Expected file mode %o, got %o", credentialFilePerm, info.Mode().Perm())
	}
	data, _ := os.ReadFile(filepath.Join(store.dir, entries[0].Name()))
	if bytes.Contains(data, []byte(token)) {
		t.Error("Expected the token encrypted on disk")
	}
}

func TestEncryptedFileStore_ChangedKeyMeansSignInAgain(t *testing.T) {
	store := newTestFileStore(t)
	mustSave(t, store, "account-1", "secret")

	replaced := NewEncryptedFileStore(store.dir, fixedKey(bytes.Repeat([]byte{2}, encryptionKeyBytes)))
	if _, err := replaced.Load("account-1"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Fatalf("Expected ErrCredentialsNotFound with a different key, got %v", err)
	}
}

func TestEncryptedFileStore_CredentialsAreBoundToTheirKey(t *testing.T) {
	store := newTestFileStore(t)
	mustSave(t, store, "account-1", "secret")
	mustSave(t, store, "account-2", "other")

	swapped, _ := os.ReadFile(store.path("account-1"))
	if err := os.WriteFile(store.path("account-2"), swapped, credentialFilePerm); err != nil {
		t.Fatalf("Failed to swap credential files: %v", err)
	}
	if _, err := store.Load("account-2"); !errors.Is(err, ErrCredentialsNotFound) {
		t.Fatalf("Expected another account's file to be rejected, got %v", err)
	}
}

func TestEncryptedFileStore_DeleteMissingIsNotAnError(t *testing.T) {
	store := newTestFileStore(t)
	if err := store.Delete("missing"); err != nil {
		t.Fatalf("Expected no error deleting missing credentials, got %v", err)
	}
}
