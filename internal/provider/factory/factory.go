// Package factory builds the provider an account talks through, whether it authenticates with a
// PAT or an OAuth sign-in.
package factory

import (
	"context"
	"fmt"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/provider/azuredevops"
	"github.com/jaforsgren/LGTMFaster/internal/provider/github"
)

// Connector restores an account's credentials; auth.Manager is one.
type Connector interface {
	Credentials(ctx context.Context, account domain.Account) (auth.Credentials, error)
}

// NewProvider builds the account's provider on credentials it already has.
func NewProvider(ctx context.Context, account domain.Account, credentials auth.Credentials) (domain.Provider, error) {
	switch account.Provider {
	case domain.ProviderGitHub:
		return github.NewProvider(credentials.HTTPClient(), account.Username), nil
	case domain.ProviderAzureDevOps:
		provider, err := azuredevops.NewProvider(ctx, credentials.HTTPClient(), credentials.Authorizer(), account.Organization, account.Username)
		if err != nil {
			return nil, fmt.Errorf("failed to create Azure DevOps provider: %w", err)
		}
		return provider, nil
	}
	return nil, fmt.Errorf("%w: %s", auth.ErrUnsupportedProvider, account.Provider)
}

// New is the ProviderFactory that connects each account through connector first.
func New(connector Connector) domain.ProviderFactory {
	return func(ctx context.Context, account domain.Account) (domain.Provider, error) {
		credentials, err := connector.Credentials(ctx, account)
		if err != nil {
			return nil, err
		}
		return NewProvider(ctx, account, credentials)
	}
}
