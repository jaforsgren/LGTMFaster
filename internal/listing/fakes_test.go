package listing

import (
	"context"
	"errors"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

// listingProvider lists the pull requests it holds, or fails with err.
type listingProvider struct {
	domain.Provider
	prs []domain.PullRequest
	err error
}

func (p listingProvider) ListPullRequests(context.Context, string) ([]domain.PullRequest, error) {
	return p.prs, p.err
}

// pipelineListingProvider also has pipelines.
type pipelineListingProvider struct {
	domain.PipelineProvider
	listingProvider
	pipelines []domain.Pipeline
}

func (p pipelineListingProvider) ListPipelines(context.Context) ([]domain.Pipeline, error) {
	return p.pipelines, p.err
}

var errUnknownAccount = errors.New("unknown account")

// factoryOf builds the provider registered for each account ID.
func factoryOf(providers map[string]domain.Provider) domain.ProviderFactory {
	return func(_ context.Context, account domain.Account) (domain.Provider, error) {
		if provider, ok := providers[account.ID]; ok {
			return provider, nil
		}
		return nil, errUnknownAccount
	}
}

func selectedAccount(id string) domain.Account {
	return domain.Account{ID: id, Name: id, IsSelected: true}
}
