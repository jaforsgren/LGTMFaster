package listing

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

var errNoSelectedAccounts = errors.New("no accounts selected; select one with :accounts first")

// accountListing is what one account's provider listed, or why it could not.
type accountListing[T any] struct {
	account domain.Account
	items   []T
	err     error
}

type listFunc[T any] func(ctx context.Context, account domain.Account, provider domain.Provider) ([]T, error)

// listSelectedAccounts lists with every selected account at once and returns the results in account order.
func listSelectedAccounts[T any](ctx context.Context, accounts []domain.Account, newProvider domain.ProviderFactory, list listFunc[T]) ([]accountListing[T], error) {
	selected := domain.SelectedAccounts(accounts)
	if len(selected) == 0 {
		return nil, errNoSelectedAccounts
	}

	listings := make([]accountListing[T], len(selected))
	var wg sync.WaitGroup
	for i, account := range selected {
		wg.Go(func() {
			listings[i].account = account
			provider, err := newProvider(ctx, account)
			if err != nil {
				listings[i].err = err
				return
			}
			listings[i].items, listings[i].err = list(ctx, account, provider)
		})
	}
	wg.Wait()
	return listings, nil
}

// accountErrors joins the failures of the listings that were not skipped, naming each account.
func accountErrors[T any](listings []accountListing[T], skipped error) error {
	var errs []error
	for _, listing := range listings {
		if listing.err != nil && !errors.Is(listing.err, skipped) {
			errs = append(errs, fmt.Errorf("%s: %w", accountLabel(listing.account), listing.err))
		}
	}
	return errors.Join(errs...)
}

func accountLabel(account domain.Account) string {
	if account.Name != "" {
		return account.Name
	}
	return account.Username
}
