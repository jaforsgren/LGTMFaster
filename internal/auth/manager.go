package auth

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

const credentialsDirName = "credentials"

// Manager signs accounts in, restores their sessions and removes their credentials, choosing the
// authenticator by the account's provider.
type Manager struct {
	authenticators map[domain.ProviderType]Authenticator
	store          CredentialStore
}

func NewManager(store CredentialStore, authenticators ...Authenticator) *Manager {
	byProvider := make(map[domain.ProviderType]Authenticator, len(authenticators))
	for _, authenticator := range authenticators {
		byProvider[authenticator.Provider()] = authenticator
	}
	return &Manager{authenticators: byProvider, store: store}
}

// NewDefaultManager signs in with the configured OAuth applications and keeps credentials
// encrypted in configDir, with the key in the OS keychain.
func NewDefaultManager(configDir string, config ClientConfig) *Manager {
	store := NewEncryptedFileStore(filepath.Join(configDir, credentialsDirName), NewKeyringKeyProvider())
	return NewManager(store,
		NewGitHubAuthenticator(config.GitHubClientID, store),
		NewAzureAuthenticator(config.AzureClientID, config.AzureTenant, store))
}

func (m *Manager) StartLogin(ctx context.Context, provider domain.ProviderType, accountID string, options LoginOptions) (Login, error) {
	authenticator, err := m.authenticator(provider)
	if err != nil {
		return nil, err
	}
	return authenticator.StartLogin(ctx, accountID, options)
}

// Connect restores the account's session and checks that it can get a token, renewing it when
// the provider supports that. It returns an error wrapping ErrSignInRequired when the account
// has to sign in again.
func (m *Manager) Connect(ctx context.Context, account domain.Account) (*Session, error) {
	authenticator, err := m.authenticator(account.Provider)
	if err != nil {
		return nil, err
	}
	session := NewSession(account.ID, authenticator.TokenSource(account))
	if _, err := session.Token(ctx); err != nil {
		return nil, err
	}
	return session, nil
}

// Credentials connects an account of either kind: a PAT account from its token, an OAuth account
// by restoring its session as Connect does.
func (m *Manager) Credentials(ctx context.Context, account domain.Account) (Credentials, error) {
	if !account.IsOAuth() {
		return NewPATCredentials(account)
	}
	session, err := m.Connect(ctx, account)
	if err != nil {
		return nil, err
	}
	return session, nil
}

// CopyCredentials gives another account its own copy of an account's credentials, for the
// accounts one Azure DevOps sign-in creates per organization.
func (m *Manager) CopyCredentials(fromAccountID, toAccountID string) error {
	data, err := m.store.Load(fromAccountID)
	if err != nil {
		return fmt.Errorf("failed to read credentials to copy: %w", err)
	}
	return m.store.Save(toAccountID, data)
}

func (m *Manager) RemoveCredentials(accountID string) error {
	return m.store.Delete(accountID)
}

func (m *Manager) authenticator(provider domain.ProviderType) (Authenticator, error) {
	authenticator, ok := m.authenticators[provider]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedProvider, provider)
	}
	return authenticator, nil
}

// IsSignInRequired reports whether err means the account has to sign in again.
func IsSignInRequired(err error) bool {
	return errors.Is(err, ErrSignInRequired)
}
