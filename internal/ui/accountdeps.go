package ui

import (
	"context"
	"net/http"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
	"github.com/jaforsgren/LGTMFaster/internal/provider/azuredevops"
	"github.com/jaforsgren/LGTMFaster/internal/provider/factory"
)

// providerFactory builds the provider a connected account talks through, and finds the Azure
// DevOps organizations a new sign-in can use. Tests swap in a fake.
type providerFactory interface {
	NewProvider(ctx context.Context, account domain.Account, credentials auth.Credentials) (domain.Provider, error)
	ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error)
}

type defaultProviderFactory struct {
	organizations *azuredevops.OrganizationLister
}

func newDefaultProviderFactory() defaultProviderFactory {
	return defaultProviderFactory{organizations: azuredevops.NewOrganizationLister()}
}

func (f defaultProviderFactory) NewProvider(ctx context.Context, account domain.Account, credentials auth.Credentials) (domain.Provider, error) {
	return factory.NewProvider(ctx, account, credentials)
}

func (f defaultProviderFactory) ListOrganizations(ctx context.Context, httpClient *http.Client) ([]string, error) {
	return f.organizations.ListOrganizations(ctx, httpClient)
}
