package factory

import (
	"context"
	"errors"
	"testing"

	"github.com/jaforsgren/LGTMFaster/internal/auth"
	"github.com/jaforsgren/LGTMFaster/internal/domain"
)

var errNotConnected = errors.New("not connected")

// connectorFunc connects accounts with a function, for tests.
type connectorFunc func(ctx context.Context, account domain.Account) (auth.Credentials, error)

func (f connectorFunc) Credentials(ctx context.Context, account domain.Account) (auth.Credentials, error) {
	return f(ctx, account)
}

func patConnector() Connector {
	return connectorFunc(func(_ context.Context, account domain.Account) (auth.Credentials, error) {
		return auth.NewPATCredentials(account)
	})
}

func TestNew_BuildsTheProviderOfTheAccount(t *testing.T) {
	provider, err := New(patConnector())(context.Background(), domain.Account{Name: "gh", Auth: domain.AuthMethodPAT, Provider: domain.ProviderGitHub, Token: "ghp_secret"})
	if err != nil {
		t.Fatal(err)
	}
	if provider.GetType() != domain.ProviderGitHub {
		t.Errorf("expected a GitHub provider, got %s", provider.GetType())
	}
}

func TestNew_ReportsAnAccountThatCannotConnect(t *testing.T) {
	failing := connectorFunc(func(context.Context, domain.Account) (auth.Credentials, error) {
		return nil, errNotConnected
	})

	if _, err := New(failing)(context.Background(), domain.Account{Provider: domain.ProviderGitHub}); !errors.Is(err, errNotConnected) {
		t.Errorf("expected the connection error, got %v", err)
	}
}

func TestNewProvider_RefusesAnUnknownProvider(t *testing.T) {
	credentials, err := auth.NewPATCredentials(domain.Account{Name: "gh", Provider: domain.ProviderGitHub, Token: "t"})
	if err != nil {
		t.Fatal(err)
	}

	if _, err := NewProvider(context.Background(), domain.Account{Provider: "gitlab"}, credentials); !errors.Is(err, auth.ErrUnsupportedProvider) {
		t.Errorf("expected an unknown provider refused, got %v", err)
	}
}
