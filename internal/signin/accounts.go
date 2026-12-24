// Package signin turns a completed device sign-in into configured accounts, shared by the TUI
// and the command-line login.
package signin

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

const accountNameFormat = "%s (%s)"

var (
	ErrNoOrganization  = errors.New("choose at least one organization")
	ErrUnknownProvider = errors.New("unknown provider: use github or azure")
)

// providerAliases are the provider names a sign-in accepts.
var providerAliases = map[string]domain.ProviderType{
	"github":      domain.ProviderGitHub,
	"gh":          domain.ProviderGitHub,
	"azure":       domain.ProviderAzureDevOps,
	"azuredevops": domain.ProviderAzureDevOps,
	"ado":         domain.ProviderAzureDevOps,
}

// Authenticator signs accounts in and restores their sessions; auth.Manager implements it.
type Authenticator interface {
	StartLogin(ctx context.Context, provider domain.ProviderType, accountID string, options auth.LoginOptions) (auth.Login, error)
	Connect(ctx context.Context, account domain.Account) (*auth.Session, error)
	// Credentials connects an account of either kind, PAT or OAuth.
	Credentials(ctx context.Context, account domain.Account) (auth.Credentials, error)
	CopyCredentials(fromAccountID, toAccountID string) error
	RemoveCredentials(accountID string) error
}

// AccountSaver stores accounts; domain.Repository implements it.
type AccountSaver interface {
	SaveAccount(account domain.Account) error
}

// ParseProvider resolves a provider name such as "github" or "azure", ignoring case.
func ParseProvider(name string) (domain.ProviderType, error) {
	provider, ok := providerAliases[strings.ToLower(name)]
	if !ok {
		return "", fmt.Errorf("%w (got %q)", ErrUnknownProvider, name)
	}
	return provider, nil
}

// NewAccounts builds the accounts a completed sign-in creates: one for GitHub, one per
// organization for Azure DevOps. The first keeps the sign-in's credentials under accountID; the
// others get their own copy, so each account stays independent.
func NewAccounts(credentials Authenticator, configured []domain.Account, provider domain.ProviderType, accountID string, identity auth.Identity, organizations []string) ([]domain.Account, error) {
	if provider != domain.ProviderAzureDevOps {
		return []domain.Account{{
			ID:       accountID,
			Name:     UniqueAccountName(configured, identity.Username, identity.Username),
			Auth:     domain.AuthMethodOAuth,
			Provider: provider,
			Username: identity.Username,
		}}, nil
	}
	if len(organizations) == 0 {
		return nil, ErrNoOrganization
	}

	accounts := make([]domain.Account, 0, len(organizations))
	for i, organization := range organizations {
		organizationAccountID := accountID
		if i > 0 {
			organizationAccountID = uuid.New().String()
			if err := credentials.CopyCredentials(accountID, organizationAccountID); err != nil {
				return nil, err
			}
		}
		accounts = append(accounts, domain.Account{
			ID:           organizationAccountID,
			Name:         UniqueAccountName(configured, organization, identity.Username),
			Auth:         domain.AuthMethodOAuth,
			Provider:     provider,
			Username:     identity.Username,
			Organization: organization,
			TenantID:     identity.TenantID,
		})
	}
	return accounts, nil
}

// SaveAccounts stores newly signed-in accounts. An account that is already configured takes over
// the new credentials instead of being duplicated; their IDs are returned so callers can
// reconnect them.
func SaveAccounts(repository AccountSaver, credentials Authenticator, configured, accounts []domain.Account) ([]string, error) {
	var takenOver []string
	for _, account := range accounts {
		if existing := FindMatchingAccount(configured, account); existing != nil {
			if err := moveCredentials(credentials, account.ID, existing.ID); err != nil {
				return takenOver, err
			}
			takenOver = append(takenOver, existing.ID)
			continue
		}
		if err := repository.SaveAccount(account); err != nil {
			return takenOver, err
		}
	}
	return takenOver, nil
}

// FindMatchingAccount finds a configured OAuth account for the same user, provider and
// organization. PAT accounts never match: a sign-in does not take over a personal access token.
func FindMatchingAccount(configured []domain.Account, account domain.Account) *domain.Account {
	for _, existing := range configured {
		if existing.IsOAuth() && existing.Provider == account.Provider && existing.Organization == account.Organization &&
			strings.EqualFold(existing.Username, account.Username) {
			return &existing
		}
	}
	return nil
}

// UniqueAccountName names an account, adding the user name when another account has the name.
func UniqueAccountName(configured []domain.Account, name, username string) string {
	for _, account := range configured {
		if account.Name == name {
			return fmt.Sprintf(accountNameFormat, name, username)
		}
	}
	return name
}

func moveCredentials(credentials Authenticator, fromAccountID, toAccountID string) error {
	if err := credentials.CopyCredentials(fromAccountID, toAccountID); err != nil {
		return err
	}
	return credentials.RemoveCredentials(fromAccountID)
}
