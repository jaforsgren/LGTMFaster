package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/johanforsgren/lgtmfaster/internal/domain"
)

// stubAuthenticator hands out a fixed token for accounts with stored credentials.
type stubAuthenticator struct {
	provider domain.ProviderType
	store    CredentialStore
}

func (a stubAuthenticator) Provider() domain.ProviderType {
	return a.provider
}

func (a stubAuthenticator) StartLogin(context.Context, string, LoginOptions) (Login, error) {
	return nil, errors.New("not used")
}

func (a stubAuthenticator) TokenSource(account domain.Account) TokenSource {
	return storedTokenSource{accountID: account.ID, store: a.store}
}

type storedTokenSource struct {
	accountID string
	store     CredentialStore
}

func (s storedTokenSource) Token(context.Context) (Token, error) {
	data, err := s.store.Load(s.accountID)
	if err != nil {
		return Token{}, errors.Join(ErrSignInRequired, err)
	}
	return Token{AccessToken: string(data)}, nil
}

func newStubManager() (*Manager, *memoryStore) {
	store := newMemoryStore()
	return NewManager(store,
		stubAuthenticator{provider: domain.ProviderGitHub, store: store},
		stubAuthenticator{provider: domain.ProviderAzureDevOps, store: store}), store
}

func TestManagerConnect_RestoresStoredCredentials(t *testing.T) {
	manager, store := newStubManager()
	mustSave(t, store, "github-1", "token-github-1")

	session, err := manager.Connect(context.Background(), domain.Account{ID: "github-1", Provider: domain.ProviderGitHub})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	token, _ := session.Token(context.Background())
	if token.AccessToken != "token-github-1" {
		t.Errorf("Expected the account's own token, got %q", token.AccessToken)
	}
}

func TestManagerConnect_MissingCredentialsRequireSignIn(t *testing.T) {
	manager, _ := newStubManager()
	_, err := manager.Connect(context.Background(), domain.Account{ID: "github-1", Provider: domain.ProviderGitHub})
	if !IsSignInRequired(err) {
		t.Fatalf("Expected ErrSignInRequired, got %v", err)
	}
}

func TestManagerConnect_UnsupportedProvider(t *testing.T) {
	manager, _ := newStubManager()
	_, err := manager.Connect(context.Background(), domain.Account{ID: "x", Provider: "gitlab"})
	if !errors.Is(err, ErrUnsupportedProvider) {
		t.Fatalf("Expected ErrUnsupportedProvider, got %v", err)
	}
}

func TestManagerCopyCredentials_GivesEachAccountItsOwnCopy(t *testing.T) {
	manager, store := newStubManager()
	mustSave(t, store, "azure-1", "shared-sign-in")

	if err := manager.CopyCredentials("azure-1", "azure-2"); err != nil {
		t.Fatalf("CopyCredentials failed: %v", err)
	}
	if err := manager.RemoveCredentials("azure-1"); err != nil {
		t.Fatalf("RemoveCredentials failed: %v", err)
	}

	if _, err := manager.Connect(context.Background(), domain.Account{ID: "azure-2", Provider: domain.ProviderAzureDevOps}); err != nil {
		t.Errorf("Expected the copy to survive removing the original, got %v", err)
	}
	if _, err := manager.Connect(context.Background(), domain.Account{ID: "azure-1", Provider: domain.ProviderAzureDevOps}); !IsSignInRequired(err) {
		t.Errorf("Expected the removed account to need sign-in, got %v", err)
	}
}
