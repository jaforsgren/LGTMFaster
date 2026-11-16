package ui

import (
	"context"
	"fmt"
	"net/http"

	"github.com/johanforsgren/lgtmfaster/internal/auth"
	"github.com/johanforsgren/lgtmfaster/internal/domain"
	"github.com/johanforsgren/lgtmfaster/internal/provider/azuredevops"
	"github.com/johanforsgren/lgtmfaster/internal/provider/github"
)

// providerFactory builds the provider a signed-in account talks through, and finds the Azure
// DevOps organizations a new sign-in can use.
type providerFactory interface {
	NewProvider(ctx context.Context, account domain.Account, httpClient *http.Client) (domain.Provider, error)
	ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error)
}

type defaultProviderFactory struct {
	organizations *azuredevops.OrganizationLister
}

func newDefaultProviderFactory() defaultProviderFactory {
	return defaultProviderFactory{organizations: azuredevops.NewOrganizationLister()}
}

func (f defaultProviderFactory) NewProvider(ctx context.Context, account domain.Account, httpClient *http.Client) (domain.Provider, error) {
	switch account.Provider {
	case domain.ProviderGitHub:
		return github.NewProvider(httpClient, account.Username), nil
	case domain.ProviderAzureDevOps:
		provider, err := azuredevops.NewProvider(ctx, httpClient, account.Organization, account.Username)
		if err != nil {
			return nil, fmt.Errorf("failed to create Azure DevOps provider: %w", err)
		}
		return provider, nil
	}
	return nil, fmt.Errorf("%w: %s", auth.ErrUnsupportedProvider, account.Provider)
}

func (f defaultProviderFactory) ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error) {
	return f.organizations.ListOrganizations(ctx, httpClient)
}
